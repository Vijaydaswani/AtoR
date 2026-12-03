package console

import (
	"fmt"
	"net/http"
	"strconv"

	"ator/internal/model"
	"ator/internal/service"
)

// SessionToken is published only to the owner's mode-0600 runtime discovery file.
func (s *Server) SessionToken() string { return s.token }
func (s *Server) serviceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/services", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, s.services.List()) })
	mux.HandleFunc("POST /api/services", func(w http.ResponseWriter, r *http.Request) {
		var in service.Config
		if err := decode(w, r, &in); err != nil {
			problem(w, 400, err)
			return
		}
		v, err := s.services.Create(r.Context(), in)
		if err != nil {
			problem(w, 400, err)
			return
		}
		respond(w, 201, v)
	})
	mux.HandleFunc("GET /api/services/{name}", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.services.Get(r.PathValue("name"))
		if err != nil {
			problem(w, 404, err)
			return
		}
		respond(w, 200, v)
	})
	mux.HandleFunc("POST /api/services/{name}/model", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Model        string   `json:"model"`
			BaseURL      string   `json:"baseURL"`
			AllowCloud   bool     `json:"allowCloud"`
			Capabilities []string `json:"capabilities"`
		}
		if err := decode(w, r, &in); err != nil {
			problem(w, 400, err)
			return
		}
		if in.Model == "" {
			problem(w, 400, fmt.Errorf("model is required"))
			return
		}
		v, err := s.services.UpdateModel(r.Context(), r.PathValue("name"), in.Model, in.BaseURL, in.AllowCloud, in.Capabilities)
		if err != nil {
			problem(w, 409, err)
			return
		}
		respond(w, 200, v)
	})
	for _, action := range []string{"start", "stop", "restart"} {
		mux.HandleFunc("POST /api/services/{name}/"+action, func(w http.ResponseWriter, r *http.Request) {
			name := r.PathValue("name")
			var v service.Snapshot
			var err error
			if action != "start" {
				v, err = s.services.Stop(name)
			}
			if err == nil && action != "stop" {
				v, err = s.services.Start(r.Context(), name)
			}
			if err != nil {
				problem(w, 409, err)
				return
			}
			respond(w, 200, v)
		})
	}
	mux.HandleFunc("DELETE /api/services/{name}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.services.Remove(r.PathValue("name")); err != nil {
			problem(w, 409, err)
			return
		}
		respond(w, 200, map[string]bool{"removed": true})
	})
	mux.HandleFunc("GET /api/services/{name}/logs", func(w http.ResponseWriter, r *http.Request) {
		after, tail := 0, 100
		var err error
		if q := r.URL.Query().Get("after"); q != "" {
			after, err = strconv.Atoi(q)
			if err != nil || after < 0 {
				problem(w, 400, fmt.Errorf("invalid log cursor"))
				return
			}
			tail = -1
		}
		if q := r.URL.Query().Get("tail"); q != "" {
			tail, err = strconv.Atoi(q)
			if err != nil || tail < 0 || tail > 1000 {
				problem(w, 400, fmt.Errorf("tail must be between 0 and 1000"))
				return
			}
		}
		v, err := s.services.Logs(r.PathValue("name"), after, tail)
		if err != nil {
			problem(w, 404, err)
			return
		}
		respond(w, 200, v)
	})
	mux.HandleFunc("POST /api/services/{name}/tasks", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Task    string          `json:"task"`
			History []model.Message `json:"history"`
		}
		if err := decode(w, r, &in); err != nil {
			problem(w, 400, err)
			return
		}
		v, err := s.services.Submit(r.PathValue("name"), in.Task, in.History)
		if err != nil {
			problem(w, 409, err)
			return
		}
		respond(w, 202, v)
	})
	mux.HandleFunc("GET /api/service-tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.services.Task(r.PathValue("id"))
		if err != nil {
			problem(w, 404, err)
			return
		}
		respond(w, 200, v)
	})
	mux.HandleFunc("POST /api/service-tasks/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		if err := s.services.CancelTask(r.PathValue("id")); err != nil {
			problem(w, 404, err)
			return
		}
		respond(w, 200, map[string]bool{"cancelling": true})
	})
}
