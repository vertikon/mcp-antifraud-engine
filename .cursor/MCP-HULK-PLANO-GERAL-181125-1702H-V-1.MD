# 📘 MCP-HULK — PLANO GERAL v1

Documento unificado contendo:
- Blueprints dos BLOCOs 1–15
- Integrações oficiais
- Política de Estrutura & Nomenclatura
- Árvore Física Oficial
- Auditorias de Conformidade
- Princípios Arquiteturais
- Mapa Geral dos Blocos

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
A árvore do MCP-HULK define a estrutura completa do repositório: cmd/, internal/, configs/, scripts/, docs/, templates/, etc. Ela representa a materialização dos blueprints.

É a referência que garante que a organização real do repositório está em conformidade com a arquitetura pretendida.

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

## 9. Regras, Garantias e Dependências
- Cada bloco depende somente do que está abaixo dele.
- Nunca há dependências cíclicas.
- BLOCO-3 nunca pode conter services.
- BLOCO-4 nunca importa BLOCO-7.
- BLOCO-15 é o ponto de orquestração central.
- Cada blueprint define garantias arquiteturais obrigatórias.

---

## 10. Conclusão Geral
(placeholder)

# 📘 MCP-HULK — PLANO GERAL v1

Documento unificado contendo:

* Blueprints dos BLOCOs 1–15
* Integrações oficiais
* Política de Estrutura & Nomenclatura
* Árvore Física Oficial
* Auditorias de Conformidade
* Princípios Arquiteturais
* Mapa Geral dos Blocos

### **B1 — Core Platform**

Função: **Fornecer a base operacional do sistema** — runtime, scheduler, caches, engine de execução, métricas, alertas e todo o núcleo de performance. Tudo que roda no Hulk depende do B1.

### **B2 — MCP Protocol**

Função: **Ser a porta MCP do Hulk** — recebe requisições MCP, expõe tools, gerencia handlers, valida projetos, gera artefatos e controla comunicação JSON-RPC.

### **B3 — State Management**

Função: **Manter o estado distribuído do Hulk** — snapshots, event sourcing, sincronização de nós. É a verdade viva do sistema.

### **B4 — Domain Layer**

Função: **Guardar a inteligência de negócio** — entidades, invariantes, regras puras, value objects e contratos do domínio.

### **B5 — Versioning & Migration**

Função: **Controlar todas as versões** — knowledge, dados, esquemas, modelos e migrações. Garante histórico, rollback e comparações.

### **B6 — AI Layer**

Função: **Ser o cérebro cognitivo** — LLM, RAG, memória, retrievers, fine-tuning, avaliação, roteamento inteligente.

### **B7 — Infrastructure Layer**

Função: **Conectar o Hulk ao mundo** — bancos, cloud, mensageria, servidores, armazenamento, GPU externa.

### **B8 — Interface Layer**

Função: **Expor o Hulk** — CLI, APIs, HTTP/gRPC, UX operacional.

### **B9 — Security Layer**

Função: **Proteger o sistema** — auth, tokens, sessões, RBAC, encryption, secure storage.

### **B10 — Templates**

Função: **Fornecer modelos oficiais** para geração de MCPs, código, serviços, configs e artefatos.

### **B11 — Tools**

Função: **Ferramentas internas de alto poder** — geração, validação, deploy, inspeção, automação.

### **B12 — Configuration**

Função: **Centralizar configuração** — YAML, .env, variáveis de ambiente, validação e carregamento.

### **B13 — Scripts**

Função: **Automação operacional** — setup, geração, validação, deploy, manutenção.

### **B14 — Documentation Layer**

Função: **Ser a mente documental** — arquitetura, guias, API, examples, validações, requisitos.

### **B15 — Services Layer**

Função: **Orquestrar o Hulk** — use cases, policies, facades, fluxo entre blocos, lógica de aplicação.

---

## 1. Visão Geral do MCP-HULK

O MCP-HULK é o ecossistema oficial de geração, validação, operação e orquestração de projetos MCP (Model Context Protocol). Ele organiza toda a arquitetura em **15 blocos funcionais**, cada um responsável por uma função específica, garantindo consistência, escalabilidade e governança. Este plano reúne tudo em um manual único para uso de desenvolvimento, operação e agentes.

---

## 2. Estrutura Geral (Blocos 1–15)

### Função Operacional de Cada Bloco

Cada bloco representa uma função operacional clara dentro da arquitetura.

* **B1 — Core Platform:** runtime, engine, scheduler, cache, métricas.
* **B2 — MCP Protocol:** comunicação, tools, handlers, generators/validators.
* **B3 — State Management:** estado distribuído, snapshots, event sourcing.
* **B4 — Domain Layer:** entidades, regras e invariantes.
* **B5 — Versioning & Migration:** versionamento de knowledge, dados, modelos.
* **B6 — AI Layer:** LLM, RAG, memória, fine-tuning.
* **B7 — Infrastructure:** storage, bancos, mensageria, cloud.
* **B8 — Interface Layer:** CLI/API/HTTP/gRPC.
* **B9 — Security Layer:** auth, OAuth, token, RBAC, encryption.
* **B10 — Templates:** templates de geração.
* **B11 — Tools:** ferramentas utilitárias CLI.
* **B12 — Configuration:** sistema central de configuração.
* **B13 — Scripts:** automações operacionais.
* **B14 — Documentation:** fonte de verdade conceitual.
* **B15 — Services Layer:** orquestração e use cases.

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

* Regras de diretórios
* Convenções de nomenclatura
* Separação rígida entre blocos
* Responsabilidades de cada camada
* Padrões que o agente CLI deve seguir
* Proibições (ex.: services nunca podem estar no B3)

Esta política é a base do comportamento do sistema.

---

## 7. Árvore Física Oficial

A árvore do MCP-HULK define a estrutura completa do repositório: cmd/, internal/, configs/, scripts/, docs/, templates/, etc. Ela representa a materialização dos blueprints.

É a referência que garante que a organização real do repositório está em conformidade com a arquitetura pretendida.

---

## 8. Tabela Oficial de Blocos (MAPA-GERAL)

| Bloco | Nome             | Função Principal                 |
| ----- | ---------------- | -------------------------------- |
| B1    | Core Platform    | Execução, performance, scheduler |
| B2    | MCP Protocol     | Tools, comunicação, geração      |
| B3    | State Management | Estado distribuído, eventos      |
| B4    | Domain           | Regras de negócio e entidades    |
| B5    | Versioning       | Versionamento e migrações        |
| B6    | AI Layer         | LLM/RAG/memória/fine-tuning      |
| B7    | Infrastructure   | Persistência, cloud, bancos      |
| B8    | Interface Layer  | CLI/API/HTTP                     |
| B9    | Security         | Auth, OAuth, RBAC                |
| B10   | Templates        | Templates oficiais               |
| B11   | Tools            | Ferramentas internas             |
| B12   | Configuration    | Sistema de configuração          |
| B13   | Scripts          | Automação operacional            |
| B14   | Documentation    | Fonte de verdade conceitual      |
| B15   | Services Layer   | Application/use cases            |

---

## 9. Regras, Garantias e Dependências

* Cada bloco depende somente do que está abaixo dele.
* Nunca há dependências cíclicas.
* BLOCO-3 nunca pode conter services.
* BLOCO-4 nunca importa BLOCO-7.
* BLOCO-15 é o ponto de orquestração central.
* Cada blueprint define garantias arquiteturais obrigatórias.

---

## 10. Conclusão Geral

(placeholder)

# 📘 MCP-HULK — PLANO GERAL v1

Documento unificado contendo:

* Blueprints dos BLOCOs 1–15
* Integrações oficiais
* Política de Estrutura & Nomenclatura
* Árvore Física Oficial
* Auditorias de Conformidade
* Princípios Arquiteturais
* Mapa Geral dos Blocos

### **B1 — Core Platform**

Função: **Fornecer a base operacional do sistema** — runtime, scheduler, caches, engine de execução, métricas, alertas e todo o núcleo de performance. Tudo que roda no Hulk depende do B1.

