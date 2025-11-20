# Lista de Dependências do MCP-HULK

Análise completa das dependências do projeto MCP-HULK, organizada por categoria e tipo.

---

## 📋 Resumo

- **Linguagem**: Go 1.24.0
- **Total de Dependências Diretas**: 27
- **Total de Dependências Indiretas**: 80
- **Última Atualização**: 2025-11-20

---

## 🎯 Dependências Diretas

### 1. Web Framework & HTTP

| Pacote | Versão | Descrição | Uso no Projeto |
|--------|--------|-----------|----------------|
| `github.com/labstack/echo/v4` | v4.11.4 | Framework web HTTP/REST de alta performance | API REST, roteamento, middleware |

### 2. Banco de Dados & Armazenamento

| Pacote | Versão | Descrição | Uso no Projeto |
|--------|--------|-----------|----------------|
| `github.com/dgraph-io/badger/v4` | v4.2.0 | Banco de dados key-value embarcado de alta performance | Armazenamento local, cache, state management |

### 3. Mensageria & Event Streaming

| Pacote | Versão | Descrição | Uso no Projeto |
|--------|--------|-----------|----------------|
| `github.com/nats-io/nats.go` | v1.31.0 | Cliente NATS para messaging distribuído | Event sourcing, pub/sub, comunicação assíncrona |

### 4. Observabilidade & Monitoramento

| Pacote | Versão | Descrição | Uso no Projeto |
|--------|--------|-----------|----------------|
| `github.com/prometheus/client_golang` | v1.17.0 | Cliente Prometheus para métricas | Coleta e exposição de métricas de performance |
| `go.opentelemetry.io/otel` | v1.21.0 | OpenTelemetry SDK principal | Observabilidade, tracing, métricas |
| `go.opentelemetry.io/otel/exporters/jaeger` | v1.17.0 | Exportador Jaeger para OpenTelemetry | Distributed tracing |
| `go.opentelemetry.io/otel/sdk` | v1.17.0 | OpenTelemetry SDK | Implementação de tracing e métricas |
| `go.opentelemetry.io/otel/trace` | v1.21.0 | API de tracing do OpenTelemetry | Tracing distribuído |
| `go.uber.org/zap` | v1.27.0 | Logger estruturado de alta performance | Logging estruturado e rápido |

### 5. Segurança & Autenticação

| Pacote | Versão | Descrição | Uso no Projeto |
|--------|--------|-----------|----------------|
| `github.com/golang-jwt/jwt/v5` | v5.3.0 | Implementação JWT (JSON Web Tokens) | Autenticação e autorização |
| `golang.org/x/crypto` | v0.36.0 | Pacotes criptográficos suplementares | Criptografia, hashing, segurança |
| `golang.org/x/oauth2` | v0.12.0 | Cliente OAuth 2.0 | Autenticação OAuth, SSO |

### 6. Infraestrutura & Kubernetes

| Pacote | Versão | Descrição | Uso no Projeto |
|--------|--------|-----------|----------------|
| `k8s.io/api` | v0.29.0 | API types do Kubernetes | Integração com Kubernetes |
| `k8s.io/apimachinery` | v0.29.0 | Bibliotecas fundamentais do Kubernetes | Serialização, schemas, runtime |
| `k8s.io/client-go` | v0.29.0 | Cliente Go para Kubernetes | Interação com clusters Kubernetes |

### 7. Comunicação gRPC

| Pacote | Versão | Descrição | Uso no Projeto |
|--------|--------|-----------|----------------|
| `google.golang.org/grpc` | v1.58.2 | Framework gRPC | Comunicação RPC de alta performance |

### 8. Configuração

| Pacote | Versão | Descrição | Uso no Projeto |
|--------|--------|-----------|----------------|
| `github.com/spf13/cobra` | v1.8.0 | Framework CLI moderno | Interface de linha de comando |
| `github.com/spf13/viper` | v1.17.0 | Gerenciamento de configuração | Leitura de configs (YAML, ENV, etc) |
| `gopkg.in/yaml.v3` | v3.0.1 | Parser YAML v3 | Parsing de arquivos de configuração |

