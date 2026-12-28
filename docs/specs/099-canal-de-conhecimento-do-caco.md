# 099 — Canal de conhecimento do CACO

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)

## Definição do dono

- **Quem usa:** o Claude, ao fim de cada base aprovada pelo Thiago, e o admin do escritório, que liga e desliga o canal.
- **Por quê (Thiago, 21/12/2026):** "Quero desenvolver o CACO através do Claude, sem precisar atuar como intermediário
  operacional entre os dois sistemas." "O objetivo não é resolver apenas a importação dos três arquivos de hoje. É
  eliminar esse gargalo permanentemente." "Preserve as exigências de segurança, revisão e autorização de implantação."
- **A ideia:** uma porta de entrada só para conhecimento aprovado: o Claude envia a base por uma chave de serviço; o NM One
  grava como **material interno** (nunca externo, nunca em pasta de cliente), indexa e deixa o Claude conferir o que o CACO
  passou a recuperar.
- **O que a pessoa vê:** em Conexões, o cartão "Canal do Claude": gerar chave (mostrada uma vez), lista de chaves com
  último uso, revogar, e as bases que chegaram pelo canal com estado (indexando, pronta, falha).

## Problema

Três bases aprovadas em 20 e 21/12/2026 (fundador, honorários, operação) ficaram fora do CACO: o envio pela tela grava
como externo (`conhecimento/fontes_http.go:71`), o anexo no chat pode lançar em pasta de cliente
(`cmd/nm/explicar_documento.go:81`) e o Drive exige que o Thiago transfira arquivos. Cada base nova repetiria isso.

## Comportamento esperado

1. **Dado** um admin, **quando** gera uma chave do canal, **então** a chave aparece uma vez; o banco guarda só o hash.
2. **Dado** uma chave válida, **quando** o Claude envia uma base (`PUT /v1/conhecimento/canal/servico/bases/{chave}`), **então**
   nasce uma fonte com `interno = true`, sem cliente nem processo, com `restritaDirecao` e `areas` pedidos, e o job de
   indexação entra na mesma transação.
3. **Dado** a mesma base com o mesmo SHA-256, **quando** chega de novo, **então** nada muda (200, `alterada: false`),
   salvo a restrição à direção e as áreas: se vierem mais fechadas, valem na hora, sem reindexar (`alterada: true`).
   O canal só aperta o acesso: a marca "só direção" e as áreas postas na tela continuam no reenvio, na versão nova e na
   base que volta depois de arquivada; quem solta é a direção, na tela.
   Com texto diferente do que está na fonte (inclusive editado pela tela), vira nova versão da mesma fonte e reindexa.
4. **Dado** um SHA-256 que não bate com o texto, **então** 400 e nada é gravado.
5. **Dado** chave ausente, errada, revogada ou criada por quem não é mais admin ativo, **então** 401; nenhum dado de outro tenant é lido.
6. **Dado** uma fonte do canal, **quando** um agente de atendimento busca, **então** não a recebe (o filtro
   `NOT f.interno` já existe) e ligá-la a um agente de atendimento dá 409 (já existe). Ela também nunca vai para pasta de
   cliente: a pasta não a oferece nem a vincula, nem quando o texto cita o nome do cliente.
7. **Dado** a consulta do canal (`POST /v1/conhecimento/canal/servico/consulta`), **então** roda a mesma busca do CACO para um
   membro da equipe sem direção, restrita às fontes do canal, e devolve trechos, fonte e nota (conferência do Claude).
8. **Dado** `DELETE /v1/conhecimento/canal/servico/bases/{chave}`, **então** a fonte é arquivada e sai da busca.
9. Cada chamada do canal é logada com id da chave, chave da base, hash e ação; nunca o texto.

## Fora do escopo

- Escrever em outra coisa que não a base de conhecimento (tarefa, cliente, mensagem, agente).
- Material externo ou ligado a cliente pelo canal.
- Aprovação dentro do NM One: a aprovação é do Thiago na conversa com o Claude, antes do envio (regra operacional).

## Dados

- `tokens_canal_conhecimento`: `tenant_id`, `id`, `nome`, `hash` (sha256, `UNIQUE`), `criado_por`, `criado_em`,
  `revogado_em`, `usado_em`. Índice começando por `tenant_id`.
- `bases_canal_conhecimento`: PK (`tenant_id`, `chave`), `fonte_id`, `hash_conteudo`, `atualizado_em`, `token_id`.
- Dono: módulo `conhecimento`. Migration `0243` (0236–0242 são do PR #729; a 0244 fica com o #733).

## Contrato

`contrato/openapi.yaml`, rotas `/v1/conhecimento/canal/*`. As de máquina (`/canal/servico/*`) usam `x-auth: chave-canal` (decisão 037).

## Agente integrado

- **Tipo:** Agentic Workflow. O Claude (agente externo) prepara e envia a base aprovada; o CACO passa a recuperá-la.
- **Ferramentas:** nenhuma nova para o CACO; ele já consulta a base. As rotas do admin são `x-agente: nao` (chave é segredo).
- **Não pode:** gravar material externo, ligar a cliente, tocar outro módulo, ler fonte que não veio do canal.
- **Teste que prova:** base enviada pelo canal é recuperada pela busca do CACO (agente nulo) e não pela do atendimento.

## Cenários de falha

- Chave revogada no meio do envio: 401, nada gravado. Repetição: idempotente pelo hash.
- Texto vazio, acima de 2 MB ou chave da base fora de `^[a-z0-9][a-z0-9._-]{2,79}$`: 400 ou 413.
- Rajada: 30 chamadas por minuto por chave (429).
- Falha da indexação (OpenAI fora): a fonte fica em falha; o reindexar existente refaz; a lista do canal mostra o estado.

## Valor e medição

Elimina o trabalho manual do Thiago de transferir cada base aprovada. Medida: tempo entre "aprovo" e a base pronta no
CACO, alvo abaixo de 10 minutos, sem ação do Thiago.