### **B2 — MCP Protocol**

Função: **Ser a porta MCP do Hulk** — recebe requisições MCP, expõe tools, gerencia handlers, valida projetos, gera artefatos e controla comunicação JSON-RPC.

### **B3 — State Management**

Função: **Manter o estado distribuído do Hulk** — snapshots, event sourcing, sincronização de nós. É a verdade viva do sistema.

### **B4 — Domain Layer**

Função: **Guardar a inteligência de negócio** — entidades, invariantes, regras puras, value objects e contratos do domínio.

### **B5 — Versioning & Migration**

Função: **Controlar todas as versões** — knowledge, dados, esquemas, modelos e migrações. Garante histórico, rollback e comparações.

### **B6 — AI Layer**

Função: **Ser o cérebro cognitivo** — LLM, RAG, memória, retrievers, fine-tuning, avaliação, roteamento inteligente.

### **B7 — Infrastructure Layer**

Função: **Conectar o Hulk ao mundo** — bancos, cloud, mensageria, servidores, armazenamento, GPU externa.

### **B8 — Interface Layer**

Função: **Expor o Hulk** — CLI, APIs, HTTP/gRPC, UX operacional.

### **B9 — Security Layer**

Função: **Proteger o sistema** — auth, tokens, sessões, RBAC, encryption, secure storage.

### **B10 — Templates**

Função: **Fornecer modelos oficiais** para geração de MCPs, código, serviços, configs e artefatos.

### **B11 — Tools**

Função: **Ferramentas internas de alto poder** — geração, validação, deploy, inspeção, automação.

### **B12 — Configuration**

Função: **Centralizar configuração** — YAML, .env, variáveis de ambiente, validação e carregamento.

### **B13 — Scripts**

Função: **Automação operacional** — setup, geração, validação, deploy, manutenção.

### **B14 — Documentation Layer**

Função: **Ser a mente documental** — arquitetura, guias, API, examples, validações, requisitos.

### **B15 — Services Layer**

Função: **Orquestrar o Hulk** — use cases, policies, facades, fluxo entre blocos, lógica de aplicação.

---

## 1. Visão Geral do MCP-HULK

O MCP-HULK é o ecossistema oficial de geração, validação, operação e orquestração de projetos MCP (Model Context Protocol). Ele organiza toda a arquitetura em **15 blocos funcionais**, cada um responsável por uma função específica, garantindo consistência, escalabilidade e governança. Este plano reúne tudo em um manual único para uso de desenvolvimento, operação e agentes.

---

## 2. Estrutura Geral (Blocos 1–15)

### Função Operacional de Cada Bloco

Cada bloco representa uma função operacional clara dentro da arquitetura.

* **B1 — Core Platform:** runtime, engine, scheduler, cache, métricas.
* **B2 — MCP Protocol:** comunicação, tools, handlers, generators/validators.
* **B3 — State Management:** estado distribuído, snapshots, event sourcing.
* **B4 — Domain Layer:** entidades, regras e invariantes.
* **B5 — Versioning & Migration:** versionamento de knowledge, dados, modelos.
* **B6 — AI Layer:** LLM, RAG, memória, fine-tuning.
* **B7 — Infrastructure:** storage, bancos, mensageria, cloud.
* **B8 — Interface Layer:** CLI/API/HTTP/gRPC.
* **B9 — Security Layer:** auth, OAuth, token, RBAC, encryption.
* **B10 — Templates:** templates de geração.
* **B11 — Tools:** ferramentas utilitárias CLI.
* **B12 — Configuration:** sistema central de configuração.
* **B13 — Scripts:** automações operacionais.
* **B14 — Documentation:** fonte de verdade conceitual.
* **B15 — Services Layer:** orquestração e use cases.

---

## 3. Fluxos Funcionais (Como os Blocos Conversam)

A seguir estão os **fluxos funcionais oficiais** do MCP-HULK — descrições operacionais de como os blocos se comunicam entre si para executar cada tipo de operação. Estes fluxos são projetados para agentes MCP, devs e operadores entenderem exatamente **quem chama quem**, **em qual ordem**, **e por quê**.

---

### 🔵 **Fluxo 1 — Criação de um MCP (Create MCP)**

**Objetivo:** Criar um MCP válido, registrar domínio, validar estrutura e persistir.

1. **B8 → B15** — CLI/API chama Use Case `CreateMCP`.
2. **B15 → B4** — Validação de domínio (entidade MCP, invariantes).
3. **B15 → B10** — Seleção de template inicial.
4. **B15 → B2** — Validação estrutural MCP (tree, deps, schema).
5. **B15 → B7** — Persistência do MCP no Postgres.
6. **B15 → B3** — Registro do estado inicial e evento de criação.
7. **B15 → B14** — Documentação automática.

**Resultado:** MCP criado, validado, persistido e registrado no estado.

---

### 🔵 **Fluxo 2 — Gerar Código / Artefatos (Generate MCP)**

**Objetivo:** Gerar o projeto final com base nos templates e nas configs.

1. **B8 → B15** — Chamada de geração.
2. **B15 → B2** — Ativa Generator conforme stack (go/web/tinygo).
3. **B2 → B10** — Carrega templates oficiais.
4. **B2 → B11** — Usa tools internas para gerar código.
5. **B15 → B7** — Persistência opcional no filesystem ou storage.
6. **B3** — Atualiza estado e eventos.

**Resultado:** Código gerado, validado e armazenado.

---

### 🔵 **Fluxo 3 — Execução de AI (Chat / Retrieval / Memory)**

1. **B8 → B15** — Chamada para AIOrchestrator.
2. **B15 → B6/core** — Seleção do provedor LLM via Router.
3. **B15 → B6/memory** — Recupera memórias relevantes.
4. **B15 → B6/knowledge** — Executa RAG híbrido.
5. **B15 → B6/core** — Geração final (LLM).
6. **B15 → B6/memory** — Grava memória episódica/semântica.
7. **B15 → B3** — Eventos de IA registrados no estado.

**Resultado:** Resposta contextual, memória atualizada.

---

### 🔵 **Fluxo 4 — Deploy (K8s / Docker / Serverless / Hybrid)**

1. **B8 → B13** — Scripts de deploy acionados.
2. **B13 → B11** — Tools-deployer (Go) executadas.
3. **B11 → B7/cloud** — Provisionamento e deploy.
4. **B11 → B5** — Versionamento de deploy.
5. **B11 → B3** — Estado atualizado (deploy OK/FAIL).
6. **B14** — Atualização de documentação.

**Resultado:** Deploy completo com versionamento e estado.

---

### 🔵 **Fluxo 5 — Versionamento (Knowledge / Data / Models)**

1. **B15 → B5** — Criação de nova versão.
2. **B5 → B7** — Persistência da nova versão.
3. **B5 → B3** — Registro de eventos de versionamento.
4. **B5 → B6** — Atualiza modelos ou embeddings.
5. **B14** — Documentação automática.

**Resultado:** Nova versão criada, validada, registrada e documentada.

---

### 🔵 **Fluxo 6 — Event Sourcing / Snapshots / State Sync**

1. **B3/store** — Operação de estado (SET/CAS/etc).
2. **B3/events** — Registro no event store.
3. **B3/cache** — Cache sincronizado.
4. **B7/messaging** — Broadcast opcional via NATS.
5. **B3/store** — Snapshots gerados conforme regras.
6. **B3/store** — State Sync entre nós.

**Resultado:** Consistência distribuída confiável.

---

### 🔵 **Fluxo 7 — Segurança (Auth / RBAC / Tokens / Sessions)**

1. **B8 → B9** — Autenticação inicial.
2. **B9 → B7** — Consulta de usuários/repos.
3. **B9 → B9/token** — Geração de JWT.
4. **B9 → B9/session** — Registro de sessão.
5. **B9 → B9/rbac** — Autorização dinâmica.
6. **B3** — Eventos de segurança opcionais.

