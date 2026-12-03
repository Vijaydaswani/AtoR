package console

import (
	"ator/internal/connector"
	"ator/internal/mcp"
	"encoding/json"
	"runtime"
	"time"
)

// metrics is intentionally process-scoped. It gives the console useful live
// runtime telemetry without pretending to be an OS-wide monitoring agent.
func (s *Server) metrics() map[string]any {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	s.mu.Lock()
	jobs := append([]*Job(nil), make([]*Job, 0, len(s.jobs))...)
	for _, j := range s.jobs {
		jobs = append(jobs, j)
	}
	s.mu.Unlock()
	active, completed, failed, tokens := 0, 0, 0, 0
	for _, j := range jobs {
		switch j.Status {
		case "RUNNING":
			active++
		case "SUCCEEDED":
			completed++
		case "FAILED":
			failed++
		}
		if j.Result != nil {
			b, _ := json.Marshal(j.Result)
			var result struct {
				AccountedTokens int `json:"accountedTokens"`
			}
			_ = json.Unmarshal(b, &result)
			tokens += result.AccountedTokens
		}
	}
	services := s.services.List()
	runningServices := 0
	for _, service := range services {
		if service.Status == "BUSY" || service.Status == "QUEUED" {
			runningServices++
		}
	}
	connectors, _ := connector.List(s.home)
	mcpServers, _ := mcp.List(s.home)
	return map[string]any{
		"timestamp":     time.Now().UTC().Format(time.RFC3339Nano),
		"uptimeSeconds": int(time.Since(s.startedAt).Seconds()),
		"agents":        map[string]any{"total": len(services), "activeRuns": active, "completedRuns": completed, "failedRuns": failed},
		"services":      map[string]any{"total": len(services), "running": runningServices},
		"mcp":           map[string]any{"total": len(mcpServers)},
		"connectors":    map[string]any{"total": len(connectors)},
		"tokens":        map[string]any{"accounted": tokens},
		"memory":        map[string]any{"heapBytes": mem.HeapAlloc, "systemBytes": mem.Sys, "goroutines": runtime.NumGoroutine()},
		"cpu":           map[string]any{"available": false, "reason": "process CPU sampling is not available in this runtime"},
		"network":       map[string]any{"available": false, "reason": "network counters require an optional host metrics collector"},
	}
}
