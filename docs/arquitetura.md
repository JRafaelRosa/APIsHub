# Arquitetura do Sistema — APIHub

## Diagrama de Blocos

```mermaid
flowchart LR
    Cliente["Cliente HTTP / Browser"]

    subgraph APIHub ["Aplicação Go - APIHub"]
        Handler["handler<br/>REST, UI HTML via embed"]
        RouteService["service.RouteService<br/>CRUD + auditoria"]
        RouteReader["service.RouteReader<br/>consultas do proxy"]
        RouteRepo["repository.RouteRepository"]
        MemoryRouteRepo["MemoryRouteRepository<br/>map + sync.RWMutex"]
        AuditRepo["repository.AuditRepository"]
        MemoryAuditRepo["InMemoryAuditRepository<br/>[]domain.AuditLog + sync.RWMutex"]
        AuditLog["domain.AuditLog"]
        Proxy["ReverseProxyAdapter<br/>net/http/httputil + sanitização"]

        Handler --> RouteService
        Handler --> Proxy
        RouteService -. implementa .-> RouteReader
        Proxy --> RouteReader
        RouteService --> RouteRepo
        RouteRepo -. implementada por .-> MemoryRouteRepo
        RouteService --> AuditRepo
        AuditRepo -. implementada por .-> MemoryAuditRepo
        MemoryAuditRepo --> AuditLog
    end

    Cliente -- "REST / UI /apihub/{slug}" --> Handler
    Proxy -- "requisição encaminhada" --> Externa["API externa"]
    Externa -- "resposta" --> Proxy
    Handler -- "resposta mascarada" --> Cliente
```

## Componentes e responsabilidades reais

- **`cmd/api`** monta `MemoryRouteRepository`, `InMemoryAuditRepository`, `service.RouteService`, o proxy e os handlers HTTP.
- **`internal/handler`** expõe `/api/rotas`, `/api/catalogo`, `/api/historico`, `/health` e a interface HTML. A página está incorporada ao binário por `embed`.
- **`internal/service`** declara `RouteReader` (consultas usadas pelo proxy) e `RouteService` (consultas, cadastro, edição, remoção e histórico), coordenando os repositórios e a auditoria.
- **`internal/repository`** declara `RouteRepository` e `AuditRepository`; suas implementações atuais são `MemoryRouteRepository` e `InMemoryAuditRepository`.
- **`internal/domain`** contém `domain.APIRoute` e `domain.AuditLog`.
- **`internal/proxy`** usa `net/http/httputil.ReverseProxy` para encaminhar chamadas, impor timeout e sanitizar headers de resposta, inclusive `Location` absoluto.

## Armazenamento, busca e concorrência

O catálogo e o histórico são **armazenados somente em memória**: as rotas ficam em um `map[string]*domain.APIRoute` indexado por ID e o histórico em uma fatia de `domain.AuditLog`. Os dois repositórios protegem leitura e escrita com `sync.RWMutex`; o `RouteService` serializa operações mutáveis para manter a sequência mutação/auditoria coordenada. A busca de rota por slug percorre linearmente o catálogo ativo, portanto custa **O(n)**, não O(1). A exclusão remove a rota do catálogo ativo; o evento correspondente permanece no histórico.

Uma falha ao registrar auditoria após a mutação provoca tentativa de compensação (reverter cadastro, edição ou remoção); falhas de compensação também são devolvidas ao chamador. Como não há persistência externa, reiniciar o processo perde tanto o catálogo quanto o histórico.

## Fluxos principais

1. **Catálogo e administração:** `Handler → RouteService → RouteRepository` (e, após alterações bem-sucedidas, `AuditRepository`).
2. **Proxy:** `Handler → ReverseProxyAdapter → RouteReader/RouteService → RouteRepository → API externa`. O proxy só resolve rotas ativas; o destino não é exposto em headers absolutos `Location` retornados ao cliente.
3. **Consulta de histórico:** `Handler → RouteService.ListarHistorico → AuditRepository`, opcionalmente filtrando pelo slug.