**Resultado:** Acesso seguro, auditável e baseado em regras.

---

### 🔵 **Fluxo 8 — Migração e Rollback (Knowledge/Data/Models)**

1. **B15 → B5** — Solicitação de migração.
2. **B5 → B7** — Execução da migração.
3. **B5 → B5** — Validação de integridade.
4. **B5 → B3** — Registro do estado e eventos.
5. **B14** — Atualização de documentação.

**Resultado:** Migração segura com rollback disponível.

---

### 🔵 **Fluxo 9 — Scripts Operacionais**

1. **B8/CLI → B13** — Execução de automação.
2. **B13 → B11** — Tool Go executada.
3. **B11 → B2/B7/B10** — Ação específica.
4. **B13 → B14** — Logs e documentação.

**Resultado:** Operação automatizada, repetível e segura.

---

### 🔵 **Fluxo 10 — Documentação Automática**

1. **B15/B2/B5/B7** — Evento significativo.
2. **B14** — Gera/atualiza documentação.
3. **B7** — Persiste artefatos.
4. **B3** — Registro no estado.

**Resultado:** Documentação sempre atualizada.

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

* Regras de diretórios
* Convenções de nomenclatura
* Separação rígida entre blocos
* Responsabilidades de cada camada
* Padrões que o agente CLI deve seguir
* Proibições (ex.: services nunca podem estar no B3)

Esta política é a base do comportamento do sistema.

---

## 7. Árvore Física Oficial

A árvore do MCP-HULK define a estrutura completa do repositório: cmd/, internal/, configs/, scripts/, docs/, templates/, etc. Ela representa a materialização dos blueprints.

É a referência que garante que a organização real do repositório está em conformidade com a arquitetura pretendida.

---

## 8. Tabela Oficial de Blocos (MAPA-GERAL)

| Bloco | Nome             | Função Principal                 |
| ----- | ---------------- | -------------------------------- |
| B1    | Core Platform    | Execução, performance, scheduler |
| B2    | MCP Protocol     | Tools, comunicação, geração      |
| B3    | State Management | Estado distribuído, eventos      |
| B4    | Domain           | Regras de negócio e entidades    |
| B5    | Versioning       | Versionamento e migrações        |
| B6    | AI Layer         | LLM/RAG/memória/fine-tuning      |
| B7    | Infrastructure   | Persistência, cloud, bancos      |
| B8    | Interface Layer  | CLI/API/HTTP                     |
| B9    | Security         | Auth, OAuth, RBAC                |
| B10   | Templates        | Templates oficiais               |
| B11   | Tools            | Ferramentas internas             |
| B12   | Configuration    | Sistema de configuração          |
| B13   | Scripts          | Automação operacional            |
| B14   | Documentation    | Fonte de verdade conceitual      |
| B15   | Services Layer   | Application/use cases            |

---

## 9. Regras, Garantias e Dependências

* Cada bloco depende somente do que está abaixo dele.
* Nunca há dependências cíclicas.
* BLOCO-3 nunca pode conter services.
* BLOCO-4 nunca importa BLOCO-7.
* BLOCO-15 é o ponto de orquestração central.
* Cada blueprint define garantias arquiteturais obrigatórias.

---

## 10. Conclusão Geral

(placeholder)


# 📘 MCP-HULK — PLANO GERAL v1

Documento unificado contendo:

* Blueprints dos BLOCOs 1–15
* Integrações oficiais
* Política de Estrutura & Nomenclatura
* Árvore Física Oficial
* Auditorias de Conformidade
* Princípios Arquiteturais
* Mapa Geral dos Blocos

### **B1 — Core Platform**

Função: **Fornecer a base operacional do sistema** — runtime, scheduler, caches, engine de execução, métricas, alertas e todo o núcleo de performance. Tudo que roda no Hulk depende do B1.

### **B2 — MCP Protocol**

Função: **Ser a porta MCP do Hulk** — recebe requisições MCP, expõe tools, gerencia handlers, valida projetos, gera artefatos e controla comunicação JSON-RPC.

### **B3 — State Management**

Função: **Manter o estado distribuído do Hulk** — snapshots, event sourcing, sincronização de nós. É a verdade viva do sistema.

### **B4 — Domain Layer**

Função: **Guardar a inteligência de negócio** — entidades, invariantes, regras puras, value objects e contratos do domínio.

### **B5 — Versioning & Migration**

Função: **Controlar todas as versões** — knowledge, dados, esquemas, modelos e migrações. Garante histórico, rollback e comparações.

### **B6 — AI Layer**

Função: **Ser o cérebro cognitivo** — LLM, RAG, memória, retrievers, fine-tuning, avaliação, roteamento inteligente.

### **B7 — Infrastructure Layer**

Função: **Conectar o Hulk ao mundo** — bancos, cloud, mensageria, servidores, armazenamento, GPU externa.

### **B8 — Interface Layer**

Função: **Expor o Hulk** — CLI, APIs, HTTP/gRPC, UX operacional.

### **B9 — Security Layer**

Função: **Proteger o sistema** — auth, tokens, sessões, RBAC, encryption, secure storage.

### **B10 — Templates**

Função: **Fornecer modelos oficiais** para geração de MCPs, código, serviços, configs e artefatos.

### **B11 — Tools**

Função: **Ferramentas internas de alto poder** — geração, validação, deploy, inspeção, automação.

### **B12 — Configuration**

Função: **Centralizar configuração** — YAML, .env, variáveis de ambiente, validação e carregamento.

### **B13 — Scripts**

Função: **Automação operacional** — setup, geração, validação, deploy, manutenção.

### **B14 — Documentation Layer**

Função: **Ser a mente documental** — arquitetura, guias, API, examples, validações, requisitos.

### **B15 — Services Layer**

Função: **Orquestrar o Hulk** — use cases, policies, facades, fluxo entre blocos, lógica de aplicação.

---

## 1. Visão Geral do MCP-HULK

O MCP-HULK é o ecossistema oficial de geração, validação, operação e orquestração de projetos MCP (Model Context Protocol). Ele organiza toda a arquitetura em **15 blocos funcionais**, cada um responsável por uma função específica, garantindo consistência, escalabilidade e governança. Este plano reúne tudo em um manual único para uso de desenvolvimento, operação e agentes.

---

## 2. Estrutura Geral (Blocos 1–15)

### Função Operacional de Cada Bloco

Cada bloco representa uma função operacional clara dentro da arquitetura.

* **B1 — Core Platform:** runtime, engine, scheduler, cache, métricas.
* **B2 — MCP Protocol:** comunicação, tools, handlers, generators/validators.
* **B3 — State Management:** estado distribuído, snapshots, event sourcing.
* **B4 — Domain Layer:** entidades, regras e invariantes.
* **B5 — Versioning & Migration:** versionamento de knowledge, dados, modelos.
* **B6 — AI Layer:** LLM, RAG, memória, fine-tuning.
* **B7 — Infrastructure:** storage, bancos, mensageria, cloud.
* **B8 — Interface Layer:** CLI/API/HTTP/gRPC.
* **B9 — Security Layer:** auth, OAuth, token, RBAC, encryption.
* **B10 — Templates:** templates de geração.
* **B11 — Tools:** ferramentas utilitárias CLI.
* **B12 — Configuration:** sistema central de configuração.
* **B13 — Scripts:** automações operacionais.
* **B14 — Documentation:** fonte de verdade conceitual.
* **B15 — Services Layer:** orquestração e use cases.

---

## 3. Fluxos Funcionais (Como os Blocos Conversam)

A seguir estão os **fluxos funcionais oficiais** do MCP‑HULK — descrições operacionais de como os blocos se comunicam entre si para executar cada tipo de operação. Estes fluxos são projetados para agentes MCP, devs e operadores entenderem exatamente **quem chama quem**, **em qual ordem**, **e por quê**.

---

### 🔵 **Fluxo 1 — Criação de um MCP (Create MCP)**

**Objetivo:** Criar um MCP válido, registrar domínio, validar estrutura e persistir.

