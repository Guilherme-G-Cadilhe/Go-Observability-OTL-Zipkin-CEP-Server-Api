package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"

	"github.com/Guilherme-G-Cadilhe/Go-Observability-OTL-Zipkin-CEP-Server-Api/internal/service-a/models"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

type CEPHandler struct {
	serviceBURL string
	tracer      trace.Tracer
}

// NewCEPHandler cria um novo handler
func NewCEPHandler(serviceBURL string) *CEPHandler {
	return &CEPHandler{
		serviceBURL: serviceBURL,
		tracer:      otel.Tracer("service-a"),
	}
}

// HandleCEP é o endpoint principal que recebe o CEP
func (h *CEPHandler) HandleCEP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Inicia um span para rastreamento
	ctx, span := h.tracer.Start(ctx, "service-a-handle-cep")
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

	// Valida o CEP (8 dígitos, só números)
	if !h.isValidCEP(req.CEP) {
		h.sendError(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	// Chama o Serviço B
	response, err := h.callServiceB(ctx, req.CEP)
	if err != nil {
		// Se o Serviço B retornou erro, repassa o mesmo erro
		h.sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Retorna a resposta do Serviço B
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// isValidCEP verifica se o CEP tem exatamente 8 dígitos
func (h *CEPHandler) isValidCEP(cep string) bool {
	// Regex para validar: exatamente 8 dígitos
	matched, _ := regexp.MatchString(`^\d{8}$`, cep)
	return matched
}

// callServiceB faz a chamada HTTP para o Serviço B
func (h *CEPHandler) callServiceB(ctx context.Context, cep string) (*models.TemperatureResponse, error) {
	// Cria um span para a chamada ao Serviço B
	ctx, span := h.tracer.Start(ctx, "call-service-b")
	defer span.End()

	// Prepara o request para o Serviço B
	reqBody := models.CEPRequest{CEP: cep}
	jsonData, _ := json.Marshal(reqBody)

	// Cria o request HTTP
	req, err := http.NewRequestWithContext(ctx, "POST", h.serviceBURL+"/weather", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Faz a chamada
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error calling service B: %v", err)
	}
	defer resp.Body.Close()

	// Se o Serviço B retornou erro, trata aqui
	if resp.StatusCode != http.StatusOK {
		var errorResp models.ErrorResponse
		json.NewDecoder(resp.Body).Decode(&errorResp)
		return nil, fmt.Errorf("%s", errorResp.Message)
	}

	// Decodifica a resposta de sucesso
	var tempResp models.TemperatureResponse
	if err := json.NewDecoder(resp.Body).Decode(&tempResp); err != nil {
		return nil, fmt.Errorf("error decoding response: %v", err)
	}

	return &tempResp, nil
}

// sendError envia uma resposta de erro padronizada
func (h *CEPHandler) sendError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResp := models.ErrorResponse{Message: message}
	json.NewEncoder(w).Encode(errorResp)
}