### 9. Testes

| Pacote | Versão | Descrição | Uso no Projeto |
|--------|--------|-----------|----------------|
| `github.com/stretchr/testify` | v1.10.0 | Toolkit de testes com assertions e mocks | Testes unitários e de integração |

### 10. Utilitários

| Pacote | Versão | Descrição | Uso no Projeto |
|--------|--------|-----------|----------------|
| `github.com/google/uuid` | v1.6.0 | Geração de UUIDs | Identificadores únicos |

---

## 🔧 Dependências Indiretas (Transitivas)

### Performance & Otimização

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `github.com/cespare/xxhash/v2` | v2.2.0 | Algoritmo de hash xxHash de alta performance |
| `github.com/klauspost/compress` | v1.17.2 | Bibliotecas de compressão otimizadas |
| `github.com/golang/snappy` | v0.0.3 | Compressão Snappy |
| `github.com/golang/groupcache` | v0.0.0-20210331224755-41bb18bfe9da | Cache distribuído |

### BadgerDB Internals

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `github.com/dgraph-io/ristretto` | v0.1.1 | Cache de alta performance (usado pelo BadgerDB) |
| `github.com/dustin/go-humanize` | v1.0.0 | Formatação de valores legíveis |
| `github.com/google/flatbuffers` | v1.12.1 | Serialização de dados |

### Prometheus Internals

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `github.com/beorn7/perks` | v1.0.1 | Estruturas de dados para métricas |
| `github.com/prometheus/client_model` | v0.4.1 | Modelo de dados Prometheus |
| `github.com/prometheus/common` | v0.44.0 | Código comum do Prometheus |
| `github.com/prometheus/procfs` | v0.11.1 | Interface procfs para métricas |
| `github.com/matttproud/golang_protobuf_extensions` | v1.0.4 | Extensões protobuf |

### NATS Internals

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `github.com/nats-io/nkeys` | v0.4.6 | Criptografia para NATS |
| `github.com/nats-io/nuid` | v1.0.1 | Gerador de IDs únicos NATS |

### Viper/Cobra Internals

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `github.com/spf13/afero` | v1.10.0 | Abstração de filesystem |
| `github.com/spf13/cast` | v1.5.1 | Conversão segura de tipos |
| `github.com/spf13/pflag` | v1.0.6 | Drop-in para flags POSIX |
| `github.com/fsnotify/fsnotify` | v1.6.0 | File system notifications |
| `github.com/hashicorp/hcl` | v1.0.0 | Parser HCL |
| `github.com/magiconair/properties` | v1.8.7 | Parser de arquivos properties |
| `github.com/pelletier/go-toml/v2` | v2.1.0 | Parser TOML |
| `github.com/subosito/gotenv` | v1.6.0 | Parser .env |
| `github.com/mitchellh/mapstructure` | v1.5.0 | Decodificação de maps para structs |
| `github.com/sagikazarmark/locafero` | v0.3.0 | Ferramentas de localização |
| `github.com/sagikazarmark/slog-shim` | v0.1.0 | Shim para slog |
| `github.com/inconshreveable/mousetrap` | v1.1.0 | Detecção Windows |

### Kubernetes Internals

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `k8s.io/klog/v2` | v2.110.1 | Logger do Kubernetes |
| `k8s.io/kube-openapi` | v0.0.0-20231010175941-2dd684a91f00 | Suporte OpenAPI |
| `k8s.io/utils` | v0.0.0-20230726121419-3b25d923346b | Utilitários Kubernetes |
| `github.com/google/gnostic-models` | v0.6.8 | Modelos OpenAPI |
| `github.com/emicklei/go-restful/v3` | v3.11.0 | Framework REST usado pelo K8s |
| `github.com/go-openapi/jsonpointer` | v0.19.6 | JSON Pointer RFC 6901 |
| `github.com/go-openapi/jsonreference` | v0.20.2 | JSON Reference |
| `github.com/go-openapi/swag` | v0.22.3 | Utilitários Swagger |
| `github.com/imdario/mergo` | v0.3.6 | Merge de structs e maps |
| `sigs.k8s.io/json` | v0.0.0-20221116044647-bc3834ca7abd | JSON utilities |
| `sigs.k8s.io/structured-merge-diff/v4` | v4.4.1 | Merge estruturado |
| `sigs.k8s.io/yaml` | v1.3.0 | YAML utilities |

