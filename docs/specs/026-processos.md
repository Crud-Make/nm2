# 026 — Processos: ficha da equipe, agentes das movimentações e consulta do cliente pelo WhatsApp

- **Status:** aprovada pelo Thiago em 28/10/2026 ("aprovado a spec 026"; padrões propostos mantidos, inclusive sentença pelo advogado e ligação por nome com um clique)

## Definição do dono

- **Quem usa:** a equipe cuida dos processos na tela; o cliente pergunta do processo dele no WhatsApp e o agente de
  Atendimento (spec 018) responde.
- **Por quê:** "e sobre o atendimento do zap como fica o fluxo de ponta a ponta a ia faz o atendimento acessando os
  processos?"; "essa parte de processos era melhor raspar a feature nmone"; "sim, traz os processos do nm one" (Thiago, 28/10/2026).
- **A ideia:** trazer do NM ONE a parte da equipe (ficha, linha do tempo, prazos, processo parado) e dar ao agente a
  consulta do andamento do processo do próprio cliente. O NM ONE **não** tinha a consulta pela IA: lá a pergunta de
  andamento sempre passava à equipe (`supabase/functions/ai-sales-agent/index.ts:1810-1824`) e resposta que falasse de
  processo era descartada (`:1470-1498`), porque a IA afirmou "será necessário recurso para o 2º Grau" sem base (`:1125-1139`).
- **O que a IA diz:** "Só o andamento registrado" (Thiago, 28/10): o que o escritório já tem, em linguagem simples;
  nunca prazo, resultado, chance ou estratégia — isso passa ao advogado.
- **Quem pode saber:** "Número + CPF" (Thiago, 28/10): só o processo ligado ao contato da conversa, e só depois de o
  cliente informar o CPF e ele bater com o cadastro.
- **De onde vêm as movimentações:** "E-mail + cadastro manual" (Thiago, 28/10): o Outlook da spec 004 e a equipe na tela;
  sem API de tribunal.
- **Da equipe:** "Ficha e linha do tempo", "Prazos em dias úteis", "Alerta de processo parado" (Thiago, 28/10).
- **Dois agentes por movimentação:** "a cada nova movimentacao tem que ter um agente especifico pra isso tbn na verdade
  tem que ter 2 agentes [...] o sistema todo é agentico: um agente lê as movimentações, joga no banco de dados; outro agente
  já pega, lê e manda pro cliente" (Thiago, 28/10). Papéis prontos, como na spec 018: **Leitor de movimentações** e
  **Aviso ao cliente**. Isto traz para cá a parte C da spec 004 (o follow-up de cada movimentação).
- **Achar o cliente:** "a cada email novo que chega na movimentacao o agente ja le ja procura o contato do cliente pra
  avisar a ele o que houve" (Thiago, 28/10).
- **O que a pessoa vê:** menu Jurídico → Processos: lista, ficha com a linha do tempo, prazos e dias parado; no WhatsApp,
  o cliente pergunta "como está meu processo?", informa o CPF uma vez e recebe a última movimentação explicada.

## Problema

Hoje o agente não lê processo (as ferramentas `ler_movimentacoes` existem no contrato, mas o turno só tem 5 ferramentas,
`back/internal/agente/ferramentas.go`): "como está meu processo?" vira passagem ao advogado, e é a pergunta mais comum do
cliente de advocacia (no NM ONE o motivo "andamento" era uma das 5 classes da recepção, `ai-sales-agent/index.ts:1566-1583`,
e a leitura semanal contava "perguntaram do processo e aguardam", `bi-leitura-semanal/index.ts:102`). Na tela, a spec 004
só mostra a aba "Movimentações"; não há ficha do processo, cadastro manual, prazo nem alerta de parado.

## Comportamento esperado

Padrão proposto a partir do NM ONE (só a regra; caminhos relativos ao `pedromirandamelo91-coder/nm-one`, commit db92af8).
O que lá não existia vem marcado **(novo)**.

**A. Processos e linha do tempo (equipe)**

