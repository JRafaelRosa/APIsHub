# ADR-001: Arquitetura em Camadas e Proxy Reverso

## Status
Aceito

## Contexto
O APIHub centraliza o acesso a APIs externas por slugs mascarados. O desenho precisa permitir testar HTTP e regras de negócio sem internet, manter o fluxo de dependências compreensível e registrar alterações de catálogo sem misturar histórico com as rotas ativas. O código entregue também incorpora uma interface HTML no executável.

## Decisão
Adotar camadas com contratos explícitos e dependências injetadas:

1. **`handler`:** endpoints REST, health check e interface HTML; a página usa `embed`.
2. **`service`:** `RouteReader` expõe as consultas requeridas pelo proxy; `RouteService` compõe `RouteReader` e coordena CRUD, regras e auditoria.
3. **`repository`:** `RouteRepository` e `AuditRepository` abstraem armazenamento. As implementações atuais são `MemoryRouteRepository` e `InMemoryAuditRepository`.
4. **`domain`:** `APIRoute` e `AuditLog` representam catálogo e eventos de auditoria.
5. **`proxy`:** `ReverseProxyAdapter` encapsula `net/http/httputil.ReverseProxy`, timeout e sanitização de respostas.

O catálogo e o histórico são armazenados apenas em memória, com `sync.RWMutex`. A busca de rota por slug percorre linearmente o catálogo ativo (**O(n)**). O `RouteService` serializa mutações; se a gravação de auditoria falha depois de uma alteração, tenta desfazer a mutação e reporta também eventual falha dessa compensação. Não há transação durável nem persistência em arquivo/banco.

### Requisitos Não Funcionais

- **RNF-01:** medir o p95 do fluxo proxy sob 100 chamadas concorrentes e manter o overhead definido pela especificação. A busca linear pode limitar a escala em catálogos grandes; não se presume O(1).
- **RNF-02:** o proxy aplica timeout padrão de 5 segundos, substituível por configuração no construtor.
- **RNF-03:** a página é embutida no binário e a compilação sem CGO é validada pelo CI.
- **RNF-04:** o repositório de auditoria usa sincronização concorrente e é testado com 1.000 registros.

### Padrão Proxy

`ReverseProxyAdapter` localiza um slug ativo, encaminha método, path, query e body à URL original e devolve status/body. Headers de infraestrutura são removidos e um `Location` absoluto é tornado relativo, evitando revelar host externo. Respostas de erro de rede são normalizadas para `502` ou `504`.

## Consequências

- **Positivas:** handlers e serviços são testáveis isoladamente; os repositórios podem ser substituídos; `httptest` permite testes sem serviços externos reais; histórico e catálogo têm responsabilidades separadas.
- **Negativas e riscos assumidos:** estado e auditoria se perdem no reinício; busca por slug é O(n); a sincronização e o lock do serviço podem limitar throughput de escritas; compensação não equivale a transação durável se o próprio repositório falhar durante rollback.
- **Mitigações atuais:** `sync.RWMutex`, testes concorrentes e `-race`, tentativa de rollback em falha de auditoria, timeout de proxy e CI com build `CGO_ENABLED=0`.
