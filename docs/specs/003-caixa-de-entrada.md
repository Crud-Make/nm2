# 003 — Caixa de entrada

- **Status:** aprovada pelo Thiago em 23/10/2026 ("vamos iniciar a tela", sobre a proposta da caixa como tela de acompanhar a IA)

## Definição do dono

Respostas do Thiago, com as palavras dele (23/10/2026). O que ele não definiu segue o padrão proposto.

- **Quem usa:** a equipe do escritório (atendente e dono veem a mesma tela). Padrão proposto.
- **Por quê:** "o CRM elimina todo trabalho manual de atendimento, follow-up e informações" (`.claude/rules/produto.md`).
  A tela não é para responder na mão: é para **acompanhar o que a IA faz e entrar só quando ela pedir**.
- **A ideia:** "a primeira tela, a caixa de entrada, aonde veremos as conversas, usando a tela pra Zap e Insta, o template normal de conversas".
- **O que a pessoa vê:** lista única de WhatsApp e Instagram à esquerda (ícone do canal, quem cuida: **IA** ou
  **humano**), conversa aberta à direita no formato normal de chat, com as respostas da IA marcadas e o botão
  **Assumir**. Aba **"Precisa de você"** primeiro: só as conversas que a IA passou ao humano, com o motivo numa linha.

- **Menu (23/10/2026):** "vamos criar um menu hambúrguer com sigla Caixa de entrada". Por ora só esse item; as próximas telas entram nele.
- **Dados (23/10/2026):** só dados reais da API oficial da Meta ("já pegue os dados da API oficial configurada"); nada de conversa inventada.

- **Cores (23/10/2026):** "quando tiver no Zap tenha as cores do Zap, quando tiver no Insta as cores do Insta".
  Desenho aprovado em 23/10 ("pode aplicar na tela"): a tela inteira, em fundo claro, assume as cores do canal da conversa aberta; textos "Atendimento automático" no lugar de "IA".

- **Perfil e tema (23/10/2026):** "ali na parte Escritório Demo já vamos botar a bolinha de perfil e acrescentar o dark mode geral". Padrão proposto: bolinha com as iniciais abre um menu com nome, escritório, tema (Claro, Escuro, Sistema) e Sair.

## Entregas (em partes)

- **Parte A (esta):** login (spec 002, padrão proposto), lista com abas "Precisa de você" e "Todas", filtro por canal,
  conversa aberta, marcar como lida, assumir e devolver à IA. Atualiza ao reabrir ou pelo intervalo de 15 s.
- **Parte B:** tempo real pelo SSE (cenários 16 a 23).
- **Parte C (spec própria):** a IA respondendo, passando ao humano (padrão proposto: quando o cliente pede, quando
  não sabe responder, negociação de valor), follow-up antes da janela fechar e ficha preenchida pela conversa.

## IA ou humano (parte A)

24. **Quem cuida.** Toda conversa nova nasce com `atendimento = ia`. A linha e o cabeçalho mostram "IA" ou o nome
    de quem assumiu.
25. **Precisa de você.** **Quando** a aba é `?aba=precisa`, **então** só aparecem conversas com `atendimento = aguardando_humano`,
    com o `motivo` em uma linha, a mais antiga primeiro (quem espera há mais tempo).
26. **Assumir.** **Quando** o atendente clica em Assumir, **então** `atendimento = humano` e `assumida_por` = ele;
    se outro já assumiu, `409` com o nome de quem assumiu, e a tela mostra.
