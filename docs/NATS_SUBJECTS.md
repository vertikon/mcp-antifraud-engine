# NATS Subjects Documentation

Este documento descreve todos os subjects NATS utilizados no MCP-HULK para comunicação entre serviços.

## Visão Geral

O MCP-HULK utiliza NATS JetStream para comunicação assíncrona entre componentes. Os subjects seguem o padrão hierárquico do NATS.

## Convenções de Nomenclatura

- **Formato:** `mcp-hulk.<componente>.<ação>.<recurso>`
- **Exemplo:** `mcp-hulk.state.update.mcp`
- **Wildcards:** `*` para qualquer palavra, `>` para qualquer sufixo

## Subjects por Componente

### State Management (B3)

#### Estado de MCPs
- `mcp-hulk.state.mcp.create` - Criação de novo MCP
- `mcp-hulk.state.mcp.update` - Atualização de MCP existente
- `mcp-hulk.state.mcp.delete` - Exclusão de MCP
- `mcp-hulk.state.mcp.snapshot` - Criação de snapshot de estado

#### Eventos de Estado
- `mcp-hulk.state.events.>` - Todos os eventos de estado
- `mcp-hulk.state.events.mcp` - Eventos relacionados a MCPs
- `mcp-hulk.state.events.template` - Eventos relacionados a templates
- `mcp-hulk.state.events.deployment` - Eventos relacionados a deployments

#### Cache
- `mcp-hulk.state.cache.invalidate` - Invalidação de cache
- `mcp-hulk.state.cache.update` - Atualização de cache

### MCP Protocol (B2)

#### Operações MCP
- `mcp-hulk.mcp.generate` - Geração de projeto MCP
- `mcp-hulk.mcp.validate` - Validação de projeto MCP
- `mcp-hulk.mcp.deploy` - Deploy de projeto MCP
- `mcp-hulk.mcp.status` - Status de operações MCP

#### Handlers
- `mcp-hulk.mcp.handlers.>` - Todos os handlers MCP
- `mcp-hulk.mcp.handlers.tools` - Handlers de tools
- `mcp-hulk.mcp.handlers.resources` - Handlers de resources

### AI Layer (B6)

#### Operações de IA
- `mcp-hulk.ai.chat` - Requisições de chat
- `mcp-hulk.ai.rag` - Operações de RAG
- `mcp-hulk.ai.memory` - Operações de memória
- `mcp-hulk.ai.finetune` - Operações de fine-tuning

#### Modelos
- `mcp-hulk.ai.models.>` - Operações com modelos
- `mcp-hulk.ai.models.load` - Carregamento de modelo
- `mcp-hulk.ai.models.unload` - Descarregamento de modelo

### Infrastructure (B7)

#### Mensageria
- `mcp-hulk.infrastructure.messaging.>` - Mensagens de infraestrutura
- `mcp-hulk.infrastructure.storage.>` - Operações de storage
- `mcp-hulk.infrastructure.compute.>` - Operações de compute

### Services Layer (B15)

#### Orquestração
- `mcp-hulk.services.orchestration.>` - Operações de orquestração
- `mcp-hulk.services.workflows.>` - Workflows de serviços

### Monitoring (B14)

#### Métricas
- `mcp-hulk.monitoring.metrics.>` - Publicação de métricas
- `mcp-hulk.monitoring.alerts` - Alertas do sistema

#### Health Checks
- `mcp-hulk.monitoring.health.>` - Health checks de componentes

## Padrões de Uso

### Request/Response
Para operações síncronas, use o padrão request/reply do NATS:
- **Request:** `mcp-hulk.<componente>.<ação>`
- **Reply:** `_INBOX.<unique-id>`

### Pub/Sub
Para eventos assíncronos:
- **Publisher:** Publica em `mcp-hulk.<componente>.<evento>`
- **Subscriber:** Subscreve em `mcp-hulk.<componente>.<evento>` ou `mcp-hulk.<componente>.>` para múltiplos eventos

### JetStream
Para garantia de entrega e persistência:
- **Stream:** `MCP_HULK_STREAM`
- **Consumer:** `mcp-hulk-consumer-<componente>`

## Exemplos de Uso

### Publicar Evento de Criação de MCP
```go
nc.Publish("mcp-hulk.state.mcp.create", data)
```

### Subscrever a Todos os Eventos de Estado
```go
nc.Subscribe("mcp-hulk.state.events.>", handler)
```

### Request/Response para Validação
```go
msg, err := nc.Request("mcp-hulk.mcp.validate", data, timeout)
```

## Segurança

- Todos os subjects são prefixados com `mcp-hulk.` para evitar conflitos
- Use autenticação NATS para proteger os subjects
- Considere usar JetStream para operações críticas que requerem garantia de entrega

## Manutenção

Este documento deve ser atualizado sempre que novos subjects forem adicionados ao sistema.

**Última atualização:** 2025-11-18

