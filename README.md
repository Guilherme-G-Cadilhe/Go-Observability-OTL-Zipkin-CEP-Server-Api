# Sistema de Temperatura por CEP

Sistema distribuído em Go que recebe um CEP e retorna informações de temperatura da cidade correspondente, implementando OpenTelemetry e Zipkin para observabilidade.

## 🏗️ Arquitetura

```
Cliente → Serviço A (validação) → Serviço B (orquestração) → APIs Externas
                ↓
            Zipkin (observabilidade)
```

### Serviços

- **Serviço A** (porta 8080): Recebe e valida CEP
- **Serviço B** (porta 8081): Busca localização e temperatura
- **Zipkin** (porta 9411): Interface de observabilidade

## 🚀 Como Executar

### Pré-requisitos

- Docker e Docker Compose instalados
- Opcionalmente: API key da WeatherAPI (projeto funciona com fake key para testes)

### Executar o sistema completo

```bash
# Clone o repositório
git clone <repo>
cd Go-Observability-OTL-Zipkin-CEP-Server-Api

# Inicia todos os serviços
docker-compose up --build

# Para parar
docker-compose down
```

### Aguarde alguns segundos para todos os serviços subirem!

## 🧪 Testando o Sistema

### 1. Teste de sucesso

```bash
curl -X POST http://localhost:8080/cep \
  -H "Content-Type: application/json" \
  -d '{"cep": "01310100"}'
```

Resposta esperada:

```json
{
  "city": "São Paulo",
  "temp_C": 25.0,
  "temp_F": 77.0,
  "temp_K": 298.0
}
```

### 2. Teste de CEP inválido (422)

```bash
curl -X POST http://localhost:8080/cep \
  -H "Content-Type: application/json" \
  -d '{"cep": "123"}'
```

### 3. Teste de CEP não encontrado (404)

```bash
curl -X POST http://localhost:8080/cep \
  -H "Content-Type: application/json" \
  -d '{"cep": "00000000"}'
```

### 4. Health checks

```bash
# Serviço A
curl http://localhost:8080/health

# Serviço B
curl http://localhost:8081/health
```

## 📊 Observabilidade com Zipkin

1. Acesse: http://localhost:9411
2. Clique em "Run Query" para ver os traces
3. Clique em um trace para ver detalhes dos spans

### O que você verá:

- Span do Serviço A recebendo request
- Span da chamada A → B
- Spans do Serviço B buscando CEP e clima
- Tempo de cada operação

## 🔧 Configuração

### Variáveis de Ambiente

**Serviço A:**

- `SERVICE_B_URL`: URL do Serviço B (padrão: http://service-b:8081)
- `ZIPKIN_URL`: URL do Zipkin (padrão: http://zipkin:9411/api/v2/spans)

**Serviço B:**

- `WEATHER_API_KEY`: Chave da WeatherAPI (padrão: fake-key para testes)
- `ZIPKIN_URL`: URL do Zipkin

### Para usar API real da WeatherAPI:

1. Cadastre-se em: https://www.weatherapi.com/
2. Pegue sua API key
3. Edite o docker-compose.yml:

```yaml
environment:
  - WEATHER_API_KEY=sua-api-key-aqui
```

## 📁 Estrutura do Projeto

```
sistema-temperatura/
├── cmd/                    # Aplicações principais
│   ├── service-a/main.go
│   └── service-b/main.go
├── internal/               # Código interno
│   ├── service-a/
│   │   ├── handlers/       # HTTP handlers
│   │   └── models/         # Estruturas de dados
│   └── service-b/
│       ├── handlers/       # HTTP handlers
│       ├── models/         # Estruturas de dados
│       ├── services/       # Lógica de negócio
│       └── clients/        # Clientes para APIs
├── docker-compose.yml      # Orquestração
├── Dockerfile.service-a    # Imagem do Serviço A
├── Dockerfile.service-b    # Imagem do Serviço B
└── go.mod                  # Dependências
```

## 🐛 Troubleshooting

### Erro de conexão entre serviços

- Verifique se todos os containers estão na mesma rede
- Use `docker-compose logs service-a` para ver logs

### Zipkin não mostra traces

- Aguarde alguns segundos após fazer requests
- Verifique se Zipkin está acessível em http://localhost:9411

### APIs externas falham

- ViaCEP às vezes fica lenta, é normal
- WeatherAPI com key real é necessário

## 📚 Conceitos Aprendidos

- **Microserviços** em Go
- **OpenTelemetry** para observabilidade
- **Context propagation** entre serviços
- **Docker** multi-stage builds
- **Graceful shutdown**
- **Error handling** consistente
- **Dependency injection** manual
