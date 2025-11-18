Perfeito, vamos “limpar” o BLOCO-3 para um formato **100% normativo e amigável pro agente CLI**, sem conversa, sem perguntas, só regra dura.

Abaixo está a **versão revisada** do `BLOCO-3-BLUEPRINT.md` para você sobrescrever o arquivo.

---

````markdown
# MCP-HULK — BLOCO-3 BLUEPRINT (State Management)

**Versão:** 1.1  
**Status:** CONGELADO • Fonte Única da Verdade  
**Escopo:** Estado Distribuído · Event Sourcing · Cache Consistente

---

## 0. Definição Canônica

- **Bloco-3 = STATE MANAGEMENT.**
- O Bloco-3 é exclusivamente responsável por:
  - estado distribuído,
  - event sourcing,
  - cache de estado coerente.

Qualquer conceito de **“Services Layer” NÃO faz parte do Bloco-3** e deve ser tratado em outro bloco (ex.: BLOCO-15). :contentReference[oaicite:0]{index=0}

---

## 1. Propósito do Bloco-3

O **Bloco-3 (State Management)** é a **fundação de consistência** do MCP-Hulk.  
Ele garante que todos os módulos, serviços e agentes possuam: :contentReference[oaicite:1]{index=1}

- estado distribuído confiável  
- eventos imutáveis com replay determinístico  
- cache coerente e de alta performance  
- consistência entre múltiplos nós  
- linhas do tempo, snapshots e versionamento de estado  

**Este bloco não contém regra de negócio.**  
Ele fornece a **infraestrutura universal de estado** para todo o Hulk. :contentReference[oaicite:2]{index=2}

---

## 2. Localização Oficial (Árvore)

```text
internal/state/
│
├── store/
│   ├── distributed_store.go
│   ├── state_sync.go
│   ├── conflict_resolver.go
│   └── state_snapshot.go
│
├── events/
│   ├── event_store.go
│   ├── event_projection.go
│   ├── event_replay.go
│   └── event_versioning.go
│
└── cache/
    ├── state_cache.go
    ├── cache_coherency.go
    └── cache_distribution.go
````



**Regra obrigatória:**
Nenhum arquivo fora destes diretórios pertence ao Bloco-3. 

---

## 3. Arquitetura Conceitual

O Bloco-3 é dividido em **três motores principais**, cada um com responsabilidade única: 

### 3.1 Store — Estado Distribuído Vivo

**Objetivo:**
Gerenciar o **estado atual** com segurança, concorrência e resiliência. 

**Responsabilidades:** 

* Armazenamento distribuído versionado
* Compare-and-set (CAS)
* Locks distribuídos (mutex global)
* Sincronização entre múltiplos nós
* Snapshotting incremental e full
* Resolução de conflitos (CRDT-like / LWW / Vector Clock)

**Componentes:** 

| Arquivo                | Função                                          |
| ---------------------- | ----------------------------------------------- |
| `distributed_store.go` | Interface + implementação do estado distribuído |
| `state_sync.go`        | Sincronização via streaming/pub/sub             |
| `conflict_resolver.go` | Motor de resolução de conflitos                 |
| `state_snapshot.go`    | Snapshot → persistência → restauração           |

---

### 3.2 Events — Event Sourcing de Alta Fidelidade

**Objetivo:**
Manter uma **linha do tempo imutável** do sistema, permitindo: replay, rebuild de estados, auditoria e projeções secundárias. 

**Responsabilidades:** 

* Event store imutável (append-only)
* Versionamento de eventos e agregados
* Replay determinístico sempre reprodutível
* Projeções derivadas (state rebuild + materialized views)

**Componentes:** 

| Arquivo               | Função                              |
| --------------------- | ----------------------------------- |
| `event_store.go`      | Repositório de eventos por agregado |
| `event_projection.go` | Projeções síncronas e assíncronas   |
| `event_replay.go`     | Replay determinístico               |
| `event_versioning.go` | Versionamento de eventos            |

---

### 3.3 Cache — Aceleração com Coerência

**Objetivo:**
Fornecer camadas de **cache coerente e distribuído**, reduzindo latência de forma segura. 

**Responsabilidades:** 

* Cache L1, L2 e L3
* Distribuição via pub/sub
* Invalidadores automáticos
* Coerência entre cache ↔ store ↔ events

**Componentes:** 

| Arquivo                 | Função                           |
| ----------------------- | -------------------------------- |
| `state_cache.go`        | Cache de estados recentes        |
| `cache_coherency.go`    | Regras de coerência entre níveis |
| `cache_distribution.go` | Distribuição e invalidação       |

---

## 4. Contratos Oficiais do Bloco-3

### 4.1 Interface Canônica do Estado

```go
type VersionedState struct {
    Key     string
    Value   []byte
    Version uint64
}