1. **B8 → B15** — CLI/API chama Use Case `CreateMCP`.
2. **B15 → B4** — Validação de domínio (entidade MCP, invariantes).
3. **B15 → B10** — Seleção de template inicial.
4. **B15 → B2** — Validação estrutural MCP (tree, deps, schema).
5. **B15 → B7** — Persistência do MCP no Postgres.
6. **B15 → B3** — Registro do estado inicial e evento de criação.
7. **B15 → B14** — Documentação automática.

**Resultado:** MCP criado, validado, persistido e registrado no estado.

---

### 🔵 **Fluxo 2 — Gerar Código / Artefatos (Generate MCP)**

**Objetivo:** Gerar o projeto final com base nos templates e nas configs.

1. **B8 → B15** — Chamada de geração.
2. **B15 → B2** — Ativa Generator conforme stack (go/web/tinygo).
3. **B2 → B10** — Carrega templates oficiais.
4. **B2 → B11** — Usa tools internas para gerar código.
5. **B15 → B7** — Persistência opcional no filesystem ou storage.
6. **B3** — Atualiza estado e eventos.

**Resultado:** Código gerado, validado e armazenado.

---

### 🔵 **Fluxo 3 — Execução de AI (Chat / Retrieval / Memory)**

1. **B8 → B15** — Chamada para AIOrchestrator.
2. **B15 → B6/core** — Seleção do provedor LLM via Router.
3. **B15 → B6/memory** — Recupera memórias relevantes.
4. **B15 → B6/knowledge** — Executa RAG híbrido.
5. **B15 → B6/core** — Geração final (LLM).
6. **B15 → B6/memory** — Grava memória episódica/semântica.
7. **B15 → B3** — Eventos de IA registrados no estado.

**Resultado:** Resposta contextual, memória atualizada.

---

### 🔵 **Fluxo 4 — Deploy (K8s / Docker / Serverless / Hybrid)**

1. **B8 → B13** — Scripts de deploy acionados.
2. **B13 → B11** — Tools-deployer (Go) executadas.
3. **B11 → B7/cloud** — Provisionamento e deploy.
4. **B11 → B5** — Versionamento de deploy.
5. **B11 → B3** — Estado atualizado (deploy OK/FAIL).
6. **B14** — Atualização de documentação.

**Resultado:** Deploy completo com versionamento e estado.

---

### 🔵 **Fluxo 5 — Versionamento (Knowledge / Data / Models)**

1. **B15 → B5** — Criação de nova versão.
2. **B5 → B7** — Persistência da nova versão.
3. **B5 → B3** — Registro de eventos de versionamento.
4. **B5 → B6** — Atualiza modelos ou embeddings.
5. **B14** — Documentação automática.

**Resultado:** Nova versão criada, validada, registrada e documentada.

---

### 🔵 **Fluxo 6 — Event Sourcing / Snapshots / State Sync**

1. **B3/store** — Operação de estado (SET/CAS/etc).
2. **B3/events** — Registro no event store.
3. **B3/cache** — Cache sincronizado.
4. **B7/messaging** — Broadcast opcional via NATS.
5. **B3/store** — Snapshots gerados conforme regras.
6. **B3/store** — State Sync entre nós.

**Resultado:** Consistência distribuída confiável.

---

### 🔵 **Fluxo 7 — Segurança (Auth / RBAC / Tokens / Sessions)**

1. **B8 → B9** — Autenticação inicial.
2. **B9 → B7** — Consulta de usuários/repos.
3. **B9 → B9/token** — Geração de JWT.
4. **B9 → B9/session** — Registro de sessão.
5. **B9 → B9/rbac** — Autorização dinâmica.
6. **B3** — Eventos de segurança opcionais.

**Resultado:** Acesso seguro, auditável e baseado em regras.

---

### 🔵 **Fluxo 8 — Migração e Rollback (Knowledge/Data/Models)**

1. **B15 → B5** — Solicitação de migração.
2. **B5 → B7** — Execução da migração.
3. **B5 → B5** — Validação de integridade.
4. **B5 → B3** — Registro do estado e eventos.
5. **B14** — Atualização de documentação.

**Resultado:** Migração segura com rollback disponível.

---

### 🔵 **Fluxo 9 — Scripts Operacionais**

1. **B8/CLI → B13** — Execução de automação.
2. **B13 → B11** — Tool Go executada.
3. **B11 → B2/B7/B10** — Ação específica.
4. **B13 → B14** — Logs e documentação.

**Resultado:** Operação automatizada, repetível e segura.

---

### 🔵 **Fluxo 10 — Documentação Automática**

1. **B15/B2/B5/B7** — Evento significativo.
2. **B14** — Gera/atualiza documentação.
3. **B7** — Persiste artefatos.
4. **B3** — Registro no estado.

**Resultado:** Documentação sempre atualizada.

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

* Regras de diretórios
* Convenções de nomenclatura
* Separação rígida entre blocos
* Responsabilidades de cada camada
* Padrões que o agente CLI deve seguir
* Proibições (ex.: services nunca podem estar no B3)

Esta política é a base do comportamento do sistema.

---

## 7. Árvore Física Oficial

A árvore do MCP-HULK define a estrutura completa do repositório: cmd/, internal/, configs/, scripts/, docs/, templates/, etc. Ela representa a materialização dos blueprints.

É a referência que garante que a organização real do repositório está em conformidade com a arquitetura pretendida.

---

## 8. Tabela Oficial de Blocos (MAPA-GERAL)

| Bloco | Nome             | Função Principal                 |
| ----- | ---------------- | -------------------------------- |
| B1    | Core Platform    | Execução, performance, scheduler |
| B2    | MCP Protocol     | Tools, comunicação, geração      |
| B3    | State Management | Estado distribuído, eventos      |
| B4    | Domain           | Regras de negócio e entidades    |
| B5    | Versioning       | Versionamento e migrações        |
| B6    | AI Layer         | LLM/RAG/memória/fine-tuning      |
| B7    | Infrastructure   | Persistência, cloud, bancos      |
| B8    | Interface Layer  | CLI/API/HTTP                     |
| B9    | Security         | Auth, OAuth, RBAC                |
| B10   | Templates        | Templates oficiais               |
| B11   | Tools            | Ferramentas internas             |
| B12   | Configuration    | Sistema de configuração          |
| B13   | Scripts          | Automação operacional            |
| B14   | Documentation    | Fonte de verdade conceitual      |
| B15   | Services Layer   | Application/use cases            |

---

## 9. Regras, Garantias e Dependências

Nesta seção estão os **princípios funcionais** que definem o comportamento esperado de cada camada (bloco). São regras que os agentes, devs e operadores devem seguir para manter a arquitetura íntegra.

---

### 🧩 B1 — Core Platform

* Nunca contém regra de negócio.
* Fornece serviços de runtime, scheduler, cache, métricas e alertas.
* Pode ser usado por qualquer outro bloco.
* Não depende de nenhum bloco acima.
* Se algo é "núcleo técnico" e reutilizável, pertence aqui.

### 🔗 B2 — MCP Protocol

* É a **porta de entrada MCP**.
* Nunca implementa domínio ou infraestrutura direta.
* Apenas orquestra chamadas para B4, B6, B7, B10, B11 via contratos.
* Define ferramentas, handlers e schemas MCP.

### 🌳 B3 — State Management

* Responsável por **estado, eventos e cache**, nada mais.
* Proibido conter services de aplicação.
* Não acessa UI/API e nem controladores.
* Serve como "fonte de verdade" de estado para todos os blocos.

### 🧠 B4 — Domain Layer

* Contém apenas **regras de negócio puras**.
* Não conhece infraestrutura nem detalhes técnicos.
* Não importa B7, B8, B9, B13.
* Define invariantes, entidades e value objects.

### 📚 B5 — Versioning & Migration

* Controla versões de knowledge, dados e modelos.
* Não implementa lógica de domínio.
* Usa B7 para persistência e B3 para eventos.
* Toda alteração relevante deve passar por aqui.

