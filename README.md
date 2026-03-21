# CEP Weather OTEL

Sistema distribuído em Go que consulta o clima de uma cidade a partir de um CEP brasileiro, com rastreamento distribuído via OpenTelemetry e Zipkin.

## Pré-requisitos

- Docker e Docker Compose instalados
- Chave da [WeatherAPI](https://www.weatherapi.com/) (gratuita)

## Configuração

1. Copie o arquivo de exemplo de variáveis de ambiente:

   ```bash
   cp .env.example .env
   ```

2. Edite o `.env` e adicione sua chave da WeatherAPI:

   ```env
   WEATHER_API_KEY=sua_chave_aqui
   ```

## Execução

```bash
docker compose up --build
```

Aguarde todos os serviços iniciarem (aproximadamente 30 segundos).

## Como fazer uma requisição

Envie um POST para o Serviço A com o CEP desejado:

```bash
curl -X POST http://localhost:8080 \
  -H "Content-Type: application/json" \
  -d '{"cep": "01310100"}'
```

### Respostas esperadas

**Sucesso (200):**
```json
{
  "city": "São Paulo",
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.65
}
```

**CEP inválido (422):**
```
invalid zipcode
```

**CEP não encontrado (404):**
```
can not find zipcode
```

## Como visualizar os traces no Zipkin

1. Abra o navegador em: [http://localhost:9411](http://localhost:9411)
2. Clique em **"Run Query"** para listar os traces recentes
3. Clique em um trace para ver o fluxo completo:
   - `service-a: request` → `service-b: request` → `busca-cep` + `busca-temperatura`

## Arquitetura

```
Cliente → Service A (8080) → Service B (8081)
               ↓                   ↓
          OTEL Collector (4317) ←──┘
               ↓
          Zipkin (9411)
```
