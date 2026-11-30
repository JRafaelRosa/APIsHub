# APIHub — Centralizador e Mascarador de Rotas de API

## Tema e Escopo
O **APIHub** é um gateway centralizador destinado a desenvolvedores e equipes de software que consomem múltiplas APIs externas dispersas. O sistema resolve a fragmentação de endpoints ao catalogar serviços externos (com descrição, finalidade e URL original) e expô-los sob rotas internas unificadas e mascaradas (ex.: `/apihub/pagamento/pix` e `/apihub/clima/regiao`). Não entram no escopo desta versão: cobrança/monetização de chamadas, balanceamento de carga multi-região e emissão de certificados SSL customizados.

## Linguagem e Stack
- **Linguagem:** Go (Golang 1.22+) — escolhida pela baixa latência de I/O, concorrência nativa via goroutines e suporte nativo robusto a proxy reverso HTTP (`net/http/httputil`).

## Equipe

| Nome Completo | GitHub       | O que cobre bem | Papel | Justificativa da Escolha |
|:--------------|:-------------| :--- | :--- | :--- |
| João Rafael   | @JRafaelRosa | Programar, negociar | Arquiteto Técnico | Possui experiência prévia com desenvolvimento backend e definição de arquiteturas de serviços de rede. |
| Lucas Schemberger  | @schembergerLs | Negociar, documentar | Product Owner | Tem facilidade em traduzir necessidades de uso em requisitos claros e priorizar entregas de valor. |
| Vitor Hertal  | @UEPGVHI     | Programar, testar | Scrum Master | Organiza o fluxo de tarefas do time, acompanha impedimentos e garante a disciplina de testes e prazos. |
| Gabriel Moro     | @GabrielAntonioMoro    | Testar, documentar | Desenvolvedor / QA | Perfil analítico focado na escrita de casos de teste automatizados e manutenção da documentação técnica. |


## Definição de Pronto
Para que qualquer história ou tarefa seja considerada concluída e integrada à branch principal (`Main`), ela deve cumprir todos os itens abaixo:
1. O código compila sem erros ou warnings em ambiente Go padrão (`go build ./...`).
2. Todos os testes automatizados (unidade e integração) passam (`go test -race ./...`).
3. A análise estática e formatação de código passam sem alertas no CI (`gofmt` e `go vet ./...`).
4. Todos os critérios de aceitação definidos na história foram verificados e atendidos.
5. O Pull Request foi revisado e aprovado manualmente por pelo menos um integrante humano diferente do autor.
6. A estrutura do código respeita rigorosamente a separação de camadas definida no `ADR-001`.
7. Qualquer uso de agente de IA na tarefa foi registrado no arquivo `docs/registro-ia.md`.

## Como Executar e Testar o APIsHub

### Pré-requisitos

Use Go 1.26.2 ou superior, conforme o `go.mod`. O servidor usa apenas a
biblioteca padrão de Go. Os exemplos HTTP usam `curl` e o detector de corrida
dos testes requer CGO e um compilador C compatível.

### Compilar e executar

Na raiz do repositório, compile e execute o binário com a interface web embutida.

**Linux e macOS**

```bash
go build -o apishub ./cmd/api
./apishub
```

**Windows PowerShell**

```powershell
go build -o apishub.exe ./cmd/api
.\apishub.exe
```

Acesse <http://localhost:8080/> para consultar o catálogo, cadastrar rotas,
editar a URL original e remover rotas. A porta padrão é `8080` e pode ser
alterada pela variável `PORT`. O catálogo é armazenado em memória e é
reiniciado quando o servidor é encerrado.

### Testes automatizados e análise estática

```bash
go test ./...
go test -race -v ./...
go vet ./...
```

### Exemplos com curl

Deixe o servidor rodando e execute os comandos abaixo em outro terminal,
na ordem indicada. No PowerShell, use `curl.exe` no lugar de `curl`.

1. Cadastre a rota `exemplo` com `POST /api/catalogo` (HTTP `201`).
   A versão atual registra o cadastro em `/api/catalogo`. As operações de
   edição e remoção usam `/api/rotas/{slug}`.

   ```bash
   echo '{"nome":"Exemplo","descricao":"Destino de teste","slug":"exemplo","url_original":"https://example.com"}' | curl -i -X POST http://localhost:8080/api/catalogo -H "Content-Type: application/json" --data-binary "@-"
   ```

2. Liste o catálogo e confira o campo `url_mascarada` (HTTP `200`).

   ```bash
   curl -i http://localhost:8080/api/catalogo
   ```

3. Consulte o destino pela rota mascarada. A resposta depende da
   disponibilidade do destino externo.

   ```bash
   curl -i http://localhost:8080/apihub/exemplo
   ```

4. Altere o destino mantendo o slug `exemplo` (HTTP `200`).

   ```bash
   echo '{"url_original":"https://example.org"}' | curl -i -X PUT http://localhost:8080/api/rotas/exemplo -H "Content-Type: application/json" --data-binary "@-"
   ```

   Repita a chamada a `/apihub/exemplo` para acessar o novo destino.

5. Remova a rota (HTTP `204`) e confira que a URL mascarada passa a retornar
   HTTP `404`.

   ```bash
   curl -i -X DELETE http://localhost:8080/api/rotas/exemplo
   curl -i http://localhost:8080/apihub/exemplo
   ```

O uso de IA na entrega está documentado no [registro de IA](docs/registro-ia.md).
