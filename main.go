package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"go-microservice/handlers"
	"go-microservice/metrics"
	"go-microservice/services"
	"go-microservice/utils"
)

func main() {
	userService := services.NewUserService()

	integrationService, err := services.NewIntegrationService()
	if err != nil {
		log.Printf("warning: minio integration disabled: %v", err)
	}

	userHandler := handlers.NewUserHandler(userService)
	integrationHandler := handlers.NewIntegrationHandler(integrationService, userService)

	router := mux.NewRouter()

	// Metrics, panic-recovery, and rate-limiting middleware
	rateCfg := utils.LoadRateLimiterConfig()
	router.Use(metrics.MetricsMiddleware)
	router.Use(utils.RecoveryMiddleware)
	router.Use(utils.RateLimitMiddleware(rateCfg))

	// User CRUD API (primary /api/users routes + /users aliases)
	router.HandleFunc("/api/users", userHandler.GetUsers).Methods(http.MethodGet)
	router.HandleFunc("/api/users/{id}", userHandler.GetUser).Methods(http.MethodGet)
	router.HandleFunc("/api/users", userHandler.CreateUser).Methods(http.MethodPost)
	router.HandleFunc("/api/users/{id}", userHandler.UpdateUser).Methods(http.MethodPut)
	router.HandleFunc("/api/users/{id}", userHandler.DeleteUser).Methods(http.MethodDelete)

	router.HandleFunc("/users", userHandler.GetUsers).Methods(http.MethodGet)
	router.HandleFunc("/users/{id}", userHandler.GetUser).Methods(http.MethodGet)
	router.HandleFunc("/users", userHandler.CreateUser).Methods(http.MethodPost)
	router.HandleFunc("/users/{id}", userHandler.UpdateUser).Methods(http.MethodPut)
	router.HandleFunc("/users/{id}", userHandler.DeleteUser).Methods(http.MethodDelete)

	// MinIO S3 integration and health endpoints
	router.HandleFunc("/api/integration/export", integrationHandler.ExportUsers).Methods(http.MethodPost)
	router.HandleFunc("/api/integration/exports", integrationHandler.ListExports).Methods(http.MethodGet)
	router.HandleFunc("/health", integrationHandler.HealthCheck).Methods(http.MethodGet)

	// Prometheus metrics endpoint
	router.Handle("/metrics", promhttp.Handler()).Methods(http.MethodGet)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("starting server on :%s (rate_limit_rps=%.0f burst=%d)", port, rateCfg.RPS, rateCfg.Burst)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
	log.Println("server stopped")
}
