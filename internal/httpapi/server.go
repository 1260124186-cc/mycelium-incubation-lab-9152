package httpapi

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/service"
	"net/http"
	"time"
)

type Server struct {
	service *service.Service
	mux     *http.ServeMux
}

func New(svc *service.Service) *Server {
	server := &Server{service: svc, mux: http.NewServeMux()}
	server.routes()
	return server
}
func (s *Server) routes() {
	s.mux.HandleFunc("/health", s.health)
	s.mux.HandleFunc("/cultures", s.cultures)
	s.mux.HandleFunc("/cultures/", s.cultureRoute)
	s.mux.HandleFunc("/chambers", s.chambers)
	s.mux.HandleFunc("/reports", s.reports)
	s.mux.HandleFunc("/reports/chamber-load", s.chamberLoad)
	s.mux.HandleFunc("/reports/registered", s.registered)
	s.mux.HandleFunc("/validate", s.validate)
}
func (s *Server) Handler() http.Handler               { return s.mux }
func (s *Server) Bootstrap(ctx context.Context) error { return s.service.SeedDemo(ctx) }
func (s *Server) Serve(address string) error {
	httpServer := &http.Server{Addr: address, Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second}
	return httpServer.ListenAndServe()
}
