package models

// CEPRequest - mesmo modelo do Serviço A (reutilizamos)
type CEPRequest struct {
	CEP string `json:"cep"`
}

// ErrorResponse - resposta de erro padronizada
type ErrorResponse struct {
	Message string `json:"message"`
}

// TemperatureResponse - resposta final com temperaturas
type TemperatureResponse struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

// ViaCEPResponse - estrutura que a API ViaCEP retorna
type ViaCEPResponse struct {
	CEP         string      `json:"cep"`
	Logradouro  string      `json:"logradouro"`
	Complemento string      `json:"complemento"`
	Bairro      string      `json:"bairro"`
	Localidade  string      `json:"localidade"` // Nome da cidade
	UF          string      `json:"uf"`         // Estado
	Erro        interface{} `json:"erro"`       // Aceita bool ou string
}

// WeatherAPIResponse - estrutura que a WeatherAPI retorna
// Simplificamos só com os campos que precisamos
// WeatherAPI - tipos nomeados
type Location struct {
	Name string `json:"name"`
}

type Current struct {
	TempC float64 `json:"temp_c"`
}

type WeatherAPIResponse struct {
	Location Location `json:"location"`
	Current  Current  `json:"current"`
}

func (v *ViaCEPResponse) HasError() bool {
	if v.Erro == nil {
		return false
	}

	switch erro := v.Erro.(type) {
	case bool:
		return erro
	case string:
		return erro == "true" || erro == "1"
	default:
		return false
	}
}