### 🤖 B6 — AI Layer

* Centraliza tudo de IA: LLM, RAG, memória, fine-tuning.
* Não conhece UI/API diretamente.
* É acionado por B15, B2, B11.
* Nunca grava estado direto fora dos contratos (usa B3/B5/B7).

### ☁️ B7 — Infrastructure Layer

* Implementa acessos concretos (bancos, filas, cloud, storage).
* Nunca contém regra de negócio.
* Implementa contratos definidos em B4/B5/B6/B15.
* É sempre acessado indiretamente via interfaces.

### 🎛️ B8 — Interface Layer

* Expõe CLI, HTTP, gRPC, UI.
* Não contém regra de negócio.
* Chama exclusivamente B15 (Services) e B2 (MCP) para lógica.
* É a borda do sistema com o mundo externo.

### 🛡️ B9 — Security Layer

* Centraliza auth, tokens, sessões, RBAC, encryption.
* Não implementa domínio.
* Pode ser usado por qualquer bloco que precise de segurança.
* Nunca depende de UI/API.

### 🧩 B10 — Templates

* Guarda templates oficiais e nada além disso.
* Não contém lógica de negócio.
* É consultado por B2, B11, B13, B15.

### 🛠️ B11 — Tools

* Implementa ferramentas Go/CLI internas.
* É acionado principalmente por scripts (B13) e MCP (B2).
* Não contém regra de negócio; apenas operacionaliza fluxos.

### 📐 B12 — Configuration

* Centraliza configuração de todos os blocos.
* Nenhum bloco deve ler configurações "cruas" direto do ambiente.
* Toda configuração sensível passa por aqui.

### 📜 B13 — Scripts

* Orquestra automações chamando B11, B2, B7, B14.
* Não implementa regras; apenas encadeia comandos.
* Usa sempre configurações do B12.

### 📖 B14 — Documentation Layer

* Documenta tudo: arquitetura, API, fluxos, decisões.
* Não contém código de negócio.
* Pode ser atualizado automaticamente a partir de eventos.

### 🎯 B15 — Services Layer

* É o **orquestrador oficial do Hulk**.
* Contém use cases, policies, orchestrators e facades.
* Não contém regra de domínio; apenas coordena B4, B2, B3, B6, B7.
* É o ponto padrão de entrada para lógica de aplicação a partir de B8.

---

### Regras Globais

* Cada bloco depende apenas de blocos "abaixo" na pilha.
* É proibido criar dependências cíclicas.
* BLOCO-3 nunca contém services.
* BLOCO-4 nunca importa infraestrutura concreta.
* BLOCO-15 concentra os fluxos de aplicação.
* Modificações estruturais devem respeitar os blueprints e este plano geral.


# 📘 MCP-HULK — PLANO GERAL v1

Documento unificado contendo:

* Blueprints dos BLOCOs 1–15
* Integrações oficiais
* Política de Estrutura & Nomenclatura
* Árvore Física Oficial
* Auditorias de Conformidade
* Princípios Arquiteturais
* Mapa Geral dos Blocos

### **B1 — Core Platform**

Função: **Fornecer a base operacional do sistema** — runtime, scheduler, caches, engine de execução, métricas, alertas e todo o núcleo de performance. Tudo que roda no Hulk depende do B1.

### **B2 — MCP Protocol**

Função: **Ser a porta MCP do Hulk** — recebe requisições MCP, expõe tools, gerencia handlers, valida projetos, gera artefatos e controla comunicação JSON-RPC.

### **B3 — State Management**

Função: **Manter o estado distribuído do Hulk** — snapshots, event sourcing, sincronização de nós. É a verdade viva do sistema.

### **B4 — Domain Layer**

Função: **Guardar a inteligência de negócio** — entidades, invariantes, regras puras, value objects e contratos do domínio.

### **B5 — Versioning & Migration**

Função: **Controlar todas as versões** — knowledge, dados, esquemas, modelos e migrações. Garante histórico, rollback e comparações.

### **B6 — AI Layer**

Função: **Ser o cérebro cognitivo** — LLM, RAG, memória, retrievers, fine-tuning, avaliação, roteamento inteligente.

### **B7 — Infrastructure Layer**

Função: **Conectar o Hulk ao mundo** — bancos, cloud, mensageria, servidores, armazenamento, GPU externa.

### **B8 — Interface Layer**

Função: **Expor o Hulk** — CLI, APIs, HTTP/gRPC, UX operacional.

### **B9 — Security Layer**

Função: **Proteger o sistema** — auth, tokens, sessões, RBAC, encryption, secure storage.

### **B10 — Templates**

Função: **Fornecer modelos oficiais** para geração de MCPs, código, serviços, configs e artefatos.

### **B11 — Tools**

Função: **Ferramentas internas de alto poder** — geração, validação, deploy, inspeção, automação.

### **B12 — Configuration**

Função: **Centralizar configuração** — YAML, .env, variáveis de ambiente, validação e carregamento.

### **B13 — Scripts**

Função: **Automação operacional** — setup, geração, validação, deploy, manutenção.

### **B14 — Documentation Layer**

Função: **Ser a mente documental** — arquitetura, guias, API, examples, validações, requisitos.

### **B15 — Services Layer**

Função: **Orquestrar o Hulk** — use cases, policies, facades, fluxo entre blocos, lógica de aplicação.

---

## 1. Visão Geral do MCP-HULK

O MCP-HULK é o ecossistema oficial de geração, validação, operação e orquestração de projetos MCP (Model Context Protocol). Ele organiza toda a arquitetura em **15 blocos funcionais**, cada um responsável por uma função específica, garantindo consistência, escalabilidade e governança. Este plano reúne tudo em um manual único para uso de desenvolvimento, operação e agentes.

---

## 2. Estrutura Geral (Blocos 1–15)

### Função Operacional de Cada Bloco

Cada bloco representa uma função operacional clara dentro da arquitetura.

* **B1 — Core Platform:** runtime, engine, scheduler, cache, métricas.
* **B2 — MCP Protocol:** comunicação, tools, handlers, generators/validators.
* **B3 — State Management:** estado distribuído, snapshots, event sourcing.
* **B4 — Domain Layer:** entidades, regras e invariantes.
* **B5 — Versioning & Migration:** versionamento de knowledge, dados, modelos.
* **B6 — AI Layer:** LLM, RAG, memória, fine-tuning.
* **B7 — Infrastructure:** storage, bancos, mensageria, cloud.
* **B8 — Interface Layer:** CLI/API/HTTP/gRPC.
* **B9 — Security Layer:** auth, OAuth, token, RBAC, encryption.
* **B10 — Templates:** templates de geração.
* **B11 — Tools:** ferramentas utilitárias CLI.
* **B12 — Configuration:** sistema central de configuração.
* **B13 — Scripts:** automações operacionais.
* **B14 — Documentation:** fonte de verdade conceitual.
* **B15 — Services Layer:** orquestração e use cases.

---

## 3. Fluxos Funcionais (Como os Blocos Conversam)

A seguir estão os **fluxos funcionais oficiais** do MCP‑HULK — descrições operacionais de como os blocos se comunicam entre si para executar cada tipo de operação. Estes fluxos são projetados para agentes MCP, devs e operadores entenderem exatamente **quem chama quem**, **em qual ordem**, **e por quê**.

---

### 🔵 **Fluxo 1 — Criação de um MCP (Create MCP)**

**Objetivo:** Criar um MCP válido, registrar domínio, validar estrutura e persistir.

1. **B8 → B15** — CLI/API chama Use Case `CreateMCP`.
2. **B15 → B4** — Validação de domínio (entidade MCP, invariantes).
3. **B15 → B10** — Seleção de template inicial.
4. **B15 → B2** — Validação estrutural MCP (tree, deps, schema).
5. **B15 → B7** — Persistência do MCP no Postgres.
6. **B15 → B3** — Registro do estado inicial e evento de criação.
7. **B15 → B14** — Documentação automática.

**Resultado:** MCP criado, validado, persistido e registrado no estado.

