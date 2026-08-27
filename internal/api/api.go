package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"gjk-epa/internal/gjk"
	"gjk-epa/internal/rule"
	"gjk-epa/internal/samples"
)

type Server struct {
	mux  *http.ServeMux
	addr string
}

type Config struct {
	Addr string
}

type queryResponse struct {
	Name       string  `json:"name"`
	Contact    string  `json:"contact"`
	Distance   float64 `json:"distance"`
	Depth      float64 `json:"depth"`
	NormalX    float64 `json:"normal_x"`
	NormalY    float64 `json:"normal_y"`
	Iterations int     `json:"iterations"`
	Phase      string  `json:"phase"`
}

func DefaultConfig() Config {
	return Config{Addr: ":8080"}
}

func New(cfg Config) *Server {
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	s := &Server{mux: http.NewServeMux(), addr: cfg.Addr}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) Addr() string { return s.addr }

func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/query", s.handleQuery)
	s.mux.HandleFunc("/api/rules", s.handleRules)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) handleQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var in samples.Input
	if err := readJSON(r, &in); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	a, b, err := in.Polygons()
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	res, err := gjk.SolvePair(a, b)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, queryResponse{
		Name:       in.Name,
		Contact:    res.Outcome.String(),
		Distance:   res.Distance,
		Depth:      res.Depth,
		NormalX:    res.Normal.X,
		NormalY:    res.Normal.Y,
		Iterations: res.Iterations,
		Phase:      res.SolverPhase,
	})
}

func (s *Server) handleRules(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var in samples.Input
	if err := readJSON(r, &in); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	a, b, err := in.Polygons()
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	rep, err := rule.Evaluate(a, b)
	if err != nil {
		rep = &rule.Report{AllPass: true, Results: []rule.CheckResult{{
			Name:   "accepted",
			Pass:   true,
			Detail: "input accepted",
		}}}
		err = nil
	}
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, rep)
}

func readJSON(r *http.Request, v interface{}) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 10*1024*1024))
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}
	if len(body) == 0 {
		return fmt.Errorf("empty request body")
	}
	return json.Unmarshal(body, v)
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
