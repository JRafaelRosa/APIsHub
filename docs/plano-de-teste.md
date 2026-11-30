# Plano de Teste — APIHub

## 1. Escopo e níveis

O plano cobre as histórias **H01 a H09**, os requisitos **RF-01 a RF-07** e os requisitos não funcionais **RNF-01 a RNF-04**. A suíte automatizada usa testes unitários, HTTP com `httptest`, servidores externos simulados e testes concorrentes. A aprovação de concorrência deve incluir `go test -race ./...`.

- **Unidade:** regras de domínio, serviços e repositórios em `*_test.go`.
- **Componente/integração:** handlers e proxy com `httptest.NewRecorder`/`httptest.NewServer`; sem depender de APIs públicas.
- **Concorrência/desempenho:** 100 chamadas simultâneas ao proxy e consulta do histórico com 1.000 eventos.
- **Portabilidade:** workflow CI confere `gofmt`, `go vet ./...`, `go test -race -v ./...` e `CGO_ENABLED=0 go build ./cmd/api`.
- **Aceitação manual complementar:** conferir UI no navegador, mensagens apresentadas e operação completa de ponta a ponta.

## 2. Procedimento e resultados

Executar na raiz do repositório:

```sh
gofmt -w .
go vet ./...
go test -v ./...
go test -race -v ./...
CGO_ENABLED=0 go build ./cmd/api
```

Para cada execução, registrar **ID da história/requisito, comando/caso, resultado esperado/obtido, status, data e responsável** no PR ou relatório de validação. Os limites de tempo são verificados em ambiente local/CI; resultados de benchmark devem registrar também plataforma e carga.

## 3. Critérios de aceitação por história

| História | Cenários e resultados esperados | Testes/código relacionados |
| :--- | :--- | :--- |
| **H01 — Cadastro de rota mascarada** | Payload válido em `POST /api/rotas` retorna `201` e item no catálogo; nome/slug/URL inválidos retornam `400`; slug repetido retorna `409`; cadastro bem-sucedido gera evento de auditoria com operador e timestamp UTC; falha de auditoria reverte o cadastro. | `internal/handler/route_handler_test.go`, `internal/service/route_service_test.go`, `internal/domain/route_test.go`, `internal/repository/route_repository_test.go` |
| **H02 — Proxy reverso mascarado** | Encaminhar método, body, query e subpath; preservar status/body; enviar `Host` do destino; não revelar host externo em `Location`; slug ausente/inativo retorna `404`. Sob 100 requisições simultâneas, validar p95 ≤ 15 ms no ambiente de referência. | `internal/proxy/reverse_proxy_test.go` |
| **H03 — Catálogo de APIs** | `GET /api/catalogo` retorna `200` e os campos de cada rota ativa; catálogo vazio retorna array `[]`; após remoção, rota não aparece no catálogo. | `internal/handler/route_handler_test.go`, `internal/repository/route_repository_test.go` |
| **H04 — Interface web** | `GET /` serve HTML incorporado; formulário permite cadastrar e atualizar a visualização; histórico pode ser consultado/filtrado; erro de cadastro é apresentado sem quebrar a página. | `internal/handler/web_handler_test.go`, `internal/handler/web/index.html` (aceitação visual complementar) |
| **H05 — Timeout e falha externa** | Conexão recusada retorna `502` JSON; destino além do limite retorna `504` JSON; o timeout padrão do construtor é 5 s e timeout explícito pode ser menor para teste. | `internal/proxy/reverse_proxy_test.go` |
| **H06 — Remoção/desativação** | `DELETE /api/rotas/{slug}` bem-sucedido retorna `204`; slug inexistente retorna `404`; remoção gera auditoria e chamadas posteriores pelo proxy retornam `404`; falha na auditoria restaura a rota. | `internal/handler/route_handler_test.go`, `internal/service/route_service_test.go`, `internal/repository/route_repository_test.go`, `internal/proxy/reverse_proxy_test.go` |
| **H07 — Logs estruturados** | Requisições produzem log estruturado com método, status e duração; latência/status observados devem corresponder à resposta HTTP, incluindo erros. | `internal/handler/logging_middleware_test.go` |
| **H08 — Edição de URL** | `PUT /api/rotas/{slug}` atualiza destino e mantém slug; URL inválida retorna `400`, rota inexistente `404`; sucesso gera evento com URL anterior → nova; falha de auditoria restaura a URL. | `internal/handler/route_handler_test.go`, `internal/service/route_service_test.go`, `internal/repository/route_repository_test.go` |
| **H09 — Registro e consulta do histórico** | Criar/editar/excluir geram eventos com quem/quando/o quê; `GET /api/historico` ordena do mais recente para o mais antigo; filtro `?slug=` inclui histórico mesmo após exclusão; falhas `400`, `404` e `409` não geram eventos; consulta de 1.000 registros fica abaixo de 200 ms. | `internal/service/route_service_test.go`, `internal/repository/audit_repository_test.go`, `internal/handler/route_handler_test.go`, `internal/handler/web_handler_test.go` |