---

### 🔵 **Fluxo 2 — Gerar Código / Artefatos (Generate MCP)**

**Objetivo:** Gerar o projeto final com base nos templates e nas configs.

1. **B8 → B15** — Chamada de geração.
2. **B15 → B2** — Ativa Generator conforme stack (go/web/tinygo).
3. **B2 → B10** — Carrega templates oficiais.
4. **B2 → B11** — Usa tools internas para gerar código.
5. **B15 → B7** — Persistência opcional no filesystem ou storage.
6. **B3** — Atualiza estado e eventos.

**Resultado:** Código gerado, validado e armazenado.

---

### 🔵 **Fluxo 3 — Execução de AI (Chat / Retrieval / Memory)**

1. **B8 → B15** — Chamada para AIOrchestrator.
2. **B15 → B6/core** — Seleção do provedor LLM via Router.
3. **B15 → B6/memory** — Recupera memórias relevantes.
4. **B15 → B6/knowledge** — Executa RAG híbrido.
5. **B15 → B6/core** — Geração final (LLM).
6. **B15 → B6/memory** — Grava memória episódica/semântica.
7. **B15 → B3** — Eventos de IA registrados no estado.

**Resultado:** Resposta contextual, memória atualizada.

---

### 🔵 **Fluxo 4 — Deploy (K8s / Docker / Serverless / Hybrid)**

1. **B8 → B13** — Scripts de deploy acionados.
2. **B13 → B11** — Tools-deployer (Go) executadas.
3. **B11 → B7/cloud** — Provisionamento e deploy.
4. **B11 → B5** — Versionamento de deploy.
5. **B11 → B3** — Estado atualizado (deploy OK/FAIL).
6. **B14** — Atualização de documentação.

**Resultado:** Deploy completo com versionamento e estado.

---

### 🔵 **Fluxo 5 — Versionamento (Knowledge / Data / Models)**

1. **B15 → B5** — Criação de nova versão.
2. **B5 → B7** — Persistência da nova versão.
3. **B5 → B3** — Registro de eventos de versionamento.
4. **B5 → B6** — Atualiza modelos ou embeddings.
5. **B14** — Documentação automática.

**Resultado:** Nova versão criada, validada, registrada e documentada.

---

### 🔵 **Fluxo 6 — Event Sourcing / Snapshots / State Sync**

1. **B3/store** — Operação de estado (SET/CAS/etc).
2. **B3/events** — Registro no event store.
3. **B3/cache** — Cache sincronizado.
4. **B7/messaging** — Broadcast opcional via NATS.
5. **B3/store** — Snapshots gerados conforme regras.
6. **B3/store** — State Sync entre nós.

**Resultado:** Consistência distribuída confiável.

---

### 🔵 **Fluxo 7 — Segurança (Auth / RBAC / Tokens / Sessions)**

1. **B8 → B9** — Autenticação inicial.
2. **B9 → B7** — Consulta de usuários/repos.
3. **B9 → B9/token** — Geração de JWT.
4. **B9 → B9/session** — Registro de sessão.
5. **B9 → B9/rbac** — Autorização dinâmica.
6. **B3** — Eventos de segurança opcionais.

**Resultado:** Acesso seguro, auditável e baseado em regras.

---

### 🔵 **Fluxo 8 — Migração e Rollback (Knowledge/Data/Models)**

1. **B15 → B5** — Solicitação de migração.
2. **B5 → B7** — Execução da migração.
3. **B5 → B5** — Validação de integridade.
4. **B5 → B3** — Registro do estado e eventos.
5. **B14** — Atualização de documentação.

**Resultado:** Migração segura com rollback disponível.

---

### 🔵 **Fluxo 9 — Scripts Operacionais**

1. **B8/CLI → B13** — Execução de automação.
2. **B13 → B11** — Tool Go executada.
3. **B11 → B2/B7/B10** — Ação específica.
4. **B13 → B14** — Logs e documentação.

**Resultado:** Operação automatizada, repetível e segura.

---

### 🔵 **Fluxo 10 — Documentação Automática**

1. **B15/B2/B5/B7** — Evento significativo.
2. **B14** — Gera/atualiza documentação.
3. **B7** — Persiste artefatos.
4. **B3** — Registro no estado.

**Resultado:** Documentação sempre atualizada.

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

* Regras de diretórios
* Convenções de nomenclatura
* Separação rígida entre blocos
* Responsabilidades de cada camada
* Padrões que o agente CLI deve seguir
* Proibições (ex.: services nunca podem estar no B3)

Esta política é a base do comportamento do sistema.

---

## 7. Árvore Física Oficial

A árvore do MCP-HULK define a estrutura completa do repositório: cmd/, internal/, configs/, scripts/, docs/, templates/, etc. Ela representa a materialização dos blueprints.

É a referência que garante que a organização real do repositório está em conformidade com a arquitetura pretendida.

---

## 8. Tabela Oficial de Blocos (MAPA-GERAL)

| Bloco | Nome             | Função Principal                 |
| ----- | ---------------- | -------------------------------- |
| B1    | Core Platform    | Execução, performance, scheduler |
| B2    | MCP Protocol     | Tools, comunicação, geração      |
| B3    | State Management | Estado distribuído, eventos      |
| B4    | Domain           | Regras de negócio e entidades    |
| B5    | Versioning       | Versionamento e migrações        |
| B6    | AI Layer         | LLM/RAG/memória/fine-tuning      |
| B7    | Infrastructure   | Persistência, cloud, bancos      |
| B8    | Interface Layer  | CLI/API/HTTP                     |
| B9    | Security         | Auth, OAuth, RBAC                |
| B10   | Templates        | Templates oficiais               |
| B11   | Tools            | Ferramentas internas             |
| B12   | Configuration    | Sistema de configuração          |
| B13   | Scripts          | Automação operacional            |
| B14   | Documentation    | Fonte de verdade conceitual      |
| B15   | Services Layer   | Application/use cases            |

---

## 9. Regras, Garantias e Dependências

Nesta seção estão os **princípios funcionais** que definem o comportamento esperado de cada camada (bloco). São regras que os agentes, devs e operadores devem seguir para manter a arquitetura íntegra.

---

### 🧩 B1 — Core Platform

* Nunca contém regra de negócio.
* Fornece serviços de runtime, scheduler, cache, métricas e alertas.
* Pode ser usado por qualquer outro bloco.
* Não depende de nenhum bloco acima.
* Se algo é "núcleo técnico" e reutilizável, pertence aqui.

### 🔗 B2 — MCP Protocol

* É a **porta de entrada MCP**.
* Nunca implementa domínio ou infraestrutura direta.
* Apenas orquestra chamadas para B4, B6, B7, B10, B11 via contratos.
* Define ferramentas, handlers e schemas MCP.

### 🌳 B3 — State Management

* Responsável por **estado, eventos e cache**, nada mais.
* Proibido conter services de aplicação.
* Não acessa UI/API e nem controladores.
* Serve como "fonte de verdade" de estado para todos os blocos.

### 🧠 B4 — Domain Layer

* Contém apenas **regras de negócio puras**.
* Não conhece infraestrutura nem detalhes técnicos.
* Não importa B7, B8, B9, B13.
* Define invariantes, entidades e value objects.

### 📚 B5 — Versioning & Migration

* Controla versões de knowledge, dados e modelos.
* Não implementa lógica de domínio.
* Usa B7 para persistência e B3 para eventos.
* Toda alteração relevante deve passar por aqui.

### 🤖 B6 — AI Layer

* Centraliza tudo de IA: LLM, RAG, memória, fine-tuning.
* Não conhece UI/API diretamente.
* É acionado por B15, B2, B11.
* Nunca grava estado direto fora dos contratos (usa B3/B5/B7).

### ☁️ B7 — Infrastructure Layer

* Implementa acessos concretos (bancos, filas, cloud, storage).
* Nunca contém regra de negócio.
* Implementa contratos definidos em B4/B5/B6/B15.
* É sempre acessado indiretamente via interfaces.