1. **Cadastro manual.** **Dado** um usuário na tela Processos, **quando** cadastra com número CNJ (com ou sem
   pontuação, 20 dígitos, dígito verificador conferido, `back/internal/processo/cnj.go`), cliente, área, parte contrária e
   situação (ativo, suspenso, arquivado), **então** o processo nasce; número repetido no escritório abre o existente
   (`supabase/migrations/20260726_processos_module.sql:26-48`).
2. **Tribunal pelo número.** O tribunal sai dos campos J e TR do CNJ; se não encaixar, fica vazio, nunca um palpite
   (`20261007_central_de_movimentacoes.sql:25-80`).
3. **Uma linha do tempo só.** **Dado** movimentação do e-mail (spec 004) ou digitada pela equipe (data, tipo, resumo),
   **então** as duas aparecem juntas na ficha, a mais recente primeiro. (Lá o e-mail do tribunal ia para outra tabela e
   nunca chegava à ficha: bug a não repetir.)
4. **Última movimentação real.** "Última movimentação" e "dias parado" vêm da maior data de movimentação, não da última
   linha lançada (`20260810_fix_ultima_movimentacao.sql:1-10`); dias contados no calendário de São Paulo (`useProcessos.ts:107-122`).
5. **Ligar ao cliente.** Continua como na spec 004 (só por número exato; sem número conhecido, "sem cliente"); da ficha
   também se troca o cliente. "Chutar processo é pior do que não ligar" (`receber-movimentacao/index.ts:333-355`).
6. **Segredo de justiça (novo).** A ficha tem a marca "segredo de justiça"; processo marcado nunca é contado ao cliente
   pelo agente (passa ao advogado).

**B. Prazos (equipe)**

7. **Prazo só quando escrito.** **Dado** uma movimentação cujo texto diz o prazo ("prazo de 15 dias", "5 (cinco) dias",
   de 1 a 180), **então** a movimentação ganha o prazo; prazo deduzido pelo tipo não entra (`receber-movimentacao/index.ts:143-186`).
   A equipe pode lançar ou corrigir o prazo à mão.
8. **Dias úteis do CPC.** Úteis por padrão, corridos só se o texto disser; o dia da intimação não conta; pula fim de
   semana e feriado nacional (inclusive Carnaval, Sexta-feira Santa e Corpus Christi); último dia sem expediente vai ao
   próximo útil; "hoje" é o de São Paulo. Um lugar só calcula a data limite (`20260922000003_prazos_da_movimentacao.sql:34-126`).
   Feriado estadual e municipal não entram (lá também não).
9. **Aviso do prazo (novo no formato).** Aviso na Central 3 dias úteis antes e no dia da data limite; "cumprido" fecha o prazo e o aviso.

**C. Processo parado (equipe)**

10. **Dado** um processo ativo sem movimentação há mais de 31 dias (`src/lib/sistemas.ts:123`), **então** sai um aviso
    na Central "Processo parado há N dias", um por processo enquanto continuar parado; suspenso e arquivado não avisam.

**D. Consulta do cliente pelo WhatsApp (novo)**

11. **CPF no cadastro.** A ficha do contato ganha o CPF (a equipe digita uma vez); o sistema guarda só o necessário para
    conferir e os 2 últimos dígitos para mostrar (ver "Dados").
12. **Pergunta de andamento.** **Dado** o cliente perguntando do processo, **quando** o contato da conversa tem processo
    ligado e CPF cadastrado, **então** o agente pede o CPF; **quando** o CPF bate, a conversa fica confirmada por 30 dias.
13. **CPF que não bate.** Até 3 tentativas por conversa; na 3ª errada, passa ao advogado com o motivo "CPF não confere" e
    não consulta de novo naquele dia. O agente nunca diz qual dígito errou nem repete o CPF.
