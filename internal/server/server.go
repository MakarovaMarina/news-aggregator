package server

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/MakarovaMarina/news-aggregator/internal/storage"
	"github.com/gorilla/mux"
)

type Server struct {
	router    *mux.Router
	staticDir string
	storage   *storage.Storage
}

func NewServer(staticDir string, st *storage.Storage) *Server {
	s := &Server{
		router:    mux.NewRouter(),
		staticDir: staticDir,
		storage:   st,
	}
	s.routes()
	return s
}

func (s *Server) Router() http.Handler {
	return s.router
}

func (s *Server) routes() {
	s.router.HandleFunc("/api/news/{count}", s.getNews).Methods("GET")
	s.router.PathPrefix("/").Handler(http.FileServer(http.Dir(s.staticDir)))
}

func (s *Server) getNews(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	countStr := vars["count"]
	count, err := strconv.Atoi(countStr)
	if err != nil || count <= 0 {
		count = 10
	}

	articles, err := s.storage.GetLatest(count)
	if err != nil {
		http.Error(w, "failed to get news", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(articles)
}

// 👇 ДОБАВЬ ЭТУ ЧАСТЬ
func (s *Server) Start(addr string) error {
	return http.ListenAndServe(addr, s.router)
}
