package config

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

// Config estrutura para todas as configurações
type Config struct {
	WeatherAPIKey string
	ZipkinURL     string
	ServiceBURL   string
}

// LoadConfig carrega configurações usando Viper
func LoadConfig() *Config {
	// Configura o Viper
	viper.SetConfigName(".env")   // Nome do arquivo (sem extensão)
	viper.SetConfigType("env")    // Tipo do arquivo
	viper.AddConfigPath(".")      // Procura na raiz do projeto
	viper.AddConfigPath("./")     // Procura no diretório atual
	viper.AddConfigPath("../")    // Procura um nível acima (para quando roda de cmd/)
	viper.AddConfigPath("../../") // Procura dois níveis acima

	// Permite usar variáveis de ambiente também
	viper.AutomaticEnv()

	// Tenta ler o arquivo .env
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Warning: Could not read .env file: %v", err)
		log.Println("Using environment variables or defaults...")
	} else {
		// '\\' para Windows
		log.Printf("Using config file: %s", strings.Split(viper.ConfigFileUsed(), "\\")[len(strings.Split(viper.ConfigFileUsed(), "\\"))-1])
	}

	// Define valores padrão
	viper.SetDefault("WEATHER_API_KEY", "fake-api-key-for-testing")
	viper.SetDefault("ZIPKIN_URL", "http://zipkin:9411/api/v2/spans")
	viper.SetDefault("SERVICE_B_URL", "http://service-b:8081")

	// Monta a struct Config
	config := &Config{
		WeatherAPIKey: viper.GetString("WEATHER_API_KEY"),
		ZipkinURL:     viper.GetString("ZIPKIN_URL"),
		ServiceBURL:   viper.GetString("SERVICE_B_URL"),
	}

	// Log para debug (sem mostrar API key completa por segurança)
	log.Printf("Config loaded - WeatherAPI key: %s...%s",
		config.WeatherAPIKey[:min(4, len(config.WeatherAPIKey))],
		config.WeatherAPIKey[max(0, len(config.WeatherAPIKey)-4):])
	log.Printf("Config loaded - Zipkin URL: %s", config.ZipkinURL)

	return config
}

// Funções helper para evitar panic
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
