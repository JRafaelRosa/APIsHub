# Registro de uso de IA

Para as entregas anteriores, a coluna **Data** indica a data do commit ou do
merge de referência. O histórico serve de evidência da implementação. Quando
o consumo da sessão não estava disponível, ficou registrado como **Não informado**.

| Data | Tarefa / História | O que foi pedido | Resultado e Justificativa | Consumo Aproximado | Integrante |
| --- | --- | --- | --- | --- | --- |
| 18/11/2026 | ARQ-01 | Organizar o projeto Go em camadas e configurar a integração contínua. | Estrutura base e CI no commit `86398fb`. A divisão organiza as responsabilidades de cada pacote. | Não informado | @JRafaelRosa |
| 18/11/2026 | H01 + H03 | Implementar o cadastro de rotas e a listagem do catálogo. | Cadastro e catálogo no commit `1ae9460`. A listagem permite consultar as rotas registradas e seus endereços. | Não informado | @JRafaelRosa |
| 25/11/2026 | H02 + H05 | Encaminhar requisições pelo proxy reverso e tratar falhas externas e timeout. | Proxy e tratamento de falhas na consolidação da Sprint 1 (`54fb85b`). O timeout limita a espera pelo destino. | Não informado | @JRafaelRosa |
| 26/11/2026 | H06 + H07 + H08 | Implementar remoção, edição de URL, logs estruturados e centralizar respostas JSON. | Entrega integrada no PR #2 (`ca0998e`). A edição preserva o slug, os logs mostram status e duração, e os helpers concentram a escrita de respostas. | Não informado | @UEPGVHI |
| 29/11/2026 | H04 + QA + auditoria de code smells | Entregar interface web, ampliar testes e documentar a auditoria de código. | Entrega integrada no PR #3 (`4d80a94`). A interface facilita o gerenciamento de rotas e a auditoria registra a refatoração. | Não informado | @GabrielAntonioMoro |
| 29/11/2026 | DOC-01 + governança final | Usar o Codex para completar o manual, conferir os endpoints com o código e consolidar o registro de IA. | README atualizado com comandos para os dois ambientes, testes e exemplos HTTP. Este registro associa as entregas aos seus responsáveis e às referências disponíveis. | 1 sessão no Codex, sem medição de tokens | @schembergerLs |