### Echo Framework Internals

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `github.com/labstack/gommon` | v0.4.2 | Utilitários comuns do Echo |
| `github.com/valyala/bytebufferpool` | v1.0.0 | Pool de buffers |
| `github.com/valyala/fasttemplate` | v1.2.2 | Template engine rápido |
| `github.com/mattn/go-colorable` | v0.1.13 | Output colorido no terminal |
| `github.com/mattn/go-isatty` | v0.0.20 | Detecção de TTY |
| `github.com/golang-jwt/jwt` | v3.2.2+incompatible | JWT (versão antiga) |

### OpenTelemetry Internals

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `go.opentelemetry.io/otel/metric` | v1.21.0 | API de métricas |
| `go.opencensus.io` | v0.24.0 | OpenCensus (predecessor do OTel) |
| `github.com/go-logr/logr` | v1.4.2 | Interface de logging |
| `github.com/go-logr/stdr` | v1.2.2 | Implementação stderr de logr |

### Testify Internals

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `github.com/davecgh/go-spew` | v1.1.2 | Pretty-printer para Go |
| `github.com/pmezard/go-difflib` | v1.0.1 | Biblioteca de diff |
| `github.com/stretchr/objx` | v0.5.2 | Utilitários para objetos |

### Protobuf & gRPC Internals

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `google.golang.org/protobuf` | v1.36.5 | Protocol Buffers |
| `github.com/golang/protobuf` | v1.5.3 | Protobuf (versão antiga) |
| `github.com/gogo/protobuf` | v1.3.2 | Fork otimizado de protobuf |
| `google.golang.org/genproto/googleapis/rpc` | v0.0.0-20230920204549-e6e6cdab5c13 | Definições RPC do Google |

### OAuth2 Internals

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `google.golang.org/appengine` | v1.6.7 | Suporte Google App Engine |

### JSON Parsing

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `github.com/json-iterator/go` | v1.1.12 | Parser JSON de alta performance |
| `github.com/mailru/easyjson` | v0.7.7 | Gerador de codecs JSON rápidos |
| `github.com/josharian/intern` | v1.0.0 | String interning |
| `github.com/modern-go/concurrent` | v0.0.0-20180306012644-bacd9c7ef1dd | Utilitários de concorrência |
| `github.com/modern-go/reflect2` | v1.0.2 | Reflexão otimizada |

### YAML Parsing

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `gopkg.in/yaml.v2` | v2.4.0 | YAML v2 |
| `gopkg.in/ini.v1` | v1.67.0 | Parser INI |

### Concorrência & Utilitários

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `go.uber.org/multierr` | v1.10.0 | Tratamento de múltiplos erros |
| `github.com/sourcegraph/conc` | v0.3.0 | Primitivas de concorrência |
| `github.com/pkg/errors` | v0.9.1 | Tratamento de erros |

### Bibliotecas Standard Extended

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `golang.org/x/exp` | v0.0.0-20230905200255-921286631fa9 | Pacotes experimentais |
| `golang.org/x/net` | v0.38.0 | Networking suplementar |
| `golang.org/x/sys` | v0.31.0 | Chamadas de sistema |
| `golang.org/x/term` | v0.30.0 | Suporte a terminal |
| `golang.org/x/text` | v0.23.0 | Processamento de texto |
| `golang.org/x/time` | v0.9.0 | Utilitários de tempo |

### Outras Dependências

| Pacote | Versão | Descrição |
|--------|--------|-----------|
| `github.com/google/go-cmp` | v0.7.0 | Comparação de valores Go |
| `github.com/google/gofuzz` | v1.2.0 | Fuzz testing |
| `github.com/golang/glog` | v1.1.0 | Logger do Google |
| `github.com/munnerz/goautoneg` | v0.0.0-20191010083416-a7dc8b61c822 | Content negotiation |
| `gopkg.in/inf.v0` | v0.9.1 | Aritmética de precisão arbitrária |

