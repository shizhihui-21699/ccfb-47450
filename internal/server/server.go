package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"keygen/internal/key"
	"keygen/internal/taxa"
)

type Server struct {
	store *taxa.Store
}

func New(store *taxa.Store) *Server {
	return &Server{store: store}
}

func (s *Server) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/data", s.getData)
	mux.HandleFunc("POST /api/characters", s.addCharacter)
	mux.HandleFunc("POST /api/species", s.addSpecies)
	mux.HandleFunc("PUT /api/species/{id}", s.updateSpecies)
	mux.HandleFunc("DELETE /api/species/{id}", s.deleteSpecies)
	mux.HandleFunc("GET /api/key", s.getKey)
	mux.HandleFunc("GET /api/node-options", s.nodeOptions)
	mux.HandleFunc("PUT /api/overrides/{path...}", s.putOverride)
	mux.HandleFunc("DELETE /api/overrides/{path...}", s.deleteOverride)
	return mux
}

func (s *Server) getData(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Snapshot())
}

func (s *Server) addCharacter(w http.ResponseWriter, r *http.Request) {
	var c taxa.Character
	if err := readJSON(r, &c); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	saved, err := s.store.AddCharacter(c)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

type speciesPayload struct {
	Epithet     string           `json:"epithet"`
	ChineseName string           `json:"chineseName"`
	States      map[string][]int `json:"states"`
}

func (s *Server) addSpecies(w http.ResponseWriter, r *http.Request) {
	var p speciesPayload
	if err := readJSON(r, &p); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	saved, err := s.store.AddSpecies(taxa.Species{
		Epithet: p.Epithet, ChineseName: p.ChineseName, States: p.States,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) updateSpecies(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var p speciesPayload
	if err := readJSON(r, &p); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	err := s.store.UpdateSpecies(id, taxa.Species{
		Epithet: p.Epithet, ChineseName: p.ChineseName, States: p.States,
	})
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) deleteSpecies(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteSpecies(r.PathValue("id")); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) getKey(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, key.Build(s.store.Snapshot()))
}

func (s *Server) nodeOptions(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	data := s.store.Snapshot()
	res := key.Build(data)
	node := key.FindNode(res.Root, path)
	if node == nil {
		writeError(w, http.StatusNotFound, errors.New("节点不存在"))
		return
	}
	if node.Kind != key.KindCouplet {
		writeError(w, http.StatusBadRequest, errors.New("该节点是终点，没有可调整的分区"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"options": key.Options(data, node.SpeciesIDs, node),
		"node":    node,
	})
}

func (s *Server) putOverride(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.PathValue("path"), "/")
	var ov taxa.Override
	if err := readJSON(r, &ov); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.SetOverride(path, ov); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, key.Build(s.store.Snapshot()))
}

func (s *Server) deleteOverride(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.PathValue("path"), "/")
	if err := s.store.DeleteOverride(path); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, key.Build(s.store.Snapshot()))
}

// ---------- JSON 工具 ----------

func readJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("请求体不是合法 JSON: " + err.Error())
	}
	return nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
}
