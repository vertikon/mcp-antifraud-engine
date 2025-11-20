# gRPC Interceptors - Guia de Uso

## Visão Geral

Os interceptors gRPC fornecem funcionalidades cross-cutting para todas as requisições gRPC, incluindo autenticação, métricas, logging e rate limiting.

## Interceptors Disponíveis

### 1. AuthInterceptor

Fornece autenticação baseada em tokens para requisições gRPC.

**Características:**
- Valida tokens via header `authorization`
- Suporta formato `Bearer <token>` ou apenas `<token>`
- Permite bypass para endpoints de health check
- Pode ser habilitado/desabilitado via configuração

**Uso:**
```go
authInterceptor := interceptors.NewAuthInterceptor(
    true, // enabled
    []string{"token1", "token2"}, // allowed tokens
)

opts := []grpc.ServerOption{
    grpc.UnaryInterceptor(authInterceptor.Unary()),
    grpc.StreamInterceptor(authInterceptor.Stream()),
}
```

**Exemplo de Cliente:**
```go
md := metadata.New(map[string]string{
    "authorization": "Bearer my-token",
})
ctx := metadata.NewOutgoingContext(context.Background(), md)

resp, err := client.CreateMCP(ctx, req)
```

### 2. MetricsInterceptor

Coleta métricas Prometheus para todas as requisições gRPC.

**Métricas Coletadas:**
- `grpc_requests_total` - Total de requisições (por método e código)
- `grpc_request_duration_seconds` - Latência das requisições (histograma)
- `grpc_requests_in_flight` - Requisições em andamento (gauge)

**Uso:**
```go
metricsInterceptor := interceptors.NewMetricsInterceptor()

opts := []grpc.ServerOption{
    grpc.UnaryInterceptor(metricsInterceptor.Unary()),
    grpc.StreamInterceptor(metricsInterceptor.Stream()),
}
```

**Métricas Disponíveis:**
```prometheus
# Total de requisições por método e código
grpc_requests_total{method="/mcp.v1.MCPService/CreateMCP",code="OK"} 100

# Latência das requisições
grpc_request_duration_seconds_bucket{method="/mcp.v1.MCPService/CreateMCP",le="0.1"} 95

# Requisições em andamento
grpc_requests_in_flight{method="/mcp.v1.MCPService/CreateMCP"} 2
```

### 3. LoggingInterceptor

Fornece logging estruturado para todas as requisições gRPC.

**Informações Logadas:**
- Método chamado
- Endereço do cliente
- Duração da requisição
- Código de status
- Erros (se houver)

**Uso:**
```go
loggingInterceptor := interceptors.NewLoggingInterceptor()

opts := []grpc.ServerOption{
    grpc.UnaryInterceptor(loggingInterceptor.Unary()),
    grpc.StreamInterceptor(loggingInterceptor.Stream()),
}
```

**Exemplo de Log:**
```json
{
  "level": "info",
  "msg": "gRPC request completed",
  "method": "/mcp.v1.MCPService/CreateMCP",
  "client": "127.0.0.1:52341",
  "duration": "45.2ms",
  "code": "OK"
}
```

## Ordem dos Interceptors

A ordem dos interceptors é importante. A ordem recomendada é:

1. **Logging** (mais externo) - Loga entrada/saída
2. **Metrics** - Coleta métricas
3. **Auth** (mais interno) - Valida autenticação antes do handler

```go
opts := []grpc.ServerOption{
    // 1. Logging (mais externo)
    grpc.UnaryInterceptor(loggingInterceptor.Unary()),
    
    // 2. Metrics
    grpc.UnaryInterceptor(metricsInterceptor.Unary()),
    
    // 3. Auth (mais interno)
    grpc.UnaryInterceptor(authInterceptor.Unary()),
}
```

## Configuração no Server

O servidor gRPC já está configurado para usar os interceptors:

```go
config := grpc.DefaultServerConfig()
config.EnableAuth = true
config.EnableLogging = true

server := grpc.NewServer(config)
// Interceptors são adicionados automaticamente
```

## Endpoints que Ignoram Auth

Por padrão, os seguintes endpoints não requerem autenticação:
- `GetHealth` - Health checks
- `GetStatus` - Status do sistema

Isso permite que sistemas de monitoramento verifiquem a saúde do serviço sem autenticação.

## Configuração de Tokens

Para produção, configure tokens via variáveis de ambiente:

```bash
export GRPC_AUTH_TOKENS="token1,token2,token3"
```

No código:
```go
tokens := strings.Split(os.Getenv("GRPC_AUTH_TOKENS"), ",")
authInterceptor := interceptors.NewAuthInterceptor(true, tokens)
```

## Testes

Todos os interceptors têm testes unitários:

```bash
go test ./internal/interfaces/grpc/interceptors/... -v
```

## Troubleshooting

### Erro: "authentication required"

- Verifique se o token está sendo enviado no header `authorization`
- Verifique se o token está na lista de tokens permitidos
- Verifique se `EnableAuth` está configurado corretamente

### Métricas não aparecem

- Verifique se o MetricsInterceptor está registrado
- Verifique se o endpoint `/metrics` está acessível
- Verifique se o Prometheus está configurado corretamente

### Logs muito verbosos

- Desabilite o LoggingInterceptor: `config.EnableLogging = false`
- Ou ajuste o nível de log para `warn` ou `error`

