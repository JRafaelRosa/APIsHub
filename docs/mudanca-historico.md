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
| **RF-04** *(Edição e remoção de rota)* | Atualização de URL (`PUT`) e exclusão (`DELETE`) passam a registrar eventos `EDICAO` (URL anterior → nova URL) e `EXCLUSAO` com autor e timestamp. Falha de auditoria tenta compensar a mutação. | `internal/service/route_service_test.go`, `internal/handler/route_handler_test.go` | `internal/service/route_service.go`, `internal/handler/route_handler.go`, `internal/repository/audit_repository.go` | Não |
| **RNF-03** *(Portabilidade/binário único)* | O sistema compila sem CGO em um binário que incorpora os recursos da interface via `embed`; não é um requisito de interface web. | `internal/handler/web_handler_test.go`, CI (`CGO_ENABLED=0 go build ./cmd/api`) | `.github/workflows/ci.yml`, `internal/handler/web_handler.go`, `internal/handler/web/index.html` | Não |
| **RF-06** *(Registro automático de auditoria)* | Captura centralizada de criação, edição e exclusão de rotas em memória thread-safe. | `internal/service/route_service_test.go`, `internal/repository/audit_repository_test.go` | `internal/domain/audit_log.go`, `internal/repository/audit_repository.go`, `internal/service/route_service.go` | **Sim** |
| **RF-07** *(Consulta de histórico)* | Endpoint `GET /api/historico` (com filtro opcional por `slug`) retorna lista cronológica; a interface web consulta/filtra o histórico e envia `X-Operador` ao realizar alterações. | `internal/handler/route_handler_test.go`, `internal/handler/web_handler_test.go` | `internal/handler/route_handler.go`, `internal/handler/web_handler.go`, `internal/handler/web/index.html`, `cmd/api/main.go` | **Sim** |
| **RNF-04** *(Desempenho da consulta de histórico)* | Consulta do histórico deve responder em até 200 ms com 1.000 registros em memória sem bloquear o proxy reverso. | `internal/repository/audit_repository_test.go` | `internal/repository/audit_repository.go` | **Sim** |

### O que NÃO muda (e por quê)
- **RF-03 e RF-05 (Proxy Reverso e tratamento de falhas — `internal/proxy/reverse_proxy.go`, `reverse_proxy_test.go`):** O encaminhamento em `/apihub/{slug}` consulta rotas ativas via `service.RouteReader.ObterPorSlug` e não altera o catálogo. A mudança de auditoria não altera o contrato do proxy; o teste de regressão também verifica ocultação do host externo no header `Location`.
- **RF-02 (Listagem de Catálogo — `GET /api/catalogo`):** Continua retornando apenas rotas ativas, sem misturar registros históricos de rotas excluídas.
- **RNF-01 (Baixa latência):** A auditoria é executada no caminho de mutações administrativas, não em cada requisição de proxy; os testes de concorrência medem o p95 do proxy.
- **RNF-03 (Portabilidade/binário único):** A interface web não corresponde a este requisito. RNF-03 é validado pelo `embed` dos arquivos estáticos e pelo build `CGO_ENABLED=0`.
- **Health Check (`internal/handler/health_handler.go`):** Endpoint de disponibilidade permanece inalterado.

### Matriz consolidada de rastreabilidade ponta a ponta

