package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Guilherme-G-Cadilhe/Go-Observability-OTL-Zipkin-CEP-Server-Api/internal/service-b/clients"
	"github.com/Guilherme-G-Cadilhe/Go-Observability-OTL-Zipkin-CEP-Server-Api/internal/service-b/handlers"
	"github.com/Guilherme-G-Cadilhe/Go-Observability-OTL-Zipkin-CEP-Server-Api/internal/service-b/services"
	config "github.com/Guilherme-G-Cadilhe/Go-Observability-OTL-Zipkin-CEP-Server-Api/internal/shared"

	"github.com/gorilla/mux"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/zipkin"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

func main() {
	cfg := config.LoadConfig()
	// Configura OpenTelemetry
	cleanup, err := setupTracing(cfg.ZipkinURL)
	if err != nil {
		log.Fatalf("Failed to setup tracing: %v", err)
	}
	defer cleanup()

	// Cria os clientes
	viaCEPClient := clients.NewViaCEPClient()
	weatherClient := clients.NewWeatherClient(cfg.WeatherAPIKey)

	// Cria o serviço (injeta os clientes)
	temperatureService := services.NewTemperatureService(viaCEPClient, weatherClient)

	// Cria o handler (injeta o serviço)
	weatherHandler := handlers.NewWeatherHandler(temperatureService)

	// Configura o router
	router := mux.NewRouter()

	// Endpoint principal - recebe POST com CEP
	router.HandleFunc("/weather", weatherHandler.HandleWeather).Methods("POST")

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Adiciona instrumentação do OpenTelemetry
	handler := otelhttp.NewHandler(router, "service-b")

	// Configura o servidor
	server := &http.Server{
		Addr:    ":8081", // Porta diferente do Serviço A
		Handler: handler,
	}

	// Canal para capturar sinais de sistema
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Inicia o servidor em uma goroutine
	go func() {
		log.Println("Service B starting on port 8081...")
		log.Printf("WeatherAPI key configured: %s", maskAPIKey(cfg.WeatherAPIKey))

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Aguarda sinal de parada
	<-quit
	log.Println("Shutting down Service B...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Service B stopped")
}

// setupTracing configura o OpenTelemetry com Zipkin (mesmo do Serviço A)
func setupTracing(zipkinURL string) (func(), error) {

	exporter, err := zipkin.New(zipkinURL)
	if err != nil {
		return nil, err
	}

	// Resource identifica este serviço como "service-b"
	resource := resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceNameKey.String("service-b"), // Nome diferente!
		semconv.ServiceVersionKey.String("1.0.0"),
	)

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource),
	)

	otel.SetTracerProvider(tp)

	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		tp.Shutdown(ctx)
	}

	return cleanup, nil
}

func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "****"
	}
	return key[:4] + "****" + key[len(key)-4:]
}
