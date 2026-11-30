# ADR-000: Escolha da Linguagem Go

## Status
Aceito

## Contexto

O APIHub é um gateway HTTP que encaminha chamadas para APIs externas, mantém um catálogo de rotas e precisa ser simples de testar e distribuir. São relevantes a latência de I/O, a concorrência para várias conexões simultâneas, os recursos nativos de proxy HTTP e a portabilidade do artefato executável. A versão adotada no módulo é Go 1.26.2; os argumentos desta decisão aplicam-se à família Go 1.22 ou superior.

## Decisão

Adotar **Go** para implementar o serviço. A biblioteca padrão fornece `net/http` para servidor e cliente HTTP e `net/http/httputil.ReverseProxy` para encaminhamento e reescrita de requisições/respostas. Goroutines leves e o modelo de concorrência integrado permitem atender conexões simultâneas sem criar uma thread do sistema operacional por requisição. `embed` incorpora recursos estáticos, como a interface HTML, no executável. O build `CGO_ENABLED=0` permite produzir um binário Go sem dependência do runtime CGO, sujeito às bibliotecas e ao sistema operacional de destino.

## Alternativas consideradas

| Critério | Go 1.22+ (escolhido) | Node.js | Java |
| :--- | :--- | :--- | :--- |
| **Latência de I/O** | `net/http` é baseado em I/O concorrente e suporta keep-alive e pooling. É adequado para um proxy I/O-bound; a latência final também depende do destino, rede e configuração. | O event loop e I/O assíncrono são eficientes para workloads I/O-bound, mas operações bloqueantes exigem cuidado para não bloquear o loop. | I/O tradicional pode ocupar threads por conexão; I/O assíncrono e, em versões recentes, virtual threads oferecem opções competitivas. O runtime e a configuração precisam ser empacotados. |
| **Concorrência** | Goroutines e canais são recursos nativos, de baixo custo relativo, apropriados para muitas requisições simultâneas. | Concorrência por event loop, callbacks/promises e pool para algumas tarefas; modelo amplamente usado, mas com estilo diferente e atenção a tarefas bloqueantes. | Threads tradicionais, executors e opções modernas como virtual threads; ecossistema maduro, com maior configuração de runtime. |
| **Proxy HTTP** | `net/http/httputil.ReverseProxy` pertence à biblioteca padrão e permite customizar destino, resposta e erros sem dependência de proxy de terceiros. | Requer implementar o encaminhamento com módulos HTTP ou adotar uma biblioteca de proxy; ecossistema extenso. | Há bibliotecas e servidores HTTP maduros, mas um proxy reverso customizado normalmente adiciona dependências e configuração. |
| **Artefato e recursos embutidos** | Compilador gera um executável nativo; `embed` incorpora HTML/estáticos e `CGO_ENABLED=0` possibilita um binário sem runtime CGO para o alvo. | Distribuição normalmente inclui o runtime Node.js e dependências do projeto, salvo empacotamento adicional. Recursos também podem ser empacotados. | Distribuição tradicional depende de JVM/runtime; imagens nativas existem, mas exigem ferramenta e processo extras. Recursos podem ser incluídos no JAR. |

Não se presume que uma linguagem tenha latência universalmente menor: a decisão prioriza a biblioteca padrão de proxy, o modelo de concorrência e a distribuição direta, mantendo desempenho mensurável por testes.

## Consequências assumidas

- **Positivas:** servidor e proxy HTTP sem dependência externa obrigatória; concorrência idiomática; teste com `httptest`; interface embutida; build verificável sem CGO.
- **Negativas:** a equipe precisa conhecer idiomatismos de Go e gerir explicitamente erros e sincronização; goroutines continuam sujeitas a limites de recursos e cancelamento; a implementação atual mantém estado apenas em memória.
- **Limites:** `CGO_ENABLED=0` não significa que o binário seja universal entre sistemas/arquiteturas; deve ser compilado para cada alvo. Também não substitui testes de desempenho nem torna o armazenamento persistente.
