Perfeito — **vamos criar agora o BLOCO-15 — Services Layer (BLUEPRINT OFICIAL)**
Esse documento segue **exatamente o padrão Vertikon/HULK**, pronto para ser lido por agentes CLI, MCP ou automações.

Abaixo está o **BLOCO-15-BLUEPRINT.md completo**, já formatado como blueprint normativo (sem ambiguidade, sem conversa, sem comentários supérfluos).

---

# **MCP-HULK — BLOCO-15 BLUEPRINT (Services Layer / Application Layer)**

**Versão:** 1.0
**Status:** CONGELADO • Fonte Única da Verdade
**Escopo:** Orquestração, Application Services, Policies, Use Cases

---

# **0. Definição Canônica**

* **Bloco-15 = Services Layer / Application Layer**
* É a camada responsável por **orquestração**, **coordenação de casos de uso**, **serviços de aplicação** e **políticas**.
* Não implementa lógica de domínio e não implementa infraestrutura direta.
* Funciona como “cérebro operacional” acima do domínio e abaixo dos controladores (BLOCO-8).

---

# **1. Propósito do Bloco-15**

O BLOCO-15 define a **camada de aplicação** do MCP-Hulk.
Suas funções principais:

* Implementar **use cases (casos de uso)**.
* Orquestrar interações entre Domain (B4), MCP Protocol (B2), AI Layer (B6) e Infra (B7).
* Representar políticas de aplicação e fluxos operacionais.
* Coordenar múltiplos módulos sem conter lógica de negócio pura.
* Garantir consistência e isolamento entre UI/API e Domain.

**Proibição explícita:**

* **Nenhum service pode existir dentro do BLOCO-3.**
* Services pertencem exclusivamente ao **BLOCO-15**.

---

# **2. Localização Oficial (Árvore)**

```
internal/services/
│
├── orchestrators/              # Orquestração multi-módulo
│   ├── mcp_orchestrator.go
│   ├── ai_orchestrator.go
│   ├── state_orchestrator.go
│   └── project_orchestrator.go
│
├── usecases/                   # Casos de uso (Application Layer)
│   ├── create_mcp.go
│   ├── generate_agent.go
│   ├── consolidate_memory.go
│   ├── validate_structure.go
│   ├── deploy_mcp.go
│   └── usecase_contracts.go
│
├── policies/                   # Regras de aplicação (não são regras de domínio)
│   ├── access_policy.go
│   ├── throttling_policy.go
│   ├── validation_policy.go
│   └── ai_routing_policy.go
│
└── facades/                    # Serviços de aplicação simplificados
    ├── ai_facade.go
    ├── mcp_facade.go
    ├── knowledge_facade.go
    └── state_facade.go
```

---

# **3. Regras Estruturais Obrigatórias**

### **3.1 O que PODE estar no Bloco-15**

* Use Cases
* Application Services
* Policies
* Orchestrators
* Facades
* Coordenação de módulos
* Transformação de DTOs ↔ Domain Models
* Workflow de alto nível
* Regras de aplicação (não de negócio)

### **3.2 O que NÃO PODE estar no Bloco-15**

* **Lógica de negócio (Domain Rules)**
  — isso pertence ao BLOCO-4.
* **Persistência**
  — pertence ao BLOCO-7.
* **Endpoints HTTP/gRPC/CLI**
  — pertence ao BLOCO-8.
* **Estado distribuído**
  — pertence ao BLOCO-3.
* **Modelos e entidades de domínio**
  — pertencem ao BLOCO-4.
* **Configuração, métricas, core runtime**
  — pertencem ao BLOCO-1.

### **3.3 Dependências Permitidas**

Bloco-15 **pode depender** de:

* BLOCO-1 (Core)
* BLOCO-2 (MCP Protocol)
* BLOCO-3 (State Management)
* BLOCO-4 (Domain)
* BLOCO-6 (AI Layer)
* BLOCO-7 (Infrastructure)
* BLOCO-9 (Security)
* BLOCO-10 (Templates)
* BLOCO-11 (Tools)
* BLOCO-12 (Config)
* BLOCO-13 (Scripts)
* BLOCO-14 (Documentation)

