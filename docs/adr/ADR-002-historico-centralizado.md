# ADR-002: Registro Centralizado de Histórico de Alterações na Camada de Serviço

- **Status:** Aceito (27/11/2026)

## Contexto
A solicitação de mudança (Exercício B02E05) exige que toda criação, edição ou exclusão de rotas no APIsHub registre quem realizou a ação, quando ocorreu e o que mudou, permitindo consulta posterior. A equipe avaliou duas abordagens arquiteturais para capturar essas mutações:
1. **Abordagem Espalhada:** Cada handler HTTP (`POST`, `PUT`, `DELETE` em `internal/handler`) ou cada método do repositório (`internal/repository`) monta e grava manualmente seu próprio registro de histórico.
2. **Abordagem Centralizada:** A camada de domínio/serviço (`internal/service/route_service.go`) atua como ponto único de entrada para todas as operações de escrita (`Cadastrar`, `AtualizarURL`, `Remover`) e invoca um componente dedicado (`AuditRepository`) imediatamente após cada mutação bem-sucedida.

## Decisão
Adotar a **abordagem centralizada na camada de serviço (`RouteService`)** delegando a persistência em memória para um componente isolado (`AuditRepository` protegido por `sync.RWMutex`), enquanto os handlers HTTP apenas extraem o identificador do operador do cabeçalho HTTP `X-Operador` e o repassam via `context.Context` ou parâmetro de chamada.

## RNF Determinante
- **RNF-04 (Desempenho e Isolamento de Concorrência) e Manutenibilidade (ADR-001):** Centralizar o registro no `RouteService` garante que qualquer futura interface (CLI, gRPC ou novo endpoint REST) herde automaticamente a auditoria sem duplicar código nem criar bloqueios aninhados (*deadlocks*) entre o mutex de rotas e o mutex de histórico.

## Consequências
- **Positivas:** Elimina duplicação de lógica de auditoria nos handlers, impede esquecimento de registro em novos fluxos de escrita e facilita testes unitários isolados no `RouteService`.
- **Custo assumido:** Aumenta o acoplamento direto do `RouteService` (que passa a depender da interface `AuditRepository` além de `RouteRepository`) e exige propagação explícita da identidade do operador (`quem`) da camada HTTP até a camada de serviço em todas as assinaturas de métodos de escrita.