| Requisito | Implementação | Testes automatizados |
| :--- | :--- | :--- |
| **RF-01 — Cadastro** | `internal/domain/route.go`, `internal/service/route_service.go`, `internal/repository/route_repository.go`, `internal/handler/route_handler.go` | `internal/domain/route_test.go`, `internal/service/route_service_test.go`, `internal/repository/route_repository_test.go`, `internal/handler/route_handler_test.go` |
| **RF-02 — Catálogo** | `internal/handler/route_handler.go`, `internal/service/route_service.go`, `internal/repository/route_repository.go` | `internal/handler/route_handler_test.go`, `internal/repository/route_repository_test.go` |
| **RF-03 — Proxy/mascaramento** | `internal/proxy/reverse_proxy.go`, `internal/service/route_service.go` | `internal/proxy/reverse_proxy_test.go` |
| **RF-04 — Edição e remoção** | `internal/handler/route_handler.go`, `internal/service/route_service.go`, `internal/repository/route_repository.go` | `internal/handler/route_handler_test.go`, `internal/service/route_service_test.go`, `internal/repository/route_repository_test.go` |
| **RF-05 — Falha/timeout externo** | `internal/proxy/reverse_proxy.go` | `internal/proxy/reverse_proxy_test.go` |
| **RF-06 — Registro de auditoria** | `internal/domain/audit_log.go`, `internal/repository/audit_repository.go`, `internal/service/route_service.go` | `internal/service/route_service_test.go`, `internal/repository/audit_repository_test.go` |
| **RF-07 — Consulta do histórico** | `internal/handler/route_handler.go`, `internal/service/route_service.go`, `internal/repository/audit_repository.go`, `internal/handler/web/index.html` | `internal/handler/route_handler_test.go`, `internal/handler/web_handler_test.go`, `internal/repository/audit_repository_test.go` |
| **RNF-01 — Latência do proxy** | `internal/proxy/reverse_proxy.go`, `internal/handler/logging_middleware.go` | `TestReverseProxyCemRequisicoesConcorrentesLatenciaRNF01` em `internal/proxy/reverse_proxy_test.go` |
| **RNF-02 — Timeout máximo configurável (5 s padrão)** | `internal/proxy/reverse_proxy.go` | `TestReverseProxyTimeoutPadraoCincoSegundos`, `TestReverseProxyTimeout` em `internal/proxy/reverse_proxy_test.go` |
| **RNF-03 — Portabilidade/binário único** | `.github/workflows/ci.yml`, `internal/handler/web_handler.go` (`embed`) | `internal/handler/web_handler_test.go`; etapa CI `CGO_ENABLED=0 go build ./cmd/api` |
| **RNF-04 — Consulta de histórico** | `internal/repository/audit_repository.go` | `internal/repository/audit_repository_test.go` (concorrência e 1.000 registros < 200 ms) |

**Métrica:** 11 requisitos (7 funcionais + 4 não funcionais) com implementação e teste/validação mapeados. Os testes cobrem a regressão funcional; os critérios de desempenho devem ser interpretados no ambiente em que a suíte for executada.

---

## A5. Estimativa e Encaixe no Sprint 2

- **Estimativa de esforço:** **5 Story Points** (equivalente a **~4 horas** de desenvolvimento e testes), distribuídos em:
    - Modelo de domínio e repositório em memória thread-safe (`AuditLog` + `sync.RWMutex`): 1,5h
    - Integração centralizada no `RouteService` + endpoint `GET /api/historico` + header `X-Operador`: 1,5h
    - Atualização da interface web (`index.html`) e testes unitários/integração (`go test -race ./...`): 1,0h
- **Impacto no Backlog do Sprint 2 (Decisão do Product Owner — Lucas Schemberger `@schembergerLs`):**
    - As histórias planejadas (`H04`, `H06`, `H07`, `H08`) foram concluídas; a mudança adicionou H09 sem remover nem adiar outra história.
    - **H09 — Registro Centralizado e Consulta de Histórico de Alterações** (`RF-06`, `RF-07`, `RNF-04`) está **Concluída**, com implementação e testes registrados no backlog.
- **Uso de créditos de agente de IA:**
    - **Este exercício (análise de impacto, spec e ADR):** **0 créditos** (elaborado integralmente pela equipe sem uso de agente).
    - **Implementação da H09:** `docs/registro-ia.md` registra **1 sessão (~18k tokens)** como estimativa aproximada; não é medição de cobrança. A implementação está concluída.
