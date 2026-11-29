# Relatório de Code Smells

## Escopo da auditoria

Foram inspecionados os pacotes de `internal/` (`domain`, `handler`, `proxy`,
`repository` e `service`) quanto a código duplicado, métodos extensos e
acoplamento entre camadas.

## Achados e ações

- **Duplicação de respostas HTTP:** a serialização JSON e o formato dos erros
  eram responsabilidades repetidas nos handlers. A camada `internal/handler`
  centraliza essa lógica em `writeJSON` e `writeError`, em
  `internal/handler/response.go`; os handlers de rotas e de saúde reutilizam
  esses helpers.
- **Métodos extensos:** não foi identificado método de domínio ou persistência
  excessivamente longo. O registro de rotas HTTP concentra mais lógica por
  organizar diferentes operações; a validação de domínio permanece no serviço
  e na entidade, e a codificação da resposta está isolada nos helpers.
- **Acoplamento:** o handler depende da interface `service.RouteService`, e o
  proxy também consulta o serviço, sem acesso direto ao mapa do repositório.
  O repositório implementa a interface de persistência e não depende dos
  handlers ou do proxy. Não foi encontrada violação do fluxo definido no
  ADR-001.

## Validação

A reutilização de `writeJSON` e `writeError` foi verificada nos fluxos HTTP.
A suíte completa, incluindo os testes concorrentes do repositório, foi
validada com `go test -race ./...`.
