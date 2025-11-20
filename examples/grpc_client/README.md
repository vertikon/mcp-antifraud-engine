# Exemplo de Cliente gRPC para MCP-HULK

Este exemplo demonstra como usar os clientes gRPC gerados para interagir com os serviços do MCP-HULK.

## Pré-requisitos

- Go 1.21+
- Servidor gRPC do MCP-HULK rodando em `localhost:50051`

## Executar o Exemplo

```bash
# A partir do diretório raiz do projeto
go run examples/grpc_client/main.go
```

## Serviços Demonstrados

### 1. MCP Service
- `CreateMCP` - Criar um novo MCP
- `ListMCPs` - Listar MCPs com paginação
- `ValidateMCP` - Validar um MCP

### 2. AI Service
- `Chat` - Realizar chat completion
- `Generate` - Gerar texto
- `ListModels` - Listar modelos disponíveis

### 3. Template Service
- `CreateTemplate` - Criar um novo template
- `ListTemplates` - Listar templates

### 4. Monitoring Service
- `GetMetrics` - Obter métricas do sistema
- `GetHealth` - Verificar saúde do sistema
- `GetStatus` - Obter status do sistema

## Estrutura do Código

```go
// Criar conexão
conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))

// Criar cliente
client := mcpv1.NewMCPServiceClient(conn)

// Fazer chamada
resp, err := client.CreateMCP(ctx, &mcpv1.CreateMCPRequest{
    Name: "example",
    // ...
})
```

## Notas

- Para produção, use credenciais TLS ao invés de `insecure.NewCredentials()`
- Configure timeouts apropriados para cada chamada
- Implemente retry logic para operações críticas
- Use context com cancelamento para operações longas

