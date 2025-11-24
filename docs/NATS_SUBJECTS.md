# NATS Subjects Documentation

Este documento descreve todos os subjects NATS utilizados no MCP-HULK para comunicação entre serviços.

## Visão Geral

O MCP-HULK utiliza NATS JetStream para comunicação assíncrona entre componentes. Os subjects seguem o padrão hierárquico do NATS.

## Convenções de Nomenclatura

- **Formato:** `mcp-antifraud-engine.<componente>.<ação>.<recurso>`
- **Exemplo:** `mcp-antifraud-engine.state.update.mcp`
- **Wildcards:** `*` para qualquer palavra, `>` para qualquer sufixo

## Subjects por Componente

### State Management (B3)

#### Estado de MCPs
- `mcp-antifraud-engine.state.mcp.create` - Criação de novo MCP
- `mcp-antifraud-engine.state.mcp.update` - Atualização de MCP existente
- `mcp-antifraud-engine.state.mcp.delete` - Exclusão de MCP
- `mcp-antifraud-engine.state.mcp.snapshot` - Criação de snapshot de estado

#### Eventos de Estado
- `mcp-antifraud-engine.state.events.>` - Todos os eventos de estado
- `mcp-antifraud-engine.state.events.mcp` - Eventos relacionados a MCPs
- `mcp-antifraud-engine.state.events.template` - Eventos relacionados a templates
- `mcp-antifraud-engine.state.events.deployment` - Eventos relacionados a deployments

#### Cache
- `mcp-antifraud-engine.state.cache.invalidate` - Invalidação de cache
- `mcp-antifraud-engine.state.cache.update` - Atualização de cache

### MCP Protocol (B2)

#### Operações MCP
- `mcp-antifraud-engine.mcp.generate` - Geração de projeto MCP
- `mcp-antifraud-engine.mcp.validate` - Validação de projeto MCP
- `mcp-antifraud-engine.mcp.deploy` - Deploy de projeto MCP
- `mcp-antifraud-engine.mcp.status` - Status de operações MCP

#### Handlers
- `mcp-antifraud-engine.mcp.handlers.>` - Todos os handlers MCP
- `mcp-antifraud-engine.mcp.handlers.tools` - Handlers de tools
- `mcp-antifraud-engine.mcp.handlers.resources` - Handlers de resources

### AI Layer (B6)

#### Operações de IA
- `mcp-antifraud-engine.ai.chat` - Requisições de chat
- `mcp-antifraud-engine.ai.rag` - Operações de RAG
- `mcp-antifraud-engine.ai.memory` - Operações de memória
- `mcp-antifraud-engine.ai.finetune` - Operações de fine-tuning

#### Modelos
- `mcp-antifraud-engine.ai.models.>` - Operações com modelos
- `mcp-antifraud-engine.ai.models.load` - Carregamento de modelo
- `mcp-antifraud-engine.ai.models.unload` - Descarregamento de modelo

### Infrastructure (B7)

#### Mensageria
- `mcp-antifraud-engine.infrastructure.messaging.>` - Mensagens de infraestrutura
- `mcp-antifraud-engine.infrastructure.storage.>` - Operações de storage
- `mcp-antifraud-engine.infrastructure.compute.>` - Operações de compute

### Services Layer (B15)

#### Orquestração
- `mcp-antifraud-engine.services.orchestration.>` - Operações de orquestração
- `mcp-antifraud-engine.services.workflows.>` - Workflows de serviços

### Monitoring (B14)

#### Métricas
- `mcp-antifraud-engine.monitoring.metrics.>` - Publicação de métricas
- `mcp-antifraud-engine.monitoring.alerts` - Alertas do sistema

#### Health Checks
- `mcp-antifraud-engine.monitoring.health.>` - Health checks de componentes

## Padrões de Uso

### Request/Response
Para operações síncronas, use o padrão request/reply do NATS:
- **Request:** `mcp-antifraud-engine.<componente>.<ação>`
- **Reply:** `_INBOX.<unique-id>`

### Pub/Sub
Para eventos assíncronos:
- **Publisher:** Publica em `mcp-antifraud-engine.<componente>.<evento>`
- **Subscriber:** Subscreve em `mcp-antifraud-engine.<componente>.<evento>` ou `mcp-antifraud-engine.<componente>.>` para múltiplos eventos

### JetStream
Para garantia de entrega e persistência:
- **Stream:** `MCP_HULK_STREAM`
- **Consumer:** `mcp-antifraud-engine-consumer-<componente>`

## Exemplos de Uso

### Publicar Evento de Criação de MCP
```go
nc.Publish("mcp-antifraud-engine.state.mcp.create", data)
```

### Subscrever a Todos os Eventos de Estado
```go
nc.Subscribe("mcp-antifraud-engine.state.events.>", handler)
```

### Request/Response para Validação
```go
msg, err := nc.Request("mcp-antifraud-engine.mcp.validate", data, timeout)
```

## Segurança

- Todos os subjects são prefixados com `mcp-antifraud-engine.` para evitar conflitos
- Use autenticação NATS para proteger os subjects
- Considere usar JetStream para operações críticas que requerem garantia de entrega

## Manutenção

Este documento deve ser atualizado sempre que novos subjects forem adicionados ao sistema.

**Última atualização:** 2025-11-18

