# Análise de Impacto — Histórico de Alterações (Exercício B02E05)

## A1. Solicitação de Mudança

- **Texto da mudança:** "Histórico de alterações (igual para todos os grupos). Toda criação, edição ou exclusão registra quem, quando e o que mudou, e o histórico pode ser consultado."
- **Data da solicitação:** 27/11/2026
- **Tipo da mudança (Sommerville, 2019, p. 235):** **Aperfeiçoamento do sistema** (*System enhancement*).
- **Justificativa:** A mudança adiciona uma nova funcionalidade de auditoria e rastreabilidade operacional (registro e consulta de eventos de ciclo de vida das rotas) que não fazia parte do escopo inicial nem corrige defeito ou adapta plataforma.

---

## A2. Análise de Impacto pela Rastreabilidade

### Matriz de Requisitos Afetados e Novos

| RF/RNF | O que muda | Testes afetados | Componentes / arquivos | Novo? |
| :--- | :--- | :--- | :--- | :--- |
| **RF-01** *(Cadastro de rota)* | Criação passa a registrar evento `CRIACAO` com autor (`quem`), timestamp UTC (`quando`) e snapshot inicial (`o que mudou`). | `internal/service/route_service_test.go`, `internal/handler/route_handler_test.go` | `internal/domain/audit_log.go`, `internal/service/route_service.go`, `internal/handler/route_handler.go` | Não |
| **RF-04** *(Edição e remoção de rota)* | Atualização de URL (`PUT`) e exclusão (`DELETE`) passam a registrar eventos `EDICAO` (URL anterior → nova URL) e `EXCLUSAO` com autor e timestamp. | `internal/service/route_service_test.go`, `internal/handler/route_handler_test.go` | `internal/service/route_service.go`, `internal/handler/route_handler.go`, `internal/repository/audit_repository.go` | Não |
| **RNF-03** *(Interface Web)* | Tela web passa a exibir aba/modal de consulta do histórico de alterações e enviar o identificador do operador (`X-Operador`). | `internal/handler/web_handler_test.go` | `internal/handler/web/index.html`, `internal/handler/web_handler.go` | Não |
| **RF-06** *(Registro automático de auditoria)* | Captura centralizada de criação, edição e exclusão de rotas em memória thread-safe. | `internal/service/audit_service_test.go`, `internal/repository/audit_repository_test.go` | `internal/domain/audit_log.go`, `internal/repository/audit_repository.go`, `internal/service/route_service.go` | **Sim** |
| **RF-07** *(Consulta de histórico)* | Novo endpoint `GET /api/historico` (com filtro opcional por `slug`) retornando lista cronológica de alterações. | `internal/handler/route_handler_test.go` | `internal/handler/route_handler.go`, `cmd/api/main.go` | **Sim** |
| **RNF-04** *(Desempenho da consulta de histórico)* | Consulta do histórico deve responder em até 200 ms com 1.000 registros em memória sem bloquear o proxy reverso. | `internal/repository/audit_repository_test.go` | `internal/repository/audit_repository.go` | **Sim** |

### O que NÃO muda (e por quê)
- **RF-02 e RF-05 (Proxy Reverso e Timeouts — `internal/proxy/reverse_proxy.go`, `reverse_proxy_test.go`):** O encaminhamento de requisições em `/apishub/{slug}` apenas lê rotas ativas (`BuscarPorSlug`); não realiza mutações de estado, portanto não sofre impacto funcional nem de latência no caminho crítico do proxy.
- **RF-03 (Listagem de Catálogo — `GET /api/catalogo`):** Continua retornando apenas as rotas ativas cadastradas, sem misturar registros históricos de rotas já excluídas.
- **RNF-01 (Logs de Acesso HTTP — `internal/handler/logging_middleware.go`):** O middleware de telemetria HTTP via `log/slog` registra tráfego de rede (método, status, latência), distinto do log de domínio de alterações de cadastro.
- **Health Check (`internal/handler/health_handler.go`):** Endpoint de disponibilidade permanece inalterado.

### Métrica de Rastreabilidade (Pressman & Maxim, 2021, Seção 17.4.2, Tabela 17.1)
- **Total de requisitos avaliados (existentes + novos):** 10 (`RF-01` a `RF-07` e `RNF-01` a `RNF-04`, excetuando `RNF-02` coberto junto ao proxy).
- **Requisitos rastreados até código e teste automatizado:** 10 de 10 (**100%**).
- **Requisitos não rastreados:** 0 (nenhum requisito ficou órfão sem arquivo de implementação ou caso de teste mapeado).

---

## A5. Estimativa e Encaixe no Sprint 2

- **Estimativa de esforço:** **5 Story Points** (equivalente a **~4 horas** de desenvolvimento e testes), distribuídos em:
    - Modelo de domínio e repositório em memória thread-safe (`AuditLog` + `sync.RWMutex`): 1,5h
    - Integração centralizada no `RouteService` + endpoint `GET /api/historico` + header `X-Operador`: 1,5h
    - Atualização da interface web (`index.html`) e testes unitários/integração (`go test -race ./...`): 1,0h
- **Impacto no Backlog do Sprint 2 (Decisão do Product Owner — Lucas Schemberger `@schembergerLs`):**
    - Como as histórias planejadas da Sprint 2 (`H04`, `H06`, `H07`, `H08`) já foram concluídas e integradas na branch `Main`, **nenhuma história funcional foi removida ou adiada**.
    - **Entra no backlog (Incremento de Fechamento):** História **H09 — Auditoria e Consulta de Histórico de Rotas** (`RF-06`, `RF-07`, `RNF-04`), priorizada imediatamente para entrega até **03/12 às 12h00**.
- **Uso de créditos de agente de IA:**
    - **Este exercício (análise de impacto, spec e ADR):** **0 créditos** (elaborado integralmente pela equipe sem uso de agente).
    - **Implementação futura da H09 (até 03/12):** Reservado **1 interação (~15k–20k tokens)** para o desenvolvedor responsável implementar `AuditRepository`, `GET /api/historico` e os testes automatizados seguindo o ADR-002.