# Features do NM 2.0

O mapa do produto e a ordem de construção. Cada feature ganha a sua spec em `docs/specs/` antes do código.
Origem: a análise do nm-connect de 21/10/2026 (o que criar, o que pegar só as regras e o que largar),
ajustada em 22/10/2026 com o Instagram dentro do MVP.
Coluna "Estado" conferida com a `main` em 18/11/2026 (rotas, migrations, módulos e telas; testes não rodados nesta conferência).

**Princípio (Thiago, 23/10/2026):** o CRM elimina todo trabalho manual de atendimento, follow-up e informações
(`.claude/rules/produto.md`). A ordem abaixo ainda separa a IA na fase 2: rever com o Thiago.

## MVP

| # | Feature | O que o usuário vê | Spec | Estado |
|---|---|---|---|---|
| 1 | Receber mensagens (WhatsApp e Instagram) | A mensagem do cliente chega ao sistema, sem perda, duplicata ou vazamento | [001](../specs/001-webhook-meta.md) | Pronto (WhatsApp e Instagram, com o tempo real da caixa) |
| 2 | Caixa de entrada | Lista de conversas, chat e ficha do cliente, em tempo real | [003](../specs/003-caixa-de-entrada.md) | Pronto |
| 3 | Enviar mensagens | Texto, áudio, imagem e PDF; tiquinhos; bloqueio com a janela de 24 h fechada | — | Pronto |
| 4 | Atribuição | Assumir e transferir; abas Minhas, Não atribuídas e Todas | — | Pronto (abas Fila, Minhas, Automático e Todas) |
| 5 | Contatos | Lista, busca e ficha com etiquetas e histórico | — | Parcial: ficha no painel do contato; falta a lista com busca |
| 13 | **Captação de leads** (o foco do produto, Thiago 23/10) | Lead do site, do anúncio da Meta ou de outro sistema aparece na caixa, entra no funil e a IA chama no WhatsApp | [011](../specs/011-captacao-de-leads.md) | Pronto |
| 6 | Funil kanban | Novo → Qualificado → Reunião → Fechado ou Perdido (motivo obrigatório) | — | Parcial: kanban de 5 etapas; falta Perdido com motivo obrigatório |
| 7 | Templates da Meta | Criar, acompanhar a aprovação e enviar fora da janela | — | Pronto |
| 8 | Respostas rápidas | `/documentos` vira o texto pronto | — | Não feito (sem spec) |
| 9 | Notas internas | Comentário no chat que o cliente não vê | — | Pronto |
| 10 | Opt-out | "Pare de me mandar" respeitado, pela intenção e não pela palavra | — | Pronto |
| 11 | Usuários e permissões | Admin e atendente; cada escritório só vê o seu | [002](../specs/002-login-e-sessao.md) | Pronto |
| 12 | Relatório básico | Tempo da primeira resposta, conversas por atendente, leads por etapa | — | Parcial: só a 1ª resposta média e mediana dos agentes; falta conversas por atendente e leads por etapa |

**Pegar as regras do nm-connect** (não o código): receber (1), enviar (3) e opt-out (10). É onde está o conhecimento
que custou bug: 9º dígito, status fora de ordem, timeout que não reenvia, "parar a dor" bloqueando paciente.

## Fase 2: a IA e a automação

Agente de IA que responde, faz a triagem, move o lead e passa para o humano (decisão 007); transcrição de áudio;
resumo da conversa; follow-up ("sem resposta há X horas → template Y"); distribuição automática;
consulta de processos para advocacia (DataJud).

## Depois, se um cliente pedir

Tarefas, agenda (Google), automações, LGPD (exportar e apagar), marca própria por escritório.

## Fora

| Feature | Por quê |
|---|---|
| Campanha em massa | Cara na Meta, arrisca o número, e a OAB restringe |
| Prospecção ativa (abordagem fria, lista comprada) | A OAB proíbe a captação **ativa**; o lead que chega sozinho (site, anúncio, indicação) é captação passiva e é o foco do produto (feature 13) |
| Telefonia, QR code (WAHA), tradução, extensões | Fora do produto; só a API oficial e só português |