### 🎛️ B8 — Interface Layer

* Expõe CLI, HTTP, gRPC, UI.
* Não contém regra de negócio.
* Chama exclusivamente B15 (Services) e B2 (MCP) para lógica.
* É a borda do sistema com o mundo externo.

### 🛡️ B9 — Security Layer

* Centraliza auth, tokens, sessões, RBAC, encryption.
* Não implementa domínio.
* Pode ser usado por qualquer bloco que precise de segurança.
* Nunca depende de UI/API.

### 🧩 B10 — Templates

* Guarda templates oficiais e nada além disso.
* Não contém lógica de negócio.
* É consultado por B2, B11, B13, B15.

### 🛠️ B11 — Tools

* Implementa ferramentas Go/CLI internas.
* É acionado principalmente por scripts (B13) e MCP (B2).
* Não contém regra de negócio; apenas operacionaliza fluxos.

### 📐 B12 — Configuration

* Centraliza configuração de todos os blocos.
* Nenhum bloco deve ler configurações "cruas" direto do ambiente.
* Toda configuração sensível passa por aqui.

### 📜 B13 — Scripts

* Orquestra automações chamando B11, B2, B7, B14.
* Não implementa regras; apenas encadeia comandos.
* Usa sempre configurações do B12.

### 📖 B14 — Documentation Layer

* Documenta tudo: arquitetura, API, fluxos, decisões.
* Não contém código de negócio.
* Pode ser atualizado automaticamente a partir de eventos.

### 🎯 B15 — Services Layer

* É o **orquestrador oficial do Hulk**.
* Contém use cases, policies, orchestrators e facades.
* Não contém regra de domínio; apenas coordena B4, B2, B3, B6, B7.
* É o ponto padrão de entrada para lógica de aplicação a partir de B8.

---

### Regras Globais

* Cada bloco depende apenas de blocos "abaixo" na pilha.
* É proibido criar dependências cíclicas.
* BLOCO-3 nunca contém services.
* BLOCO-4 nunca importa infraestrutura concreta.
* BLOCO-15 concentra os fluxos de aplicação.
* Modificações estruturais devem respeitar os blueprints e este plano geral.


Boa, essa parte é crítica pra evitar drift de arquitetura.

Eu tentei **criar uma nova seção “10. Responsabilidades e Limites por Bloco” substituindo o título antigo “## 10. Conclusão Geral”** diretamente no documento do plano geral, mas a atualização falhou porque esse título exato **não existe mais** no texto (ele já tinha sido alterado/remoído em atualizações anteriores).

Mesmo assim, vou te resumir aqui, em formato de manual, as **responsabilidades e limites de cada bloco** — você pode colar isso direto no documento onde achar melhor (por exemplo como `## 10. Responsabilidades e Limites por Bloco`):

---

## 10. Responsabilidades e Limites por Bloco

### B1 — Core Platform

**Responsabilidades**

* Motor de execução (workers, scheduler, circuit breaker).
* Cache multi-nível, métricas, alertas, monitoramento.
* Boot da aplicação, wiring básico, health checks.

**Limites**

* Não implementar regra de negócio.
* Não depender de blocos acima.
* Não acessar diretamente bancos, filas ou AI sem passar pelos contratos corretos.

---

### B2 — MCP Protocol

**Responsabilidades**

* Expor tools MCP (`generate`, `validate`, `list`, `describe`, etc.).
* Gerenciar o server MCP (JSON-RPC, stdio, HTTP/SSE).
* Registrar handlers, schemas e capabilities MCP.

**Limites**

* Não persistir dados diretamente.
* Não implementar lógica de domínio.
* Não acessar UI/API diretamente.

---

### B3 — State Management

**Responsabilidades**

* Manter estado distribuído, snapshots e event store.
* Garantir coerência de cache e sincronização entre nós.
* Permitir replay determinístico do estado.

**Limites**

* Não conter services de aplicação.
* Não implementar regras de negócio.
* Não expor endpoints (HTTP/CLI/gRPC).

---

### B4 — Domain Layer

**Responsabilidades**

* Definir entidades, value objects, invariantes.
* Encapsular regras de negócio puras.
* Garantir integridade do domínio (validações, estados válidos).

**Limites**

* Não acessar infraestrutura concreta (bancos, filas, etc.).
* Não conhecer UI/API.
* Não conter lógica de orquestração ou fluxos multi-módulo.

---

### B5 — Versioning & Migration

**Responsabilidades**

* Versionar knowledge, dados, modelos e schemas.
* Fornecer rollback, comparações, migrações seguras.
* Validar integridade pós-migração.

**Limites**

* Não definir regras de negócio.
* Não atuar como store principal (isso é B3/B7).

---

### B6 — AI Layer

**Responsabilidades**

* Abstrair provedores LLM (OpenAI, Gemini, GLM, etc.).
* Gerenciar RAG, memória (episódica, semântica, de trabalho).
* Orquestrar fine-tuning, métricas de IA, roteamento de modelos.

**Limites**

* Não expor UI diretamente.
* Não persistir dados fora dos contratos (usa B3/B5/B7).
* Não implementar regras de negócio.

---

### B7 — Infrastructure Layer

**Responsabilidades**

* Implementar repositórios concretos (Postgres, Mongo, Qdrant, etc.).
* Fornecer clientes de banco, fila, vector DB, graph DB, time series.
* Cuidar de detalhes de cloud, storage, compute.

**Limites**

* Não conter qualquer regra de negócio.
* Não decidir fluxos de aplicação.
* Não falar com UI/API.

---

### B8 — Interface Layer

**Responsabilidades**

* Expor CLI, HTTP, gRPC, UI.
* Traduzir requisições externas em chamadas para B15 (Services) e/ou B2 (MCP).
* Tratar autenticação inicial (em conjunto com B9).

**Limites**

* Não aplicar regras de negócio.
* Não acessar diretamente B7/B3/B6 sem passar por B15/B2.
* Não executar lógica de orquestração complexa.

---

### B9 — Security Layer

**Responsabilidades**

* Autenticação (login, OAuth, tokens).
* Gestão de sessões.
* RBAC, autorização, encryption, secure storage.

**Limites**

* Não implementar lógica de domínio.
* Não decidir fluxos de aplicação (isso é B15).
* Não acoplar em UI específica.

---

### B10 — Templates

**Responsabilidades**

* Manter templates oficiais (MCP, serviços, configs, docs).
* Garantir consistência de placeholders e versões.

**Limites**

* Não conter lógica de aplicação ou de negócio.
* Não executar nada em produção (apenas modelos).

---

### B11 — Tools

**Responsabilidades**

* Ferramentas CLI de geração, validação, deploy, inspeção.
* Auxiliar scripts (B13), MCP (B2) e Services (B15).

**Limites**

* Não embutir regras de negócio.
* Não assumir o papel de orquestração central (isso é B15).

---

### B12 — Configuration

**Responsabilidades**

* Carregar, validar e distribuir configurações (YAML, env, etc.).
* Definir defaults, validações e modos (dev, prod, staging, test).

**Limites**

* Não conter lógica de aplicação ou negócio.
* Não acessar diretamente bases/AI; apenas entregar config.

---

### B13 — Scripts

**Responsabilidades**

* Orquestrar fluxos operacionais via CLI e tools (setup, deploy, geração, manutenção).
* Dar “superpoderes” de automação aos devs e ops.

**Limites**

* Não implementar regras de negócio.
* Não acessar bases críticas sem passar por tools/contratos oficiais.
* Não fazer “gambiarras” fora do padrão de infra.

---

### B14 — Documentation Layer

**Responsabilidades**

* Centralizar documentação técnica/funcional.
* Manter artefatos de referência atualizados (blueprints, auditorias, guias).

**Limites**

* Não conter lógica executável de produção.
* Não definir comportamento do sistema (apenas descrevê-lo).

---

### B15 — Services Layer

**Responsabilidades**

