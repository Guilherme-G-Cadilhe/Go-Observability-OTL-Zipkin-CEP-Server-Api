package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Guilherme-G-Cadilhe/Go-Observability-OTL-Zipkin-CEP-Server-Api/internal/service-a/handlers"

	"github.com/gorilla/mux"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/zipkin"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

func main() {
	// Configura OpenTelemetry
	cleanup, err := setupTracing()
	if err != nil {
		log.Fatalf("Failed to setup tracing: %v", err)
	}
	defer cleanup()

	// URL do Serviço B (pode vir de variável de ambiente)
	serviceBURL := getEnv("SERVICE_B_URL", "http://service-b:8081")

	// Cria o handler
	cepHandler := handlers.NewCEPHandler(serviceBURL)

	// Configura o router
	router := mux.NewRouter()

	// Endpoint principal - recebe POST com CEP
	router.HandleFunc("/cep", cepHandler.HandleCEP).Methods("POST")

	// Health check (útil para Docker/Kubernetes)
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Adiciona instrumentação do OpenTelemetry ao servidor HTTP
	handler := otelhttp.NewHandler(router, "service-a")

	// Configura o servidor
	server := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	// Canal para capturar sinais de sistema (Ctrl+C, etc.)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Inicia o servidor em uma goroutine
	go func() {
		log.Println("Service A starting on port 8080...")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Aguarda sinal de parada
	<-quit
	log.Println("Shutting down Service A...")

	// Graceful shutdown com timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Service A stopped")
}

// setupTracing configura o OpenTelemetry com Zipkin
func setupTracing() (func(), error) {
	// URL do Zipkin (pode vir de variável de ambiente)
	zipkinURL := getEnv("ZIPKIN_URL", "http://zipkin:9411/api/v2/spans")

	// Cria o exporter para Zipkin
	exporter, err := zipkin.New(zipkinURL)
	if err != nil {
		return nil, err
	}

	// Configura o resource (identifica nosso serviço)
	resource := resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceNameKey.String("service-a"),
		semconv.ServiceVersionKey.String("1.0.0"),
	)

	// Cria o TracerProvider
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource),
	)

	// Define como o TracerProvider global
	otel.SetTracerProvider(tp)

	// Função de cleanup
	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		tp.Shutdown(ctx)
	}

	return cleanup, nil
}

// getEnv pega variável de ambiente com valor padrão
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
