package console

import (
	"ator/internal/service"
	"ator/internal/workflow"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type WorkflowRun struct {
	ID         string             `json:"id"`
	Status     string             `json:"status"`
	StartedAt  string             `json:"startedAt"`
	FinishedAt string             `json:"finishedAt,omitempty"`
	Stages     []WorkflowStageRun `json:"stages"`
	Events     []WorkflowEvent    `json:"events,omitempty"`
	Error      string             `json:"error,omitempty"`
}

// WorkflowEvent is the auditable message stream for a mesh run. Events are
// deliberately structured so the UI can monitor handoffs without parsing text.
type WorkflowEvent struct {
	Time    string `json:"time"`
	Type    string `json:"type"`
	From    string `json:"from,omitempty"`
	To      string `json:"to,omitempty"`
	Stage   string `json:"stage,omitempty"`
	Message string `json:"message"`
}
type WorkflowStageRun struct {
	ID     string `json:"id"`
	Agent  string `json:"agent"`
	TaskID string `json:"taskId,omitempty"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

func workflowID() string { b := make([]byte, 8); _, _ = rand.Read(b); return hex.EncodeToString(b) }
func (s *Server) workflowRunList(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	out := append([]WorkflowRun(nil), s.workflowRuns...)
	s.mu.Unlock()
	if out == nil {
		out = []WorkflowRun{}
	}
	respond(w, 200, out)
}
func (s *Server) workflowRunEvents(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, run := range s.workflowRuns {
		if run.ID == r.PathValue("id") {
			out := append([]WorkflowEvent(nil), run.Events...)
			if out == nil {
				out = []WorkflowEvent{}
			}
			respond(w, 200, out)
			return
		}
	}
	problem(w, 404, fmt.Errorf("workflow run not found"))
}
func (s *Server) saveWorkflowRuns() {
	s.mu.Lock()
	b, _ := json.Marshal(s.workflowRuns)
	s.mu.Unlock()
	_ = os.WriteFile(filepath.Join(s.home, "workflow-runs.json"), b, 0600)
}
func (s *Server) runWorkflow(w http.ResponseWriter, r *http.Request) {
	m, err := workflow.Load(filepath.Join(s.workspace, "workflow.yaml"))
	if err != nil {
		problem(w, 422, err)
		return
	}
	run := WorkflowRun{ID: workflowID(), Status: "RUNNING", StartedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	for _, st := range m.Stages() {
		run.Stages = append(run.Stages, WorkflowStageRun{ID: st.ID, Agent: st.Agent, Status: "PENDING"})
	}
	run.Events = append(run.Events, WorkflowEvent{Time: time.Now().UTC().Format(time.RFC3339Nano), Type: "supervisor.started", Message: "Agent mesh run started"})
	s.mu.Lock()
	s.workflowRuns = append([]WorkflowRun{run}, s.workflowRuns...)
	s.mu.Unlock()
	s.saveWorkflowRuns()
	go s.executeWorkflow(run.ID, m)
	respond(w, 202, run)
}
func (s *Server) executeWorkflow(id string, m workflow.Manifest) {
	stages := m.Stages()
	done := map[string]string{}
	outputs := map[string]string{}
	pending := append([]workflow.Stage(nil), stages...)
	overall := "SUCCEEDED"
	for len(pending) > 0 {
		progress := false
		for i := 0; i < len(pending); i++ {
			st := pending[i]
			ready := true
			for _, dep := range st.Needs {
				if done[dep] != "SUCCEEDED" {
					ready = false
				}
			}
			if !ready {
				continue
			}
			progress = true
			pending = append(pending[:i], pending[i+1:]...)
			i--
			var task service.Task
			var err error
			taskText := st.Task
			for _, dep := range st.Needs {
				if output := outputs[dep]; output != "" {
					taskText += "\n\nContext from " + dep + ":\n" + output
				}
			}
			s.emitWorkflowEvent(id, WorkflowEvent{Type: "agent.dispatched", From: "supervisor", To: st.Agent, Stage: st.ID, Message: fmt.Sprintf("Dispatched task to %s", st.Agent)})
			for attempt := 0; attempt <= st.Retry; attempt++ {
				if snap, startErr := s.services.Get(st.Agent); startErr == nil && snap.Status == "STOPPED" {
					_, err = s.services.Start(s.ctx, st.Agent)
					if err != nil {
						break
					}
				}
				task, err = s.services.Submit(st.Agent, taskText, nil)
				if err != nil {
					break
				}
				for task.Status == "QUEUED" || task.Status == "RUNNING" {
					time.Sleep(400 * time.Millisecond)
					task, err = s.services.Task(task.ID)
					if err != nil {
						break
					}
				}
				if err == nil && task.Status == "SUCCEEDED" {
					break
				}
			}
			status := "FAILED"
			if err == nil {
				status = task.Status
			}
			stageErr := err
			if stageErr == nil && status != "SUCCEEDED" && task.Error != "" {
				stageErr = fmt.Errorf("%s", task.Error)
			}
			done[st.ID] = status
			if status == "SUCCEEDED" && task.Result != nil {
				if b, marshalErr := json.Marshal(task.Result.Output); marshalErr == nil {
					outputs[st.ID] = string(b)
					if len(outputs[st.ID]) > 4000 {
						outputs[st.ID] = outputs[st.ID][:4000] + "…"
					}
				}
			}
			s.updateWorkflowStage(id, st.ID, status, task.ID, stageErr)
			if status == "SUCCEEDED" {
				s.emitWorkflowEvent(id, WorkflowEvent{Type: "agent.completed", From: st.Agent, To: "supervisor", Stage: st.ID, Message: fmt.Sprintf("%s completed successfully", st.Agent)})
				for _, next := range stages {
					for _, dep := range next.Needs {
						if dep == st.ID {
							s.emitWorkflowEvent(id, WorkflowEvent{Type: "handoff.ready", From: st.Agent, To: next.Agent, Stage: next.ID, Message: fmt.Sprintf("Handoff ready for %s", next.Agent)})
						}
					}
				}
			} else {
				s.emitWorkflowEvent(id, WorkflowEvent{Type: "agent.failed", From: st.Agent, To: "supervisor", Stage: st.ID, Message: fmt.Sprintf("%s failed", st.Agent)})
			}
			if status != "SUCCEEDED" && !st.ContinueOnError {
				overall = "FAILED"
				s.setWorkflowError(id, st.ID, stageErr)
				pending = nil
				break
			}
		}
		if !progress && len(pending) > 0 {
			overall = "FAILED"
			break
		}
	}
	s.mu.Lock()
	for i := range s.workflowRuns {
		if s.workflowRuns[i].ID == id {
			s.workflowRuns[i].Status = overall
			s.workflowRuns[i].FinishedAt = time.Now().UTC().Format(time.RFC3339Nano)
		}
	}
	s.mu.Unlock()
	s.saveWorkflowRuns()
}

func (s *Server) emitWorkflowEvent(id string, event WorkflowEvent) {
	if event.Time == "" {
		event.Time = time.Now().UTC().Format(time.RFC3339Nano)
	}
	s.mu.Lock()
	for i := range s.workflowRuns {
		if s.workflowRuns[i].ID == id {
			s.workflowRuns[i].Events = append(s.workflowRuns[i].Events, event)
			break
		}
	}
	s.mu.Unlock()
	s.saveWorkflowRuns()
}

func (s *Server) setWorkflowError(id, stage string, err error) {
	s.mu.Lock()
	for i := range s.workflowRuns {
		if s.workflowRuns[i].ID == id {
			if err != nil {
				s.workflowRuns[i].Error = fmt.Sprintf("stage %s: %v", stage, err)
			}
			break
		}
	}
	s.mu.Unlock()
	s.saveWorkflowRuns()
}
func (s *Server) updateWorkflowStage(id, sid, status, taskID string, err error) {
	s.mu.Lock()
	for i := range s.workflowRuns {
		if s.workflowRuns[i].ID != id {
			continue
		}
		for j := range s.workflowRuns[i].Stages {
			if s.workflowRuns[i].Stages[j].ID == sid {
				s.workflowRuns[i].Stages[j].Status = status
				s.workflowRuns[i].Stages[j].TaskID = taskID
				if err != nil {
					s.workflowRuns[i].Stages[j].Error = err.Error()
				}
			}
		}
	}
	s.mu.Unlock()
	s.saveWorkflowRuns()
}