* Implementar use cases, orchestrators, policies e facades.
* Coordenar fluxos entre Domain (B4), State (B3), Infra (B7), AI (B6), Security (B9), MCP (B2).
* Ser o ponto padrão de entrada para lógica de aplicação a partir de B8.

**Limites**

* Não definir regras de negócio (isso é B4).
* Não acessar UI diretamente (isso é B8).
* Não implementar repositórios concretos (isso é B7).

---

Se você quiser, no próximo passo posso:

* Montar uma **árvore de decisão para o agente** do tipo:
  “Quero criar X → em qual bloco isso pertence?”
* Ou transformar isso em uma **checklist de revisão de PR** (“se o arquivo está no B3, verifique que…”).

Boa, isso vai evitar 90% das cagadas do agente. 😄
Vou montar a árvore de decisão em formato **texto→perguntas**, pronto pra plugar no manual ou no prompt do agente.

---

## 🌳 Árvore de decisão — “Em que BLOCO isso mora?”

> **Objetivo:** Dado “o que quero criar/modificar”, o agente decide **em qual BLOCO** trabalhar.

### 1️⃣ Primeira pergunta: isso é contato direto com o mundo externo?

**P1.** “Isso será chamado diretamente por **usuário, CLI, HTTP, gRPC, UI**?”

* **Se SIM →** vai para **B8 – Interface Layer**

  * Exemplos:

    * Comando novo na CLI (`thor <comando>`).
    * Novo endpoint HTTP.
    * Nova rota gRPC.
* **Se NÃO →** vá para P2.

---

### 2️⃣ É regra de negócio ou decisão de domínio?

**P2.** “O que estou modelando é **regra de negócio**, invariantes, entidades, estados válidos?”

* **Se SIM → B4 – Domain Layer**

  * Exemplos:

    * Nova regra para quando um MCP pode ser “deployable”.
    * Nova entidade de domínio (Project, Memory, Dataset).
    * Validações de negócio (ex.: “não pode deletar MCP em produção”).
* **Se NÃO →** vá para P3.

---

### 3️⃣ É orquestração / caso de uso?

**P3.** “Estou descrevendo um **fluxo de aplicação** (use case), coordenando múltiplos blocos?”

* **Se SIM → B15 – Services Layer**

  * Exemplos:

    * `CreateMCPUseCase`.
    * `GenerateAgentUseCase`.
    * `DeployMCPUseCase`.
    * Orchestration `AIOrchestrator`, `StateOrchestrator`.
* **Se NÃO →** vá para P4.

---

### 4️⃣ É acesso a banco, fila, storage ou infraestrutura?

**P4.** “O que estou fazendo é **acesso concreto** a Postgres, Mongo, Redis, NATS, Qdrant, S3…?”

* **Se SIM → B7 – Infrastructure Layer**

  * Exemplos:

    * `postgres_mcp_repository.go`.
    * `qdrant_client.go`.
    * `nats_pubsub.go`.
* **Se NÃO →** vá para P5.

---

### 5️⃣ É estado distribuído / eventos / cache?

**P5.** “Estou lidando com **estado**, **eventos**, **snapshots** ou **cache de estado**?”

* **Se SIM → B3 – State Management**

  * Exemplos:

    * `distributed_store.go`.
    * `event_store.go`, `event_replay.go`.
    * `state_cache.go`, `cache_coherency.go`.
* **Se NÃO →** vá para P6.

---

### 6️⃣ É IA, LLM, RAG, memória cognitiva?

**P6.** “Estou lidando com **modelo de linguagem, RAG, embeddings, memória da IA**?”

* **Se SIM → B6 – AI Layer**

  * Exemplos:

    * Selecionar provedor LLM.
    * Implementar retriever RAG.
    * Gravar/ler memórias episódicas e semânticas.
* **Se NÃO →** vá para P7.

---

### 7️⃣ É segurança?

**P7.** “É sobre **auth, tokens, sessões, RBAC, criptografia**?”

* **Se SIM → B9 – Security Layer**

  * Exemplos:

    * `AuthManager`, `TokenManager`.
    * `RBACManager`, `PolicyEnforcer`.
    * `EncryptionManager`, `KeyManager`.
* **Se NÃO →** vá para P8.

---

### 8️⃣ É template (modelo de geração)?

**P8.** “É um **modelo** usado para gerar código, configs, docs, MCPs?”

* **Se SIM → B10 – Templates**

  * Exemplos:

    * `mcp-hulk-go-premium/` template.
    * Templates de README, docker, k8s, configs.
* **Se NÃO →** vá para P9.

---

### 9️⃣ É ferramenta interna, CLI utilitária, validator, generator?

**P9.** “É uma **ferramenta Go/CLI interna** (gerar, validar, inspecionar, deployar)?”

* **Se SIM → B11 – Tools**

  * Exemplos:

    * `tools-generator`, `tools-validator`, `tools-deployer`.
    * Validadores de estrutura, checadores de conformidade.
* **Se NÃO →** vá para P🔟.

---

### 🔟 É script de automação (shell, ps1, etc.)?

**P10.** “É um **script operacional** (shell, PowerShell, etc.) para automatizar tarefas?”

* **Se SIM → B13 – Scripts**

  * Exemplos:

    * Script de `init`, `restore`, `mass-validate`, `mass-deploy`.
* **Se NÃO →** vá para P1️⃣1.

---

### 1️⃣1️⃣ É configuração (YAML, .env, flags)?

**P11.** “É **configuração** do sistema (YAML, .env, feature flags)?”

* **Se SIM → B12 – Configuration**

  * Exemplos:

    * `config.yaml`.
    * Flags de ambiente.
    * Estruturas de config em Go.
* **Se NÃO →** vá para P1️⃣2.

---

### 1️⃣2️⃣ É documentação?

**P12.** “É **documentação oficial** (blueprint, auditoria, manual, guia)?”

* **Se SIM → B14 – Documentation Layer**

  * Exemplos:

    * `BLOCO-X-BLUEPRINT.md`.
    * `BLOCO-X-AUDITORIA-...md`.
    * Manuais, planos gerais, guias de agentes.
* **Se NÃO →** vá para P1️⃣3.

---

### 1️⃣3️⃣ É núcleo técnico compartilhado (engine, cache, métricas…)?

**P13.** “É um **módulo técnico central** usado por tudo: engine, métricas, cache, scheduler, etc.?”

* **Se SIM → B1 – Core Platform**

  * Exemplos:

    * `execution_engine.go`, `worker_pool.go`.
    * `multi_level_cache.go`.
    * `performance_monitor.go`.
* **Se NÃO →** vá para P1️⃣4.

---

### 1️⃣4️⃣ É protocolo MCP (tools, server, handlers)?

**P14.** “É **tool MCP**, `mcp-server`, `mcp-cli`, coisas ligadas ao protocolo em si?”

* **Se SIM → B2 – MCP Protocol**

  * Exemplos:

    * Tool `generate_mcp`, `validate_mcp`.
    * `mcp-server/main.go`, `mcp-cli/main.go`.
* **Se NÃO →** revisar a decisão.

---

## 🧠 Versão curtinha pro agente (pode colar direto no prompt)

> **Regra base:**
>
> * Regra de negócio → **B4**
> * Caso de uso/orquestração → **B15**
> * Endpoint/CLI/UI → **B8**
> * Banco/fila/storage → **B7**
> * Estado/eventos/cache → **B3**
> * IA/RAG/memória → **B6**
> * Segurança → **B9**
> * Templates → **B10**
> * Ferramentas Go/CLI → **B11**
> * Scripts shell → **B13**
> * Configuração → **B12**
> * Documentação → **B14**
> * Núcleo técnico (engine/cache/metrics) → **B1**
> * Protocolo MCP (tools/handlers/server) → **B2**

Se você quiser, no próximo passo eu posso:

* Transformar isso em um **pseudo-diagrama ASCII** (fluxograma mesmo), ou
* Escrever a **seção “Instruções para Agentes”** no PLANO GERAL v1, já formatada como manual que você pode colar no seed do agente.
