package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/Guilherme-G-Cadilhe/Go-Observability-OTL-Zipkin-CEP-Server-Api/internal/service-b/models"
	"github.com/Guilherme-G-Cadilhe/Go-Observability-OTL-Zipkin-CEP-Server-Api/internal/service-b/services"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

type WeatherHandler struct {
	temperatureService *services.TemperatureService
	tracer             trace.Tracer
}

// NewWeatherHandler cria um novo handler
func NewWeatherHandler(temperatureService *services.TemperatureService) *WeatherHandler {
	return &WeatherHandler{
		temperatureService: temperatureService,
		tracer:             otel.Tracer("service-b-handler"),
	}
}

// HandleWeather é o endpoint principal que processa CEP e retorna temperatura
func (h *WeatherHandler) HandleWeather(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Cria span para o handler
	ctx, span := h.tracer.Start(ctx, "service-b-handle-weather")
	defer span.End()

	// Só aceita POST
	if r.Method != http.MethodPost {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Decodifica o JSON do request
	var req models.CEPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}
	// Valida o CEP novamente (defesa em profundidade)
	if !h.isValidCEP(req.CEP) {
		fmt.Printf("CEP not valid %s\n", req.CEP)
		h.sendError(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}
	fmt.Println(req.CEP, "req.CEP")

	// Chama o serviço para buscar temperatura
	response, err := h.temperatureService.GetTemperatureByCEP(ctx, req.CEP)
	if err != nil {
		fmt.Printf("Error GetTemperatureByCEP:  %s\n", err)
		// Determina o status HTTP baseado no tipo de erro
		statusCode := h.getStatusCodeFromError(err.Error())
		h.sendError(w, err.Error(), statusCode)
		return
	}

	// Retorna sucesso
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// isValidCEP verifica se o CEP tem exatamente 8 dígitos (mesma validação do Serviço A)
func (h *WeatherHandler) isValidCEP(cep string) bool {
	matched, _ := regexp.MatchString(`^\d{8}$`, cep)
	return matched
}

// getStatusCodeFromError determina o status HTTP baseado na mensagem de erro
func (h *WeatherHandler) getStatusCodeFromError(errorMsg string) int {
	errorMsg = strings.ToLower(errorMsg)

	// CEP não encontrado = 404
	if strings.Contains(errorMsg, "can not find zipcode") ||
		strings.Contains(errorMsg, "not found") {
		return http.StatusNotFound
	}

	// CEP inválido = 422
	if strings.Contains(errorMsg, "invalid zipcode") {
		return http.StatusUnprocessableEntity
	}

	// Qualquer outro erro = 500 (erro interno)
	return http.StatusInternalServerError
}

// sendError envia uma resposta de erro padronizada
func (h *WeatherHandler) sendError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResp := models.ErrorResponse{Message: message}
	json.NewEncoder(w).Encode(errorResp)
}
