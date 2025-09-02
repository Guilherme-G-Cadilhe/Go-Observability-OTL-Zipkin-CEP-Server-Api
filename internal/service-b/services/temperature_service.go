package services

import (
	"context"
	"fmt"

	"github.com/Guilherme-G-Cadilhe/Go-Observability-OTL-Zipkin-CEP-Server-Api/internal/service-b/clients"
	"github.com/Guilherme-G-Cadilhe/Go-Observability-OTL-Zipkin-CEP-Server-Api/internal/service-b/models"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

// TemperatureService orquestra as chamadas para buscar temperatura
type TemperatureService struct {
	viaCEPClient  *clients.ViaCEPClient
	weatherClient *clients.WeatherClient
	tracer        trace.Tracer
}

// NewTemperatureService cria um novo serviço de temperatura
func NewTemperatureService(viaCEPClient *clients.ViaCEPClient, weatherClient *clients.WeatherClient) *TemperatureService {
	return &TemperatureService{
		viaCEPClient:  viaCEPClient,
		weatherClient: weatherClient,
		tracer:        otel.Tracer("service-b-temperature"),
	}
}

// GetTemperatureByCEP busca temperatura a partir de um CEP
func (s *TemperatureService) GetTemperatureByCEP(ctx context.Context, cep string) (*models.TemperatureResponse, error) {
	// Span principal para toda a operação
	ctx, span := s.tracer.Start(ctx, "get-temperature-by-cep")
	defer span.End()

	// Passo 1: Busca informações do CEP
	cepInfo, err := s.getCEPInfo(ctx, cep)
	// LOG Retorno completo
	fmt.Println(cepInfo)
	if err != nil {
		return nil, err
	}

	// LOG localidade
	fmt.Println(cepInfo.Localidade)
	// Passo 2: Busca temperatura da cidade
	weatherInfo, err := s.getWeatherInfo(ctx, cepInfo.Localidade)
	if err != nil {
		return nil, err
	}

	// Passo 3: Converte temperaturas e monta resposta
	response := &models.TemperatureResponse{
		City:  cepInfo.Localidade,
		TempC: weatherInfo.Current.TempC,
		TempF: s.celsiusToFahrenheit(weatherInfo.Current.TempC),
		TempK: s.celsiusToKelvin(weatherInfo.Current.TempC),
	}

	return response, nil
}

// getCEPInfo busca informações do CEP (com span próprio)
func (s *TemperatureService) getCEPInfo(ctx context.Context, cep string) (*models.ViaCEPResponse, error) {
	ctx, span := s.tracer.Start(ctx, "get-cep-info")
	defer span.End()

	cepInfo, err := s.viaCEPClient.GetCEPInfo(ctx, cep)
	if err != nil {
		// Se erro contém "not found", é 404, senão é 422
		if contains(err.Error(), "not found") {
			return nil, fmt.Errorf("can not find zipcode")
		}
		return nil, fmt.Errorf("invalid zipcode")
	}

	return cepInfo, nil
}

// getWeatherInfo busca informações do clima (com span próprio)
func (s *TemperatureService) getWeatherInfo(ctx context.Context, city string) (*models.WeatherAPIResponse, error) {
	ctx, span := s.tracer.Start(ctx, "get-weather-info")
	defer span.End()

	weatherInfo, err := s.weatherClient.GetWeather(ctx, city)
	if err != nil {
		fmt.Printf("Error getting weather info %s\n", err)
		return nil, fmt.Errorf("error getting weather info: %v", err)
	}

	return weatherInfo, nil
}

// Conversões de temperatura (fórmulas do enunciado)

// celsiusToFahrenheit converte Celsius para Fahrenheit
// Fórmula: F = C * 1,8 + 32
func (s *TemperatureService) celsiusToFahrenheit(celsius float64) float64 {
	return celsius*1.8 + 32
}

// celsiusToKelvin converte Celsius para Kelvin
// Fórmula: K = C + 273
func (s *TemperatureService) celsiusToKelvin(celsius float64) float64 {
	return celsius + 273
}

// contains verifica se uma string contém uma substring (helper simples)
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