14. **Sem processo ou sem CPF cadastrado.** Passa ao advogado com o motivo ("Pediu o andamento; contato sem processo
    ligado" ou "sem CPF no cadastro"); nunca procura processo por nome ou por CPF de outro contato.
15. **O que o agente lê.** Ferramenta `consultar_processos` (x-agente, autonomia `executar`), só com a conversa
    confirmada: os processos do contato (número, situação) e as 3 últimas movimentações de cada (data, tipo, resumo ou
    o texto do e-mail). Prazos, data limite, segredo de justiça e notas internas **não** vão ao modelo.
16. **O que o agente diz.** Explica a última movimentação em linguagem simples ("saiu uma decisão; o advogado está
    analisando e fala com você"), sem prazo, resultado, chance, valor ou estratégia; o veto de promessa jurídica (spec 018,
    cenário 19.3) confere cada resposta. Pergunta que pede prazo, resultado ou o que fazer passa ao advogado.
17. **Vários processos.** Se o contato tem mais de um, o agente pergunta de qual (pelo número final ou pela parte contrária).
18. **Segredo de justiça e arquivado.** Segredo: passa ao advogado sem dizer nada do processo. Arquivado: diz que está arquivado.
19. **Teste da tela Agente** (spec 018, cenário 31): a consulta não roda no teste (não há contato real); o teste mostra
    que pediria o CPF.

**Falhas**

20. Movimentação sem resumo e e-mail longo: o modelo recebe até 2.000 caracteres do texto; nunca o anexo.
21. Banco fora na consulta: a ferramenta devolve "não consegui ver agora; vou chamar a equipe" e o turno passa ao advogado.
22. Dois prazos iguais para a mesma movimentação: um só (único por movimentação).
23. Escritório A nunca vê processo, movimentação, prazo ou CPF do B (teste de isolamento).

**E. Agente Leitor de movimentações (novo)**

24. **Dispara sozinho.** **Dado** uma movimentação gravada (e-mail da 004 ou digitada na tela), **então** um job
    `movimentacao.ler` nasce na mesma transação; o Leitor nunca é chamado pelo modelo de outro agente.
25. **O que grava.** O Leitor lê o texto e grava pela ferramenta `registrar_leitura`: tipo (lista fechada: decisão,
    despacho, sentença, audiência marcada, intimação, juntada, outro), resumo para a equipe, resumo para o cliente em
    linguagem simples (sem prazo, resultado, chance ou estratégia) e o prazo **só se estiver escrito** no texto — o
    servidor confere que o número de dias aparece no texto e calcula a data limite (cenários 7-8); prazo inventado é descartado.
26. **Nunca inventa.** Texto que não dá para entender, ou tipo fora da lista: a movimentação fica "a conferir" com o
    texto bruto, sai aviso na Central e nada vai ao cliente (`receber-movimentacao/index.ts:10-13`, `:287-290`: aviso de
    sistema — senha, manutenção, código — não é movimentação e é descartado).
27. **Fala com ninguém.** O Leitor não tem ferramenta de envio (fala separada da operação, spec 018, cenário 21).
28. **Repetir não duplica.** Uma leitura por movimentação (único); job repetido reaproveita a leitura gravada.
29a. **Procura o cliente (Thiago, 28/10).** **Dado** uma movimentação de processo ainda sem cliente, **quando** o Leitor
    lê, **então** ele extrai as partes e os CPF/CNPJ que estiverem no texto e procura o contato:
    - **CPF ou CNPJ do texto bate com o de um contato** (cenário 11): liga o processo a esse contato sozinho, registra
      "ligado pelo agente pelo CPF" na ficha, e o Aviso ao cliente segue;
    - **só o nome bate, com um único contato de nome completo igual** (sem acento e sem caixa; "não só pelo cpf mas
      pelo nome também, porque fica mais fácil pro agente encontrar", Thiago, 28/10, escolhendo "liga sozinho se for
      único"): liga sozinho (`ligado_por = agente_nome`), a ficha mostra "ligado pelo agente pelo nome" e o aviso segue;
    - **mais de um contato com o mesmo nome completo:** não liga; sai aviso na Central "Ligar o processo X a quem?" com
      os candidatos, e o aviso ao cliente espera a escolha;
    - **nada bate:** fica "sem cliente" com aviso na Central (spec 004, parte B).
    Nome parecido (abreviado, sobrenome faltando) não liga. O processo já ligado a um cliente não é trocado pelo agente.
    Risco aceito pelo Thiago: um homônimo que ainda não é cliente pode receber o andamento; a ficha mostra a ligação para
    a equipe trocar.
29. **Edição da equipe vence.** A equipe corrige tipo, resumos e prazo na ficha; o que ela escreveu não é sobrescrito por nova leitura.

**F. Agente Aviso ao cliente (novo)**

30. **Dispara depois da leitura.** **Dado** a leitura gravada, processo ligado a um contato, ativo e sem segredo de
    justiça, **então** um job `movimentacao.avisar` nasce na transação da leitura (pelo sistema, nunca pelo modelo).
31. **O que manda.** Uma mensagem ao contato do processo com o resumo para o cliente e o número final do processo
    ("Houve uma novidade no seu processo final 1234: ..."), convidando a responder se quiser saber mais; os vetos da 018
    conferem o texto (promessa jurídica, termo interno). Sem pedir CPF: a mensagem vai para o número que o escritório ligou.
32. **Sentença, acórdão e decisão de mérito não vão pelo robô (padrão proposto).** Esses tipos não são avisados ao
    cliente: sai aviso na Central "Fale com o cliente: saiu <tipo> no processo X", para o advogado dar a notícia.
33. **Janela de 24 h.** Dentro da janela, mensagem livre; fora, o template aprovado de movimentação (spec 009). Sem
    template aprovado, não envia e sai aviso na Central (criar o template na Meta só com o ok do Thiago).
34. **Horário e agrupamento.** Envia das 8 h às 20 h (São Paulo), em dia útil; o que chega fora disso espera a próxima
    janela. Várias movimentações do mesmo processo no mesmo dia viram uma mensagem só.
35. **Uma vez só.** Cada movimentação é avisada no máximo uma vez (marca de avisada por update condicional; envio com
    `chave_idempotencia`, spec 005); contato bloqueado ou com opt-out (008) não recebe.
36. **Resposta do cliente** volta à conversa normal: o Atendimento responde, com as regras da seção D.
37. **Ligar e desligar.** Os dois papéis nascem desligados na tela "Agente" (spec 018, cenário 33), com instruções em
    versões; o Aviso ao cliente só liga se o Leitor estiver ligado. O teto de gasto (spec 023) vale para os dois.

## Entregas (em partes)

- **Parte 1 — equipe:** cenários 1-10 (cadastro, ficha, linha do tempo, prazos, parado).
- **Parte 2 — consulta pelo WhatsApp:** cenários 11-19 e as falhas.
- **Parte 3 — os dois agentes:** cenários 24-37.

## Fora do escopo

- API de tribunal (DataJud, Escavador, Jusbrasil): não existia no NM ONE; peça nova com decisão escrita (Thiago escolheu e-mail + manual).
- Tarefas da equipe e envio à produção da peça (`useMovimentacoesRecebidas.ts:435-562`): o NM 2.0 não tem módulo de tarefas.
- Feriado estadual e municipal; PDF anexado à movimentação; protocolo lido por IA; "IA Insights" para o advogado.
- Caixas de e-mail por advogado (`20260924_caixas_de_movimentacao.sql`): a spec 004 usa um Outlook só.
- Retenção e apagar movimentação: processo é registro do escritório; nada se apaga nesta spec.

## Dados

Dono `processo` (processos, movimentações, prazos) e `contato` (CPF). Migration nova. Padrão proposto:

- `processos` ganha `area`, `parte_contraria`, `situacao` (`ativo | suspenso | arquivado`, padrão `ativo`),
  `segredo_justica bool`, `criado_por`; `tribunal` calculado na leitura, não guardado.
- `movimentacoes` ganha `origem` (`email | manual`), `data_movimento date`, `tipo`, `resumo`, `criado_por`;
  `email_id_externo`, `remetente` e `assunto` passam a aceitar nulo na manual (único de e-mail continua só para `origem = email`).
- `prazos` (novo): `tenant_id`, `movimentacao_id` (único), `dias`, `corrido bool`, `data_limite date`, `cumprido_em`,
  `criado_por`; índice `(tenant_id, data_limite)` para o aviso.
- `contatos` ganha `cpf_hash bytea` (HMAC-SHA256 do CPF só com dígitos, chave do servidor em env, nunca o CPF puro) e
  `cpf_final text` (2 últimos dígitos); o CPF não vai a log, evento nem ao modelo.
- `conversas` ganha `cpf_confirmado_ate timestamptz` e `tentativas_cpf int` (dono: conversa), por update condicional.
- Avisos de prazo e de parado: tipos novos na Central, com destino na ficha do processo (dedupe pelo único parcial da 013).
- `leituras_movimentacao` (dono: processo): `tenant_id`, `movimentacao_id` (único), `tipo`, `resumo_equipe`,
  `resumo_cliente`, `situacao` (`lida | a_conferir`), `editada_por` (a equipe venceu a IA), `avisada_em`, custo e tokens
  da leitura; índice `(tenant_id, avisada_em)` para os pendentes.
- `agentes.papel` ganha `leitor_movimentacoes` e `aviso_cliente` (dono: agente), com instruções prontas do nicho.
- `processos` ganha `ligado_por` (`equipe | agente_cpf | agente_nome | email`) para a ficha mostrar como o cliente foi achado; a busca
  pelo CPF do texto usa o mesmo HMAC de `contatos.cpf_hash` (o CPF do texto também não é guardado puro).

## API

- `GET /v1/processos` (filtros: situação, parado, cliente, busca por número) e `GET /v1/processos/{id}` (ficha + linha do tempo + prazos); atendente.
- `POST /v1/processos`, `PATCH /v1/processos/{id}`; `POST /v1/processos/{id}/movimentacoes`; `PUT /v1/movimentacoes/{id}/prazo`,
  `POST /v1/prazos/{id}/cumprir`; atendente; `x-agente: nao` (a equipe cadastra; o agente só lê).
- `PUT /v1/contatos/{id}/cpf` (atendente; devolve só o final).
- Ferramentas do agente (x-agente, `executar`): `confirmar_cpf(cpf)` e `consultar_processos()`, ambas presas à conversa do turno.

## Riscos

- **IA falando do caso:** o histórico do NM ONE mostra o risco (`ai-sales-agent/index.ts:1125-1139`); aqui: só andamento
  registrado, sem prazo ao modelo, veto de promessa em toda resposta, segredo de justiça nunca dito.
- **Sigilo:** número + CPF; o CPF só como HMAC; 3 tentativas; contato errado ligado ao processo pela equipe vaza o
  andamento: a ficha mostra a quem o processo está ligado.
- **Prazo calculado errado:** sem feriado local; a tela mostra "conferir feriado local" ao lado da data; o prazo nunca vai ao cliente.
- **Volta atrás:** sem a ferramenta, o agente volta a passar a pergunta ao advogado; os dados da equipe ficam.

## Valor e medição

- **Loop de valor:** o cliente pergunta do processo → confirma o CPF → recebe o andamento em segundos → o advogado só é
  chamado para prazo, resultado ou estratégia.
- **Hipótese:** se o agente responder o andamento, as passagens por "andamento" caem, porque hoje toda pergunta de
  processo exige alguém abrir a ficha.
- **Métrica principal:** % das perguntas de andamento respondidas sem passar ao advogado (turnos com `consultar_processos`);
  e % das movimentações avisadas ao cliente em até 1 dia útil.
- **Métricas de proteção:** processos ligados pelo agente que a equipe trocou de cliente (meta: 0); vetos de promessa em turnos com consulta e nos avisos; passagens por "CPF não confere";
  prazo vencido sem "cumprido"; % de leituras "a conferir" e leituras corrigidas pela equipe; cliente que pediu para parar os avisos.
- **Eventos:** `processo.consultado.v1` (tenant, conversa, resultado, sem número nem CPF), `prazo.vencendo.v1`, `processo.parado.v1`.
- **Linha de base:** primeira medição (hoje 100% dessas perguntas passam).
- **Comparar em:** 14 dias com o agente ligado no escritório piloto.

## Como medir

`turnos_agente` com a ferramenta `consultar_processos` e o resultado; passagens com motivo de andamento por semana.
