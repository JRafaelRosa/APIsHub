# Especificação de Requisitos — APIHub

## Requisitos Funcionais (RF)

- **RF-01 — Cadastro de API Externa:** O sistema deve permitir registrar uma nova API informando nome, descrição de finalidade, rota mascarada (slug único, ex.: `/pagamento/pix`) e URL de destino original.
    - *Critério de aceitação:* Ao enviar um payload válido com slug inédito e URL bem-formada, o sistema persiste o registro e retorna status HTTP `201 Created` com os dados salvos.

- **RF-02 — Listagem e Catálogo de APIs:** O sistema deve listar todas as APIs cadastradas, exibindo nome, descrição, URL original e a URL mascarada completa exposta pelo APIHub.
    - *Critério de aceitação:* Uma requisição `GET /api/catalogo` retorna HTTP `200 OK` com a lista JSON contendo todos os campos obrigatórios de cada API ativa.

- **RF-03 — Roteamento e Mascaramento de Requisições (Proxy):** Ao receber uma requisição em `/apihub/{slug}` (e sub-rotas), o sistema deve encaminhar o método HTTP, query params e corpo da requisição para a URL original correspondente e devolver a resposta ao cliente sem expor a URL original nos headers de resposta.
    - *Critério de aceitação:* Uma chamada `GET /apihub/clima/regiao?uf=PR` retorna exatamente o status code e o payload da API original cadastrada, omitindo o domínio original dos cabeçalhos devolvidos ao cliente.

- **RF-04 — Edição e Remoção de Rotas:** O sistema deve permitir atualizar a URL de destino ou descrição de uma API cadastrada, bem como desativar/remover um mapeamento existente.
    - *Critério de aceitação:* Após remover ou desativar uma rota, chamadas subsequentes para `/apihub/{slug}` devem retornar imediatamente HTTP `404 Not Found`.

- **RF-05 — Tratamento de Indisponibilidade da API Externa:** Caso a API original demore a responder ou esteja fora do ar, o sistema deve interceptar o erro de rede e retornar uma resposta padronizada ao cliente.
    - *Critério de aceitação:* Se o servidor de destino recusar conexão ou exceder o timeout, o APIHub retorna HTTP `502 Bad Gateway` ou `504 Gateway Timeout` em formato JSON padronizado.

## Requisitos Não Funcionais (RNF)

- **RNF-01 — Baixa Latência de Repasse (Mensurável):** O overhead de processamento interno do APIHub (tempo entre receber a requisição e despachar ao destino, somado ao retorno) não deve ultrapassar **15 ms** no percentil 95 (p95) sob carga de 100 requisições simultâneas locais.
    - *Critério de aceitação:* Teste de benchmark/carga local demonstrando p95 de overhead interno ≤ 15 ms.

- **RNF-02 — Timeout de Segurança:** Nenhuma requisição encaminhada a uma API externa pode bloquear recursos do servidor indefinidamente, devendo respeitar um timeout máximo configurável de **5 segundos**.
    - *Critério de aceitação:* Requisições a um mock server com atraso superior a 5s são abortadas pelo gateway em até 5,1s com retorno `504 Gateway Timeout`.

- **RNF-03 — Portabilidade e Execução:** O sistema deve compilar em um único binário estático em Go, sem dependências externas de runtime além do sistema operacional.
    - *Critério de aceitação:* Execução bem-sucedida de `CGO_ENABLED=0 go build` gerando binário funcional.
- ---

## Requisitos Adicionados pela Mudança de Escopo (Exercício B02E05 — 27/11/2026)

### RF-06 — Registro Automático de Histórico de Alterações
- **Descrição:** O sistema deve registrar automaticamente um evento de auditoria imutável sempre que uma rota de API for criada, editada ou excluída, armazenando o identificador do autor (`quem`), a data/hora em UTC (`quando`), o tipo de operação (`CRIACAO`, `EDICAO` ou `EXCLUSAO`) e o resumo do que foi alterado (`o que mudou`).
- **Critérios de Aceitação:**
  1. **Criação:** Ao executar `POST /api/rotas` com sucesso (`201 Created`), o sistema grava um registro com operação `CRIACAO`, o valor do cabeçalho `X-Operador` (ou `"sistema"` caso omitido), timestamp UTC e os dados iniciais (`nome`, `slug`, `url_original`).
  2. **Edição:** Ao executar `PUT /api/rotas/{slug}` com sucesso (`200 OK`), o sistema grava um registro com operação `EDICAO`, autor, timestamp UTC e a transição explícita `url_anterior -> url_nova`.
  3. **Exclusão:** Ao executar `DELETE /api/rotas/{slug}` com sucesso (`204 No Content`), o sistema grava um registro com operação `EXCLUSAO`, autor, timestamp UTC e o `slug` removido, mantendo o registro no histórico mesmo após a rota sair do catálogo ativo.
  4. **Falhas não geram histórico:** Requisições rejeitadas (`400 Bad Request`, `404 Not Found`, `409 Conflict`) não devem gerar registros de alteração.

### RF-07 — Consulta de Histórico de Alterações
- **Descrição:** O sistema deve disponibilizar consulta ao histórico de alterações por meio da API REST (`GET /api/historico`) e da interface web, permitindo visualizar todas as operações ou filtrar pelo `slug` de uma rota específica.
- **Critérios de Aceitação:**
  1. `GET /api/historico` retorna status `200 OK` e um array JSON ordenado do registro mais recente para o mais antigo contendo `id`, `slug`, `operacao`, `quem`, `quando` (ISO-8601 UTC) e `detalhes`.
  2. `GET /api/historico?slug={slug}` filtra e retorna apenas os eventos referentes ao `slug` informado (incluindo eventos de rotas já excluídas).
  3. Quando não houver registros correspondentes, retorna `200 OK` com lista vazia `[]`.

### RNF-04 — Desempenho e Isolamento de Concorrência do Histórico
- **Descrição:** O armazenamento e a consulta do histórico em memória devem ser seguros para acesso concorrente e não degradar a latência do proxy reverso.
- **Critério de Aceitação Verificável:** A consulta `GET /api/historico` deve responder em **até 200 ms** com **1.000 registros** armazenados em memória, executando sem condições de corrida sob `go test -race ./...`.