27. **Devolver à IA.** **Quando** quem assumiu clica em Devolver, **então** `atendimento = ia`, `assumida_por` e `motivo` vazios.
28. **Sem selo de IA.** Nenhum selo ou rótulo "IA" na lista nem no balão (Thiago, 23/10: "o selo da IA não pode
    aparecer"). Mensagem do humano mostra o nome de quem enviou; a linha só tem selo quando alguém da equipe assumiu.

Feature 2 do MVP. O atendente vê as conversas do escritório, abre uma, lê o histórico e enxerga a mensagem nova
chegar sem recarregar a tela. Depende da 001 (mensagens entrando) e da 002 (sessão e tenant).

## Problema

As mensagens já entram (001), mas ninguém as vê. Sem caixa de entrada o cliente do escritório fica sem resposta,
e o tempo da primeira resposta é a métrica que o escritório sente. No nm-connect, a lista lenta e a tela que
"não atualizava" foram reclamação constante: consulta agregando `mensagens` a cada abertura e polling.

## Comportamento esperado

**Lista de conversas**

1. **Ordem.** **Dado** conversas com mensagens em horários diferentes, **quando** o atendente abre a caixa,
   **então** vê primeiro a de `ultima_mensagem_em` mais recente; empate desempata por `id`, sempre igual.
2. **O que cada linha mostra.** Nome do contato (ou "Cliente do WhatsApp/Instagram" sem nome), canal, prévia,
   horário da última mensagem e o número de não lidas (some quando é zero).
3. **Cursor.** **Quando** pede a próxima página com o `cursor` recebido, **então** vêm as 30 seguintes, sem repetir
   nem pular, **mesmo que** uma conversa nova tenha chegado entre as duas páginas.
4. **Filtro por canal.** **Quando** a URL tem `?canal=instagram`, **então** só aparecem conversas do Instagram; o
   filtro sobrevive a recarregar a página e a copiar o link.
5. **Só não lidas.** **Quando** a URL tem `?naoLidas=1`, **então** só aparecem conversas com não lidas.
6. **Filtro inválido.** **Quando** a URL traz `canal=sms` ou cursor adulterado, **então** a API responde `400` e a
   tela volta à lista sem filtro, com aviso.
7. **Vazio.** **Dado** um escritório sem conversas, **então** a tela mostra o estado vazio, não erro.
8. **Sem N+1.** **Quando** a lista tem 30 conversas, **então** a requisição faz no máximo 3 queries (sessão,
   conversas, contatos), conferido pelo span do OpenTelemetry no teste.

**Abrir a conversa**

9. **Cabeçalho.** **Quando** abre a conversa, **então** vê nome, canal e identificador do contato (telefone no
   WhatsApp; no Instagram, só o nome, porque o IGSID não diz nada a ninguém).
10. **Mensagens paginadas.** **Então** vêm as 50 mais recentes pela ordem do `enviada_em` (timestamp da Meta);
    rolar para cima pede `?antes=<cursor>` e traz as 50 anteriores, sem repetir.
11. **Tipos.** Texto aparece como texto; mídia, "não suportada", "apagada pelo cliente", e "mídia temporária"
    aparecem como rótulos (os tipos gravados pela 001); a reação aparece sobre a mensagem de destino. Tipo desconhecido vira "mensagem não suportada", sem quebrar a tela.
12. **Outro tenant.** **Quando** o atendente do A pede a conversa ou as mensagens de uma conversa do B, **então** `404`.

**Marcar como lida**

13. **Zera.** **Quando** a tela abre a conversa e chama `POST /v1/conversas/{id}/lida` com `vistaAte` igual ao
    `enviada_em` da última mensagem mostrada, **então** `nao_lidas` vira 0 e as outras telas do escritório
    recebem `conversa.lida.v1`.
14. **Chegou outra no meio.** **Quando** uma mensagem nova chegou depois do `vistaAte`, **então** não zera e responde
    `200` com as não lidas atuais; a tela, que recebe a mensagem pelo SSE, chama de novo.
15. **Repetida.** Marcar como lida duas vezes dá o mesmo resultado e um aviso só.

**Tempo real**

16. **Mensagem nova.** **Dado** a caixa aberta, **quando** a 001 grava uma mensagem, **então** em até 1 segundo o
    aviso sai no SSE e a tela relê pela API: a conversa sobe para o topo com a prévia e as não lidas novas, e, se ela
    estiver aberta, a mensagem aparece no fim. Conferido no teste do hub (aviso no Postgres de verdade) e no teste do
    front (aviso invalida lista, contadores e conversa); o 1 segundo de ponta a ponta em produção fica para quando a
    API tiver OpenTelemetry (ver "Como medir").
17. **Isolamento.** **Então** telas de outro escritório não recebem nada.
18. **Uma conexão por tela.** A aba abre um só `GET /v1/eventos`, compartilhado por lista e conversa.
19. **Reconexão.** **Quando** a conexão cai, **então** o navegador reconecta sozinho no intervalo do campo `retry`
    (sorteado entre 2 e 8 segundos pelo servidor) e, ao voltar, a tela relê lista e conversa por REST.
20. **Aviso perdido.** **Quando** um aviso se perde, **então** o estado certo aparece na próxima reconexão ou
    recarga. O REST é a verdade; o SSE só antecipa.
21. **Sessão revogada.** **Quando** a sessão da tela é revogada ou vence, **então** o servidor fecha o stream em até
    60 segundos e a reconexão recebe `401`, levando ao login.
22. **Tela lenta.** **Quando** uma tela não consome os avisos e enche o buffer (64 avisos), **então** o servidor fecha
    só a conexão dela; ela reconecta e relê. As outras telas não atrasam.
23. **Limite.** **Quando** um usuário passa de 10 conexões SSE abertas, **então** a 11ª recebe `429`.

## Fora do escopo

- Abas **Minhas** e **Não atribuídas** e a transferência entre atendentes (feature 4). Aqui só "Precisa de você" e "Todas".
- Enviar mensagem e confirmação de leitura para o cliente (feature 3). Marcar como lida aqui é só interno.
- Busca por nome ou texto e ficha completa com etiquetas (feature 5). Notas internas (feature 9).
- Download e exibição da mídia: só o rótulo; o download vem com a feature 3.
- `Last-Event-ID` e replay de avisos: a tela relê por REST (decisão 001).

## Dados

Reaproveita `conversas`, `mensagens` (dono `conversa`) e `contatos` (dono `contato`).

Colunas novas em `conversas` (parte A): `atendimento text not null default 'ia'` (check `ia | aguardando_humano | humano`),
`motivo text` (por que a IA passou), `aguardando_desde timestamptz`, `assumida_por uuid` (FK de `usuarios`, mesmo tenant).
Índice parcial `(tenant_id, aguardando_desde, id) WHERE atendimento = 'aguardando_humano'` para a aba "Precisa de você".
Assumir é update condicional (`WHERE atendimento <> 'humano' OR assumida_por = $usuario`), sem corrida entre dois atendentes.

| Mudança | Por quê |
|---|---|
| Índice `idx_conversas_tenant_id_ultima_mensagem_em_id` em `(tenant_id, ultima_mensagem_em DESC, id DESC)` | Cursor estável com desempate por `id`; o atual não tem o `id` |
| Índice parcial `idx_conversas_tenant_id_nao_lidas` em `(tenant_id, ultima_mensagem_em DESC, id DESC) WHERE nao_lidas > 0` | Filtro "só não lidas" sem varrer as lidas |
| Índice `idx_mensagens_tenant_id_conversa_id_enviada_em_id` em `(tenant_id, conversa_id, enviada_em DESC, id DESC)` | Cursor do histórico com desempate |
| Apagar os dois índices antigos | **Deploy seguinte**, depois de conferir no `EXPLAIN` que ninguém os usa (expandir e contrair, decisão 003) |

- Sem índice por `canal`: são dois valores; filtrar dentro do índice por tenant basta. Conferir no `EXPLAIN` com carga.
- Índices com `CREATE INDEX CONCURRENTLY` e `lock_timeout` curto (decisão 003).
- **Cursor:** `(ultima_mensagem_em, id)` da última linha, em base64url, opaco para a tela. Consulta por
  comparação de tupla: `WHERE tenant_id = $1 AND (ultima_mensagem_em, id) < ($2, $3) ORDER BY ... LIMIT 31`
  (o 31º diz se há próxima página). Nunca `OFFSET`.
- **Nome do contato sem quebrar o dono da tabela:** o módulo `conversa` lista as conversas; a rota chama uma vez
  `contatos.Resumos(ctx, tenantID, ids)` (`WHERE tenant_id = $1 AND id = ANY($2)`). Duas queries, nunca uma por linha.
- **Lida, por update condicional:** `UPDATE conversas SET nao_lidas = 0 WHERE tenant_id = $1 AND id = $2 AND
  ultima_mensagem_em <= $3 AND nao_lidas > 0 RETURNING id`. Sem linha: devolve o estado atual (cenários 14 e 15).
  O `NOTIFY` vai na mesma transação.
- `previa`, `nao_lidas` e `ultima_mensagem_em` já são mantidos pela 001 na transação da mensagem (decisão 003).

## Tempo real (como a 001 decidiu)

```
transação do dado (001, envio, nota, lida) ──▶ NOTIFY conversas '{tenantId, conversaId, tipo}'
hub (plataforma): 1 conexão dedicada com LISTEN no canal `conversas`; sem leitura no banco
   └─ entrega {tipo, conversaId} só às telas do tenantId ──▶ cada tela relê pela API
```

- **O aviso leva só ids; o REST é a verdade** (acertado com o código pelo Thiago em 25/10/2026: "pode acertar a spec
  003 do tempo real"). Cada evento SSE é `{tipo, conversaId}`, validado com zod na tela; ao receber, a tela invalida
  a lista, os contadores e a conversa e relê pela API. Nada de texto de cliente no `NOTIFY` (limite de tamanho e dado
  pessoal) nem no stream.
- Tipos que saem hoje: `mensagem.criada.v1`, `mensagem.atualizada.v1` (`back/internal/conversa/aviso.go`),
  `mensagem.enviada.v1` (`enviar.go`), `nota.criada.v1` (`notas.go`) e `conversa.lida.v1` (`lida.go`). Tipo
  desconhecido também só relê, então tipo novo não quebra a tela.
- Custo aceito: cada aviso vira uma leitura REST por tela aberta (lista e conversa), dentro do rate limit da
  sessão. Se medir pesado, a mensagem completa no evento (`setQueryData`) volta como decisão nova.
- Comentário `: ping` a cada 25 segundos, para proxy não derrubar a conexão ociosa; o mesmo tique confere a sessão (cenário 21).
- O `WriteTimeout` do servidor não vale para esta rota; o prazo é por escrita, com `http.ResponseController`.

## API

| Rota | `x-auth` | `x-papel` | `x-tenant` | `x-limites` | `x-externos` | `x-agente` |
|---|---|---|---|---|---|---|
| `GET /v1/conversas?aba=&canal=&naoLidas=&cursor=&limite=` | `sessao` | `atendente` | `sessao` | 120/min por sessão; `limite` até 100 (padrão 30) | — | ferramenta `listar_conversas`, `executar`, sem evento |
| `GET /v1/conversas/{id}` | `sessao` | `atendente` | `sessao` | 240/min por sessão | — | ferramenta `ver_conversa`, `executar`, sem evento |
| `GET /v1/conversas/{id}/mensagens?antes=&limite=` | `sessao` | `atendente` | `sessao` | 240/min por sessão; `limite` até 100 (padrão 50) | — | ferramenta `ler_mensagens`, `executar`, sem evento |
| `POST /v1/conversas/{id}/lida` | `sessao` | `atendente` | `sessao` | 240/min por sessão; corpo 1 KB | — | `nao`: "não lida" é o sinal para o humano; o agente marcar esconderia a mensagem da equipe |
| `POST /v1/conversas/{id}/assumir` | `sessao` | `atendente` | `sessao` | 60/min por sessão; corpo 0 | — | `nao`: assumir é o humano tirando a conversa do agente |
| `POST /v1/conversas/{id}/devolver` | `sessao` | `atendente` | `sessao` | 60/min por sessão; corpo 0 | — | `nao`: devolver é decisão humana; o agente passa ao humano pela parte C |
| `GET /v1/eventos` (SSE) | `sessao` | `atendente` | `sessao` | 30 aberturas/min por sessão; 10 conexões por usuário; buffer de 64 avisos | — | `nao`: agentes escutam os eventos pela fila River (decisão 001), não pelo stream da tela |

- **Por que leitura é `executar`:** ler não muda estado, então `sugerir` ou `com-aprovacao` não teriam o que
  segurar. A trava é a mesma do atendente: sessão, tenant, papel e rate limit (decisão 007). São as ferramentas
  que o agente da fase 2 usa para ler o contexto antes de responder.
- Erros em Problem Details; `400` para filtro ou cursor inválido; `404` para conversa de outro tenant.

## Riscos

| Risco | Defesa |
|---|---|
| Lista lenta com muitas conversas | Cursor + índice com `tenant_id` na frente; sem `COUNT(*)` total; meta de p95 abaixo |
| Vazar conversa entre escritórios pelo SSE | O hub só entrega o aviso às telas do `tenantId` dele; o aviso não tem texto, e a releitura passa pela sessão e pelo tenant; teste com pgtestdb (cenário 17) |
| Deploy derrubar todas as telas e virar rajada | `retry` sorteado entre 2 e 8 segundos |
| Tela lenta segurar o hub | Buffer por tela; cheio, fecha só ela (cenário 22) |
| Muitas telas esgotarem o pool | SSE não segura conexão do pool; uma conexão dedicada ao `LISTEN` (decisão 003) |
| Zerar não lida que ninguém viu | `vistaAte` no update condicional (cenário 14) |
| Índice novo travar a tabela | `CONCURRENTLY` e `lock_timeout`; os antigos só saem no deploy seguinte |

Volta atrás: só leitura e índices novos. Desligar a rota de eventos deixa a caixa funcionando por REST (recarregar).

## Valor e medição

Padrão proposto pela orquestradora (skill `engenharia-de-engajamento`); o Thiago muda se quiser.

- **Trabalho manual que elimina:** ninguém precisa varrer conversa por conversa para achar quem precisa de humano; a aba "Precisa de você" já traz só essas.
- **Loop de valor:** IA passa a conversa → aparece em "Precisa de você" com o motivo → atendente assume em um clique → resolve e devolve à IA → a conversa sai da aba.
- **Hipótese:** se a aba "Precisa de você" mostrar só as passagens da IA, com o motivo, o cliente que pediu humano espera menos, porque a equipe não procura no meio de todas.
- **Métrica principal:** mediana do tempo de `aguardando_desde` até assumir (pelo banco, sem evento de tela).
- **Métricas de proteção:** % de passagens assumidas em até 1 hora; p95 da lista abaixo de 150 ms.
- **Eventos:** nenhum evento de tela novo; as marcas de tempo do banco (`aguardando_desde`, assumir, devolver) bastam e não carregam dado pessoal.
- **Linha de base:** primeira medição, quando a parte C (IA passando ao humano) estiver no ar.
- **Comparar em:** 7 dias de uso com a parte C → manter, ajustar ou remover.

## Como medir

- p95 de `GET /v1/conversas` abaixo de 150 ms e de `GET /v1/conversas/{id}/mensagens` abaixo de 100 ms, no
  staging com 50 mil conversas e 2 milhões de mensagens num tenant (k6), pelo OpenTelemetry.
- p95 do commit da mensagem até o evento sair no SSE abaixo de 1 segundo.
- Queries por requisição da lista: no máximo 3, no painel do trace.
- Reconexões por minuto e conexões SSE abertas por instância no painel; alerta em salto depois de deploy que não baixa em 5 minutos.
- **Pendente (25/10/2026):** a API ainda não tem OpenTelemetry (`back/go.mod`), então as três medidas do tempo real
  acima não existem. Impacto: o cenário 16 (até 1 segundo) só é conferido no teste, não em produção. Ação: entram
  com a decisão do OpenTelemetry na API, que vale para todas as rotas, não só para o SSE.
