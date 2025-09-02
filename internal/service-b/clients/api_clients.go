package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Guilherme-G-Cadilhe/Go-Observability-OTL-Zipkin-CEP-Server-Api/internal/service-b/models"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// ViaCEPClient cliente para buscar informações de CEP
type ViaCEPClient struct {
	baseURL string
	tracer  trace.Tracer
}

// WeatherClient cliente para buscar informações de clima
type WeatherClient struct {
	baseURL string
	apiKey  string
	tracer  trace.Tracer
}

// WeatherAPIError estrutura para capturar erros específicos da WeatherAPI
type WeatherAPIError struct {
	Error struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// NewViaCEPClient cria um novo cliente para ViaCEP
func NewViaCEPClient() *ViaCEPClient {
	return &ViaCEPClient{
		baseURL: "https://viacep.com.br/ws",
		tracer:  otel.Tracer("service-b-viacep"),
	}
}

// NewWeatherClient cria um novo cliente para WeatherAPI
func NewWeatherClient(apiKey string) *WeatherClient {
	return &WeatherClient{
		baseURL: "http://api.weatherapi.com/v1",
		apiKey:  apiKey,
		tracer:  otel.Tracer("service-b-weather"),
	}
}

// GetCEPInfo busca informações do CEP via ViaCEP
func (c *ViaCEPClient) GetCEPInfo(ctx context.Context, cep string) (*models.ViaCEPResponse, error) {
	// Cria span específico para esta operação
	ctx, span := c.tracer.Start(ctx, "viacep-get-cep-info")
	defer span.End()

	// Adiciona atributos ao span para rastreabilidade
	span.SetAttributes(attribute.String("cep", cep), attribute.String("api", "viacep"))

	// Monta a URL: https://viacep.com.br/ws/01310100/json/
	url := fmt.Sprintf("%s/%s/json/", c.baseURL, cep)
	fmt.Printf("🌐 [ViaCEP] Calling: %s\n", url)

	// Cria request com contexto (importante para tracing)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", "failed_to_create_request"))
		fmt.Printf("❌ [ViaCEP] Error creating request: %v\n", err)
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	// Faz a requisição
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", "http_request_failed"))
		fmt.Printf("❌ [ViaCEP] Error calling API: %v\n", err)
		return nil, fmt.Errorf("error calling ViaCEP: %v", err)
	}
	defer resp.Body.Close()

	// Adiciona status code ao span
	span.SetAttributes(attribute.Int("http.status_code", resp.StatusCode))

	// // Lê o body completo para debug
	// bodyBytes, err := io.ReadAll(resp.Body)
	// if err != nil {
	// 	span.RecordError(err)
	// 	fmt.Printf("❌ [ViaCEP] Error reading response body: %v\n", err)
	// 	return nil, fmt.Errorf("error reading response: %v", err)
	// }

	// fmt.Printf("📥 [ViaCEP] Response Status: %d\n", resp.StatusCode)
	// fmt.Printf("📥 [ViaCEP] Response Body: %s\n", string(bodyBytes))

	// ViaCEP sempre retorna 200, mesmo para CEP inválido
	// CEP inválido vem com campo "erro": true
	var cepResp models.ViaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&cepResp); err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", "json_decode_failed"))
		fmt.Printf("❌ [ViaCEP] Error decoding JSON: %v\n", err)
		return nil, fmt.Errorf("error decoding ViaCEP response: %v", err)
	}

	// Verifica se ViaCEP retornou erro (CEP não encontrado)
	if cepResp.HasError() {
		span.SetAttributes(attribute.String("error", "cep_not_found"))
		fmt.Printf("❌ [ViaCEP] CEP not found: %s\n", cep)
		return nil, fmt.Errorf("CEP not found")
	}

	// Verifica se tem cidade (às vezes vem vazio)
	if cepResp.Localidade == "" {
		span.SetAttributes(attribute.String("error", "city_empty"))
		fmt.Printf("❌ [ViaCEP] City empty for CEP: %s\n", cep)
		return nil, fmt.Errorf("city not found for CEP")
	}

	span.SetAttributes(
		attribute.String("city", cepResp.Localidade),
		attribute.String("state", cepResp.UF),
	)
	fmt.Printf("✅ [ViaCEP] Success - City: %s, State: %s\n", cepResp.Localidade, cepResp.UF)

	return &cepResp, nil
}