type DistributedStore interface {
    Get(ctx context.Context, key string) (*VersionedState, error)
    Set(ctx context.Context, key string, value []byte) (*VersionedState, error)
    CompareAndSet(ctx context.Context, key string, expectedVersion uint64, value []byte) (*VersionedState, error)

    AcquireLock(ctx context.Context, lockKey string, ttlSeconds int) (bool, error)
    ReleaseLock(ctx context.Context, lockKey string) error

    Snapshot(ctx context.Context) error
}
```



---

## 5. Relação com Demais Blocos

* **Bloco-3 → Bloco-6 (AI / Memory / RAG)**

  * Provê working memory, episodic memory state e versioning. 

* **Bloco-3 → Bloco-4 (Monitoring)**

  * Projeções alimentam dashboards, métricas e analytics. 

* **Bloco-3 → Bloco-7 (Infra)**

  * Depende de Postgres/Redis/NATS para snapshots, eventos e cache distribuído. 

* **Bloco-3 → Bloco-1 (Core)**

  * Inicializado no boot; alimenta circuit breakers, worker pools e métricas. 

* **Bloco-3 → Futuro Bloco-15 (Services Layer)**

  * Todos os serviços consomem estado via store/eventos (sem residir no Bloco-3). 

---

## 6. Regras Estruturais Obrigatórias

Regras específicas do Bloco-3: 

1. **Sem serviços no Bloco-3**

   * Não pode existir nenhum “service” aqui (application services, domain services, etc.).
2. **Somente estado e eventos**

   * Store, Events, Cache. Nada de regra de negócio.
3. **Sem acesso direto a Domain/Application/Services**

   * Bloco-3 é infraestrutura de estado e não pode importar Domain, Application ou Services.
4. **Replay determinístico**

   * Versões e replay de eventos devem ser sempre determinísticos.
5. **Coerência entre cache e store/eventos**

   * Cache deve respeitar estritamente a fonte de verdade (eventos + estado).
6. **Todo estado mutável passa pelo Bloco-3**

   * Nenhum módulo pode manter “estado paralelo” por fora do State Management. 

---

## 7. Garantias Arquiteturais

O BLOCO-3 garante ao Hulk: 

* Replay 100% determinístico
* Linearidade lógica de estado
* Resiliência multi-nó
* Auditabilidade completa
* Baixa latência com coerência forte
* Compatibilidade total com arquitetura orientada a eventos

---

## 8. Resumo Estrutural

```text
STATE MANAGEMENT (Bloco-3)
│
├── Store   → Estado vivo e distribuído
├── Events  → Linha do tempo imutável
└── Cache   → Estado acelerado, coerente
```



O Bloco-3 é totalmente agnóstico à lógica de negócio e serve como **camada de fundação de consistência** para o MCP-Hulk. 

```

---

### Como usar com o agente CLI

- Salva esse conteúdo sobrescrevendo `BLOCO-3-BLUEPRINT.md` no repositório.
- Quando o agente CLI ler “BLOCO-3 BLUEPRINT”, ele:
  - Nunca vai tentar criar “services” dentro de `internal/state/`.
  - Vai tratar **somente** `store/`, `events/` e `cache/` como parte do bloco.
  - Vai saber que qualquer “Services Layer” pertence a outro bloco (ex.: BLOCO-15).

Se quiser, no próximo passo eu posso te entregar o **BLOCO-15 — Services Layer (BLUEPRINT OFICIAL)** já no mesmo padrão, pra você registrar de vez no ecossistema.
```