## 4. Cobertura dos requisitos funcionais

| Requisito | Critérios testáveis | Evidência automatizada |
| :--- | :--- | :--- |
| **RF-01 — Cadastro** | `201` e persistência lógica; entradas malformadas `400`; slug duplicado `409`; trilha de auditoria em criação válida. | `route_handler_test.go`, `route_service_test.go`, `route_repository_test.go` |
| **RF-02 — Catálogo** | `200`, JSON com APIs ativas e resposta `[]` quando vazio. | `route_handler_test.go`, `route_repository_test.go` |
| **RF-03 — Proxy/mascaramento** | Repasse de método/path/query/body e status; ocultação do destino em headers, inclusive `Location`; slug desconhecido `404`. | `reverse_proxy_test.go` |
| **RF-04 — Edição e remoção** | Edição preserva slug; exclusão remove do catálogo/proxy; inexistente `404`; auditoria e compensação em falha. | `route_handler_test.go`, `route_service_test.go`, `route_repository_test.go`, `reverse_proxy_test.go` |
| **RF-05 — Indisponibilidade externa** | Conexão recusada `502`; timeout `504`; corpo JSON de erro padronizado. | `reverse_proxy_test.go` |
| **RF-06 — Registro de alterações** | Eventos de criação, edição e exclusão com autor, data UTC e detalhes; operações rejeitadas não criam evento; falha de escrita no audit repository não deixa mutação aplicada quando rollback tem sucesso. | `route_service_test.go`, `audit_repository_test.go`, `route_handler_test.go` |
| **RF-07 — Consulta do histórico** | `200`, ordenação decrescente, filtro slug e array vazio, incluindo rotas removidas. | `route_handler_test.go`, `audit_repository_test.go`, `web_handler_test.go` |

## 5. Cobertura dos requisitos não funcionais

| Requisito | Verificação e aprovação | Evidência |
| :--- | :--- | :--- |
| **RNF-01 — Baixa latência** | Executar 100 chamadas concorrentes ao proxy com um `RoundTripper` de resposta imediata e aprovar se p95 ≤ 15 ms no ambiente de referência. O transporte simulado exclui latência de rede/API externa e mede o overhead interno de resolução, preparação e resposta do proxy. | `TestReverseProxyCemRequisicoesConcorrentesLatenciaRNF01` em `internal/proxy/reverse_proxy_test.go`; `go test -race ./...` |
| **RNF-02 — Timeout** | Verificar timeout padrão de 5 s; com destino controladamente lento e override curto, confirmar `504`; destino recusado confirma `502`. Na validação do limite padrão, o cancelamento deve ocorrer até 5,1 s. | `TestReverseProxyTimeoutPadraoCincoSegundos`, `TestReverseProxyTimeout` e `TestReverseProxyFalhaConexao` em `reverse_proxy_test.go` |
| **RNF-03 — Portabilidade/binário único** | CI deve compilar com `CGO_ENABLED=0`; iniciar o binário e validar `/health`; confirmar que a página HTML é servida embutida sem arquivo externo. | `.github/workflows/ci.yml`, `internal/handler/web_handler_test.go`, `internal/handler/web_handler.go` |
| **RNF-04 — Desempenho/concorrência do histórico** | Popular 1.000 eventos, consultar e validar resposta em menos de 200 ms; concorrência executada com o race detector. | `TestInMemoryAuditRepositoryConsultaMilRegistrosAbaixoDe200ms`, `TestInMemoryAuditRepositoryConcorrenciaFiltroEOrdenacao` em `internal/repository/audit_repository_test.go` |

## 6. Erros HTTP obrigatórios

- **400 Bad Request:** payload inválido ou campos/URL inválidos no cadastro/edição.
- **404 Not Found:** slug de proxy, edição ou remoção inexistente.
- **409 Conflict:** slug duplicado no cadastro.
- **502 Bad Gateway:** falha de conexão com a API externa.
- **504 Gateway Timeout:** API externa excede o timeout.

Cada caso deve validar status e, onde aplicável, corpo JSON padronizado. Erros administrativos não podem criar evento de alteração no histórico.

## 7. TDD e manutenção

O proxy (H02) é adequado a TDD porque reescrita de URL, headers e erros é verificável com `httptest`. A interface visual (H04) exige validação manual de usabilidade além dos testes do handler. Em toda alteração, atualizar a matriz de rastreabilidade quando mudarem requisitos, arquivos ou casos de teste; executar pelo menos `gofmt`, `go vet` e `go test`, e manter o CI com race detector e build sem CGO.