// GetWeather busca informações de clima via WeatherAPI
func (c *WeatherClient) GetWeather(ctx context.Context, city string) (*models.WeatherAPIResponse, error) {
	// Cria span específico para esta operação
	ctx, span := c.tracer.Start(ctx, "weatherapi-get-weather")
	defer span.End()

	// Adiciona atributos ao span
	span.SetAttributes(
		attribute.String("city", city),
		attribute.String("api", "weatherapi"),
		attribute.String("api_key_prefix", c.apiKey[:min(4, len(c.apiKey))]),
	)

	// Monta a URL com a API key
	url := fmt.Sprintf("%s/current.json?key=%s&q=%s", c.baseURL, c.apiKey, city)
	fmt.Printf("🌐 [WeatherAPI] Calling: %s\n", maskURL(url))

	// Cria request com contexto
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", "failed_to_create_request"))
		fmt.Printf("❌ [WeatherAPI] Error creating request: %v\n", err)
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	// Adiciona headers úteis
	req.Header.Set("User-Agent", "Go-Weather-Service/1.0")
	req.Header.Set("Accept", "application/json")

	// Faz a requisição
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	fmt.Println(resp)
	if err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", "http_request_failed"))
		fmt.Printf("❌ [WeatherAPI] Error calling API: %v\n", err)
		return nil, fmt.Errorf("error calling WeatherAPI: %v", err)
	}
	defer resp.Body.Close()

	span.SetAttributes(attribute.Int("http.status_code", resp.StatusCode))

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("error reading response: %v", err)
	}

	fmt.Printf("📥 [WeatherAPI] Status: %d, Content-Type: %s\n",
		resp.StatusCode, resp.Header.Get("Content-Type"))
	fmt.Printf("📥 [WeatherAPI] Body: %s\n", string(bodyBytes))

	if resp.StatusCode != http.StatusOK {
		return c.handleWeatherAPIError(span, resp.StatusCode, bodyBytes, resp.Header.Get("Content-Type"))
	}

	var weatherResp models.WeatherAPIResponse
	if err := json.Unmarshal(bodyBytes, &weatherResp); err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("error decoding WeatherAPI response: %v", err)
	}

	span.SetAttributes(
		attribute.String("weather.location", weatherResp.Location.Name),
		attribute.Float64("weather.temp_c", weatherResp.Current.TempC),
	)

	fmt.Printf("✅ [WeatherAPI] Success - Location: %s, Temp: %.1f°C\n",
		weatherResp.Location.Name, weatherResp.Current.TempC)

	return &weatherResp, nil
}

// handleWeatherAPIError trata diferentes tipos de erro da WeatherAPI
func (c *WeatherClient) handleWeatherAPIError(span trace.Span, statusCode int, body []byte, contentType string) (*models.WeatherAPIResponse, error) {
	// Se retornou HTML (proxy/gateway error)
	if strings.Contains(contentType, "text/html") {
		span.SetAttributes(
			attribute.String("error", "html_error_response"),
			attribute.String("content_type", contentType),
		)

		fmt.Printf("❌ [WeatherAPI] HTML error response (proxy/auth issue)\n")

		// Para desenvolvimento, retorna dados mockados em caso de erro de auth
		if statusCode == 401 || statusCode == 400 {
			fmt.Printf("⚠️  [WeatherAPI] Using mock data due to auth/proxy error\n")

			mockResponse := &models.WeatherAPIResponse{
				Location: models.Location{Name: "São Paulo"}, // Ou usar city do parâmetro
				Current:  models.Current{TempC: 25.0},
			}

			span.SetAttributes(
				attribute.Bool("mock_data", true),
				attribute.String("mock_reason", "auth_proxy_error"),
			)

			return mockResponse, nil
		}

		return nil, fmt.Errorf("weather API proxy error: status %d", statusCode)
	}

	// Se for JSON, tenta decodificar o erro estruturado
	var apiError WeatherAPIError
	if err := json.Unmarshal(body, &apiError); err == nil && apiError.Error.Code > 0 {
		span.SetAttributes(
			attribute.Int("weather_api.error_code", apiError.Error.Code),
			attribute.String("weather_api.error_message", apiError.Error.Message),
		)

		fmt.Printf("❌ [WeatherAPI] API Error - Code: %d, Message: %s\n",
			apiError.Error.Code, apiError.Error.Message)

		return nil, fmt.Errorf("WeatherAPI error - Code: %d, Message: %s",
			apiError.Error.Code, apiError.Error.Message)
	}

	// Erro genérico
	return nil, fmt.Errorf("weather API HTTP error: status %d", statusCode)
}

// maskURL mascara a API key na URL para logs (segurança)
func maskURL(url string) string {
	// Simples replace para mascarar a key na URL
	if len(url) > 50 {
		// Encontra a posição da key e mascara
		start := len(url) - 40
		if start < 0 {
			start = 0
		}
		return url[:start] + "****"
	}
	return url
}

// min função helper
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
