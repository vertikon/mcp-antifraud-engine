
# 📘 MCP-HULK — PLANO GERAL v1

**Status:** OFICIAL  
**Data:** 27/01/2025  
**Versão:** 1.0

Documento unificado contendo:
- Blueprints dos BLOCOs 1–15
- Integrações oficiais
- Política de Estrutura & Nomenclatura
- Árvore Física Oficial
- Auditorias de Conformidade
- Princípios Arquiteturais
- Mapa Geral dos Blocos
- **Guia de Decisão para Agentes**

---

## 1. Visão Geral do MCP-HULK
O MCP-HULK é o ecossistema oficial de geração, validação, operação e orquestração de projetos MCP (Model Context Protocol). Ele organiza toda a arquitetura em **15 blocos funcionais**, cada um responsável por uma função específica, garantindo consistência, escalabilidade e governança. Este plano reúne tudo em um manual único para uso de desenvolvimento, operação e agentes.

---

## 2. Estrutura Geral (Blocos 1–15)
Cada bloco representa uma função operacional clara dentro da arquitetura.

- **B1 — Core Platform:** runtime, engine, scheduler, cache, métricas.
- **B2 — MCP Protocol:** comunicação, tools, handlers, generators/validators.
- **B3 — State Management:** estado distribuído, snapshots, event sourcing.
- **B4 — Domain Layer:** entidades, regras e invariantes.
- **B5 — Versioning & Migration:** versionamento de knowledge, dados, modelos.
- **B6 — AI Layer:** LLM, RAG, memória, fine-tuning.
- **B7 — Infrastructure:** storage, bancos, mensageria, cloud.
- **B8 — Interface Layer:** CLI/API/HTTP/gRPC.
- **B9 — Security Layer:** auth, OAuth, token, RBAC, encryption.
- **B10 — Templates:** templates de geração.
- **B11 — Tools:** ferramentas utilitárias CLI.
- **B12 — Configuration:** sistema central de configuração.
- **B13 — Scripts:** automações operacionais.
- **B14 — Documentation:** fonte de verdade conceitual.
- **B15 — Services Layer:** orquestração e use cases.

---

## 3. Blueprints Consolidados
Cada bloco possui um **blueprint oficial**, contendo definição canônica, responsabilidades, regras, limites de escopo, dependências e arquitetura interna. Este plano consolida os pontos essenciais, servindo de manual funcional para agentes e desenvolvedores.

---

## 4. Auditorias de Conformidade
Todos os blocos passaram por auditorias técnicas completas. Cada auditoria compara a implementação real com o blueprint e valida conformidade estrutural, ausência de placeholders, implementação obrigatória e respeito às regras de arquitetura.

**Status geral:** 100% conforme para B1–B15.

---

## 5. Integrações Oficiais (MCP-HULK-INTEGRACOES)
O documento de integrações define como cada bloco conversa com os demais, quais eventos circulam no sistema, como Services (B15) conversa com Domain (B4), como AI (B6) se integra com State (B3), e como Templates (B10) interagem com Generators (B2/B11).

As integrações são **ponto crítico do ecossistema**, pois garantem previsibilidade e comportamento determinístico.

---

## 6. Política Estrutural (MCP-HULK — POLÍTICA DE ESTRUTURA & NOMENCLATURA)
A política define:
- Regras de diretórios
- Convenções de nomenclatura
- Separação rígida entre blocos
- Responsabilidades de cada camada
- Padrões que o agente CLI deve seguir
- Proibições (ex.: services nunca podem estar no B3)

Esta política é a base do comportamento do sistema.

---

## 7. Árvore Física Oficial
A árvore do MCP-HULK define a estrutura completa do repositório: `cmd/`, `internal/`, `configs/`, `scripts/`, `docs/`, `templates/`, etc. Ela representa a materialização dos blueprints.

Referência completa: `ARVORE-ARQUIVOS-DIRETORIOS-COMENTADA.md`

---

## 8. Tabela Oficial de Blocos (MAPA-GERAL)
| Bloco | Nome | Função Principal |
|-------|-------|------------------|
| B1 | Core Platform | Execução, performance, scheduler |
| B2 | MCP Protocol | Tools, comunicação, geração |
| B3 | State Management | Estado distribuído, eventos |
| B4 | Domain | Regras de negócio e entidades |
| B5 | Versioning | Versionamento e migrações |
| B6 | AI Layer | LLM/RAG/memória/fine-tuning |
| B7 | Infrastructure | Persistência, cloud, bancos |
| B8 | Interface Layer | CLI/API/HTTP |
| B9 | Security | Auth, OAuth, RBAC |
| B10 | Templates | Templates oficiais |
| B11 | Tools | Ferramentas internas |
| B12 | Configuration | Sistema de configuração |
| B13 | Scripts | Automação operacional |
| B14 | Documentation | Fonte de verdade conceitual |
| B15 | Services Layer | Application/use cases |

---

## 9. Regras Globais de Dependência
- Cada bloco depende somente do que está abaixo dele.
- Nunca há dependências cíclicas.
- BLOCO-3 nunca pode conter services.
- BLOCO-4 nunca importa BLOCO-7.
- BLOCO-15 é o ponto de orquestração central.
- Cada blueprint define garantias arquiteturais obrigatórias.

---

## 10. Responsabilidades e Limites por Bloco

### B1 — Core Platform
* **Responsabilidades:** Motor de execução, cache multi-nível, métricas, alertas, scheduler.
* **Limites:** Não implementa regra de negócio. Não acessa bancos diretamente sem contratos.

