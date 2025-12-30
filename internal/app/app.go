package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mrxacker/rest-api/internal/domain/users"
	inmemory "github.com/mrxacker/rest-api/internal/repository/in_memory"
)

type HTTPServer struct {
	Port         int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
	Router       http.Handler
	Server       *http.Server
}

func NewHTTPServer(port int, router http.Handler, readTimeout, writeTimeout, idleTimeout time.Duration) *HTTPServer {
	return &HTTPServer{
		Port:         port,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
		Router:       router,
		Server: &http.Server{
			Addr:         fmt.Sprintf(":%d", port),
			Handler:      router,
			ReadTimeout:  readTimeout,
			WriteTimeout: writeTimeout,
			IdleTimeout:  idleTimeout,
		},
	}
}

func RunApp(ctx context.Context) error {
	userRepo := inmemory.NewUserRepo()
	userService := users.NewService(userRepo)
	userHandler := users.NewHandler(userService)

	router := gin.Default()
	apiGroup := router.Group("/api/v1")
	userHandler.RegisterRoutes(apiGroup)

	httpServer := NewHTTPServer(8080, router, 15*time.Second, 15*time.Second, 60*time.Second)

	errChan := make(chan error, 1)

	go httpServer.Run(errChan)

	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received")
		httpServer.GracefulStop()
	case err := <-errChan:
		return err
	}

	return nil
}

func (h *HTTPServer) Run(errChan chan<- error) {
	log.Println("HTTP server starting on :8080")
	if err := h.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		errChan <- err
	}
}

func (h *HTTPServer) GracefulStop() {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	h.Server.Shutdown(shutdownCtx)
	log.Println("HTTP server stopped gracefully")

}