---

## 📊 Análise por Categoria

### Distribuição de Dependências Diretas

```
Observabilidade & Monitoramento: 6 (22.2%)
Infraestrutura & K8s:            3 (11.1%)
Configuração:                    3 (11.1%)
Segurança & Auth:                3 (11.1%)
Web & HTTP:                      1 (3.7%)
Banco de Dados:                  1 (3.7%)
Mensageria:                      1 (3.7%)
gRPC:                            1 (3.7%)
Testes:                          1 (3.7%)
Utilitários:                     1 (3.7%)
```

### Áreas de Foco do Projeto

1. **Observabilidade** - Forte investimento em monitoramento, tracing e métricas
2. **Cloud Native** - Integração profunda com Kubernetes
3. **Segurança** - Múltiplas camadas de autenticação e criptografia
4. **Performance** - Uso de tecnologias de alta performance (BadgerDB, Echo, NATS)
5. **Flexibilidade** - Suporte a múltiplos formatos de configuração

---

## 🔍 Dependências Críticas

### Alta Prioridade (Core)

1. **Echo Framework** - Base da API REST
2. **BadgerDB** - Armazenamento de estado
3. **NATS** - Event sourcing e messaging
4. **Viper/Cobra** - Configuração e CLI

### Observabilidade

1. **Prometheus** - Métricas
2. **OpenTelemetry** - Tracing distribuído
3. **Zap** - Logging estruturado

### Infraestrutura

1. **Kubernetes Client** - Orquestração
2. **gRPC** - Comunicação entre serviços
3. **JWT/OAuth2** - Autenticação

---

## ⚠️ Considerações de Segurança

### CVEs e Atualizações Necessárias

Para verificar vulnerabilidades conhecidas, execute:

```bash
go list -json -m all | nancy sleuth
# ou
govulncheck ./...
```

### Dependências com Versões Antigas

Algumas dependências podem estar desatualizadas. Recomenda-se verificar:

```bash
go list -u -m all
```

---

## 🔄 Gerenciamento de Dependências

### Atualizar Dependências

```bash
# Atualizar todas as dependências
go get -u ./...

# Atualizar dependência específica
go get -u github.com/labstack/echo/v4@latest

# Limpar dependências não utilizadas
go mod tidy

# Verificar integridade
go mod verify
```

### Adicionar Nova Dependência

```bash
go get github.com/exemplo/pacote@v1.0.0
go mod tidy
```

---

## 📝 Notas Adicionais

### Compatibilidade

- **Go Version**: Requer Go 1.24.0 ou superior
- **Kubernetes**: Compatível com K8s v0.29.0
- **OpenTelemetry**: Versões misturadas (v1.17.0 e v1.21.0) - considerar padronizar

### Recomendações

1. **Padronizar versões do OpenTelemetry** - Atualmente há mistura entre v1.17.0 e v1.21.0
2. **Avaliar necessidade de dependências indiretas** - Algumas podem estar duplicadas
3. **Implementar Dependabot** - Para monitoramento automático de atualizações
4. **Configurar renovate.json** - Para automação de PRs de atualização
5. **Adicionar go.mod verification** - No pipeline CI/CD

---

## 🔗 Recursos Úteis

- [Go Modules Reference](https://go.dev/ref/mod)
- [Vulnerability Database](https://pkg.go.dev/vuln)
- [Go Package Discovery](https://pkg.go.dev)
- [Kubernetes Client Go](https://github.com/kubernetes/client-go)
- [Echo Framework Docs](https://echo.labstack.com)
- [BadgerDB Docs](https://dgraph.io/docs/badger)
- [NATS Docs](https://docs.nats.io)

---

**Documento gerado em**: 2025-11-20
**Versão do Go**: 1.24.0
**Total de Dependências**: 107 (27 diretas + 80 indiretas)