### B2 — MCP Protocol
* **Responsabilidades:** Porta MCP, server JSON-RPC, handlers de tools, exposição de capabilities.
* **Limites:** Não persiste dados. Não contém lógica de domínio.

### B3 — State Management
* **Responsabilidades:** Estado distribuído, event sourcing, snapshots, coerência de cache.
* **Limites:** Proibido conter services de aplicação. Não expõe API externa.

### B4 — Domain Layer
* **Responsabilidades:** Entidades, invariantes, value objects, regras de negócio puras.
* **Limites:** Isolamento total de infra e UI.

### B5 — Versioning & Migration
* **Responsabilidades:** Versionamento de knowledge, dados, modelos e schemas. Rollback e migração.
* **Limites:** Não define regras de negócio.

### B6 — AI Layer
* **Responsabilidades:** Abstração de LLM, RAG, memória cognitiva, fine-tuning.
* **Limites:** Não expõe UI. Usa B3/B7 para persistência.

### B7 — Infrastructure Layer
* **Responsabilidades:** Repositórios concretos (Postgres, Qdrant, NATS), clientes de cloud.
* **Limites:** Sem regra de negócio. Acessado apenas via interfaces.

### B8 — Interface Layer
* **Responsabilidades:** CLI, HTTP, gRPC. Tradução de requests para Services/MCP.
* **Limites:** Sem lógica de negócio. Não acessa infra diretamente.

### B9 — Security Layer
* **Responsabilidades:** Auth, RBAC, Tokens, Criptografia.
* **Limites:** Não decide fluxos de aplicação.

### B10 — Templates
* **Responsabilidades:** Arquivos `.tmpl`, manifestos de geração.
* **Limites:** Apenas dados estáticos/templates, sem lógica de execução.

### B11 — Tools
* **Responsabilidades:** Ferramentas CLI internas (Go) para build, deploy, validação.
* **Limites:** Não contém regras de domínio.

### B12 — Configuration
* **Responsabilidades:** Carga e validação de configs (YAML/Env).
* **Limites:** Apenas entrega configuração, não executa lógica.

### B13 — Scripts
* **Responsabilidades:** Automação shell/bash para orquestrar tools e deploy.
* **Limites:** Lógica de "cola" apenas.

### B14 — Documentation
* **Responsabilidades:** Blueprints, manuais, guias.
* **Limites:** Documentação passiva.

### B15 — Services Layer
* **Responsabilidades:** Orquestração, Use Cases, Policies, Facades. Ponto de entrada da lógica.
* **Limites:** Não define regras de domínio (B4) nem implementa infra (B7).

---

## 11. Árvore de Decisão para Agentes (Onde Trabalhar?)

Use esta árvore para decidir onde criar ou modificar código.

1. **Contato direto com usuário/mundo externo? (CLI/HTTP/API)**
   * SIM → **B8 (Interface)**
2. **Regra de negócio pura, entidade ou invariante?**
   * SIM → **B4 (Domain)**
3. **Fluxo de aplicação, orquestração de múltiplos módulos?**
   * SIM → **B15 (Services)**
4. **Acesso a banco, fila, storage ou serviço de cloud?**
   * SIM → **B7 (Infrastructure)**
5. **Estado distribuído, eventos, snapshots ou cache de estado?**
   * SIM → **B3 (State)**
6. **Inteligência Artificial, LLM, RAG, Memória?**
   * SIM → **B6 (AI)**
7. **Segurança, Auth, RBAC, Criptografia?**
   * SIM → **B9 (Security)**
8. **Templates de arquivos ou código?**
   * SIM → **B10 (Templates)**
9. **Ferramenta interna em Go (CLI utilitária)?**
   * SIM → **B11 (Tools)**
10. **Script de automação (Shell/Bash)?**
    * SIM → **B13 (Scripts)**
11. **Configuração do sistema?**
    * SIM → **B12 (Configuration)**
12. **Documentação?**
    * SIM → **B14 (Documentation)**
13. **Núcleo técnico compartilhado (Engine/Metrics)?**
    * SIM → **B1 (Core)**
14. **Protocolo MCP (Server/Handlers)?**
    * SIM → **B2 (MCP)**

---
---

## 🤖 Prompt System (Cheat Sheet para Agentes)

Copie o bloco abaixo para suas Custom Instructions ou `.cursorrules`:

```markdown
## MCP-HULK ARCHITECTURE RULES

1. **Decision Tree (Where to code?):**
   - Business Rules/Entities -> **B4 (Domain)**
   - Application Flows/Use Cases -> **B15 (Services)**
   - External Interface (API/CLI) -> **B8 (Interface)**
   - Database/Cloud/Infra -> **B7 (Infrastructure)**
   - AI/LLM/RAG -> **B6 (AI)**
   - State/Events/Cache -> **B3 (State)**
   - Security/Auth -> **B9 (Security)**
   - Internal Tools (Go) -> **B11 (Tools)**
   - Automation Scripts (Bash) -> **B13 (Scripts)**
   - MCP Protocol Specifics -> **B2 (MCP)**

2. **Critical Constraints:**
   - NEVER import B7 (Infra) into B4 (Domain).
   - NEVER put business logic in B8 (Interface).
   - NEVER put application services in B3 (State).
   - B15 (Services) is the entry point for logic.
   - Always prefer "Interface -> Service -> Domain -> Infra" flow.

3. **Reference:**
   - See `MCP-HULK-PLANO-GERAL-V1.md` for full details.
   - See `ARVORE-ARQUIVOS-DIRETORIOS-COMENTADA.md` for file locations.
```