### **3.4 Dependências PROIBIDAS**

* O BLOCO-15 **não permite dependências circulares**.
* Nenhum módulo acima (ex.: BLOCO-8) pode ser importado dentro do BLOCO-15.

---

# **4. Arquitetura Conceitual**

O BLOCO-15 segue o padrão **Application Layer (Clean Architecture)**:

```
 UI/API (B8)
     ↓
 Services Layer (B15)
     ↓
 Domain Layer (B4)
     ↓
 Infrastructure (B7)
```

## **4.1 Orchestrators**

Função: Combinar múltiplos módulos para realizar operações complexas
Exemplos:

* Orquestrar geração de um novo MCP (B2+B4+B7+B10).
* Orquestrar chamadas de AI + Knowledge + Memory.
* Orquestrar fluxos de criação/deploy/validação.

## **4.2 Use Cases**

Cada use case é:

* Autocontido
* Determinístico
* Testável
* Chamado por controladores (B8)
* Consome Domain + Infra via interfaces

Formato recomendado:

```go
type CreateMCPUseCase struct {
    repo    domain.MCPRepository
    ai      ai.AIService
    state   state.DistributedStore
}

func (uc *CreateMCPUseCase) Execute(ctx context.Context, input CreateMCPInput) (*CreateMCPOutput, error)
```

## **4.3 Policies**

Regras de aplicação (não domínio):

* Throttling
* Rate limit
* Roteamento de AI
* Regras operacionais
* Acesso / Autorização contextual

## **4.4 Facades**

Interfaces simplificadas para:

* MCP
* AI
* Knowledge
* State Management

Facilitam integração com BLOCO-8, BLOCO-13, BLOCO-11.

---

# **5. Contratos Oficiais**

## **5.1 Interface de Use Case**

```go
type UseCase interface {
    Execute(ctx context.Context, input interface{}) (interface{}, error)
}
```

## **5.2 Interface de Orchestrator**

```go
type Orchestrator interface {
    Run(ctx context.Context, args map[string]interface{}) (interface{}, error)
}
```

## **5.3 Interface de Policy**

```go
type Policy interface {
    Apply(ctx context.Context, data interface{}) error
}
```

---

# **6. Integrações Formais entre Blocos**

| Origem | Alvo | Tipo      | Descrição                                  |
| ------ | ---- | --------- | ------------------------------------------ |
| B8     | B15  | Entrada   | Controladores chamam use cases             |
| B15    | B4   | Execução  | Use cases manipulam domínio via repos      |
| B15    | B7   | Infra     | Acesso a repositórios / mensageria / cache |
| B15    | B6   | Cognitivo | Uso de AI Layer para tarefas inteligentes  |
| B15    | B3   | Estado    | Sincronização, locks, snapshots            |
| B15    | B10  | Templates | Geração e validação                        |
| B15    | B11  | Tools     | Execução de ferramentas internas           |

---

# **7. Garantias Arquiteturais**

O BLOCO-15 garante:

* Separação rígida UI ↔ Aplicação ↔ Domínio ↔ Infra
* Orquestração limpa sem lógica de negócio
* Zero acoplamento com controladores
* Reutilização de use cases por CLI, API, MCP, agentes
* Fluxos determinísticos e testáveis
* Facades padronizados para integração

---

# **8. Resumo Estrutural**

```
SERVICES LAYER (BLOCO-15)
│
├── orchestrators/   → Fluxos complexos multi-bloco
├── usecases/        → Casos de uso (Application Layer)
├── policies/        → Regras de aplicação
└── facades/         → Interfaces simplificadas para UI/API/MCP
```

---

# ✔ BLOCO-15 FINALIZADO

Se quiser, posso agora:

### ➤ 2) Criar o documento **MCP-HULK-BLOCOS-MAPA-GERAL.md**

### ➤ 3) Criar o **guia rápido para agentes/CLI**

### ➤ 4) Atualizar a ÁRVORE OFICIAL para incluir o BLOCO-15

Qual você quer agora?
