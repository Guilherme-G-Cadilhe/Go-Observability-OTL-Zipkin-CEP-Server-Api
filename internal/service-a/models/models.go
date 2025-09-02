package models

// CEPRequest representa o request com CEP que vamos receber
type CEPRequest struct {
	CEP string `json:"cep"`
}

// ErrorResponse representa uma resposta de erro padronizada
type ErrorResponse struct {
	Message string `json:"message"`
}

// TemperatureResponse representa a resposta final com temperaturas
type TemperatureResponse struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}
