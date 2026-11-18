# 059 — Respostas rápidas

- **Status:** aprovada pelo Thiago em 18/11/2026 ("vamos lá agilizar", com as propostas dos A DEFINIR)

## Definição do dono

Do `features.md` (item 8 do MVP): "`/documentos` vira o texto pronto". O resto é padrão proposto, a partir do
nm-connect (consultor-nm-connect), e o Thiago muda se quiser.

- **Quem usa:** atendente e gestor, no campo de resposta da caixa de entrada.
- **Por quê:** A DEFINIR (proposta: não digitar de novo o texto que se repete, como endereço, documentos pedidos, prazos).
- **A ideia:** o atendente digita `/` no começo do campo, filtra, escolhe, e o texto entra no campo já com o nome do contato.
- **O que a pessoa vê:** menu logo acima do campo ao digitar `/`; tela de gestão das respostas (criar, editar, apagar).

## Problema

Quem atende repete os mesmos textos todo dia. Sem atalho, cada um copia de um bloco de notas e esquece de trocar o nome.
Dor medida: primeira medição (ver "Valor e medição").

## Comportamento esperado

Regras do nm-connect como padrão proposto (`message_templates`: migration 0060, `route.ts`, `Composer.tsx:189-210,343-367`,
`lib/inbox/template-vars.ts:49-58`, `lib/schemas/templates.ts:3-20`). Cada item vira um teste.

**Usar**
1. **Dado** o campo de resposta vazio ou com texto que começa em `/` sem espaço, **quando** a pessoa digita `/`, **então**
   abre o menu com as respostas dela e as compartilhadas; digitar mais filtra por título ou atalho, sem diferenciar
   maiúscula, por trecho. Ordem: mais recentemente alterada primeiro.
2. **Dado** o menu aberto, **quando** escolhe uma (clique, setas e Enter, Esc fecha), **então** o campo inteiro é
   substituído pelo texto com as variáveis trocadas e o cursor vai ao fim. **Nada é enviado**; a pessoa revisa e envia.
3. **Dado** o modo nota interna, **então** o menu `/` não abre (só resposta).
4. **Dado** a janela de 24 h fechada, **então** o campo de resposta já está bloqueado (005); o menu não tem uso. A nota
   interna segue liberada. Fora da janela, só template da Meta (009).
5. **Dado** nenhuma resposta cadastrada, **então** o menu diz "Nenhuma resposta rápida. Crie em Configurações."

**Variáveis**
6. Só `{{nome}}` e `{{primeiro_nome}}`; espaços e caixa tolerados. Variável desconhecida fica literal, sem erro.
7. Nome do contato: nome da ficha, depois o nome do canal. Identificador técnico (ex.: "Contato 5431@lid") nunca vira nome.
8. **Dado** contato sem nome, **quando** escolhe uma resposta com `{{nome}}`, **então** o literal fica no campo e aparece
   aviso "Contato sem nome. Edite antes de enviar" (sem o aviso, o `{{nome}}` literal iria para o cliente).

**Gerir**
9. Pessoal: qualquer usuário cria; só o dono vê, edita e apaga. Compartilhada do escritório: só o gestor/admin
   cria, edita e apaga; todos leem. (papéis exatos: ver `rules/seguranca.md` e 002)
10. Limites: título 1–80, texto 1–4096, atalho 1–40 (opcional), todos sem espaço nas pontas.
11. **Melhoria sobre o nm-connect:** atalho único por dono (pessoal) e único entre as compartilhadas; repetido → 409
    "Esse atalho já existe". No nm-connect não havia a trava.
12. Editar com todos os campos iguais ou sem campo algum → 400. Apagar é definitivo (sem lixeira).
13. Criar com a mesma chave de idempotência e o mesmo corpo devolve a mesma resposta; corpo diferente → 409.
14. Resposta de outro escritório ou pessoal de outra pessoa → 404 (nunca 403, não revela que existe).

**Falhas** (padrão proposto)
15. Lista não carrega: o menu mostra "Não deu para carregar. Tentar de novo" e o campo segue funcionando para digitar.
16. Resposta apagada com o menu aberto: some na próxima abertura; o texto já no campo não muda.

## Fora do escopo

- Anexo, imagem, áudio ou PDF na resposta (só texto, como no nm-connect).
- Variáveis além de nome e primeiro nome (empresa, atendente, data).
- Envio automático ao escolher; categorias; contador de uso.
- Usar o texto como lembrete da agenda (acoplamento do nm-connect, `agenda-reminder/route.ts:685-691`, não vem).
- Importar do nm-connect.
- Resposta rápida fora da janela de 24 h (é o template da Meta, spec 009).

## Dados

Módulo dono: **A DEFINIR pela orquestradora** (proposta: `api/internal/conversa/`, que já tem a caixa e o envio).

Tabela `respostas_rapidas`:

| Coluna | Tipo | Nota |
|---|---|---|
| `id` | uuid | PK |
| `tenant_id` | uuid | primeiro de todo índice |
| `dono_id` | uuid nulo | nulo = compartilhada do escritório |
| `titulo` | text | 1–80 |
| `texto` | text | 1–4096 |
| `atalho` | text nulo | 1–40 |
| `criada_por` | uuid | |
| `criada_em`, `atualizada_em` | timestamptz | |

- Índice `(tenant_id, atualizada_em desc)`; únicos parciais `(tenant_id, lower(atalho)) where dono_id is null` e
  `(tenant_id, dono_id, lower(atalho)) where dono_id is not null and atalho is not null`.
- Tenant em toda query (003/`banco.md`); teste de isolamento obrigatório (um escritório não lê nem altera o do outro).
- Corrida: dois criar com o mesmo atalho ao mesmo tempo → o índice único decide, o segundo recebe 409.
- Idempotência do POST: `Idempotency-Key` (UUID), como as demais rotas de criação.

## API

Todas com `x-auth: sessão`, `x-tenant: do token`, `x-externos: nenhum`.

| Rota | Papel | Limites | x-agente |
|---|---|---|---|
| `GET /respostas-rapidas?busca=` | atendente+ | 60/min | sim (`listar_respostas_rapidas`) |
| `POST /respostas-rapidas` | atendente+ (compartilhada: gestor/admin) | 30/min | não (motivo: gestão é humana) |
| `PATCH /respostas-rapidas/{id}` | dono; compartilhada: gestor/admin | 30/min | não |
| `DELETE /respostas-rapidas/{id}` | dono; compartilhada: gestor/admin | 30/min | não |

O texto com as variáveis trocadas é montado no front (como no nm-connect), com a regra 7 no código do front e testada.
Se o agente precisar do texto pronto, a ferramenta devolve o texto cru e o nome do contato; a troca é uma função só.

## Agente integrado

**A DEFINIR pelo Thiago.** Proposta: **AI-Powered Feature.**

- Os agentes de atendimento (018) ganham `listar_respostas_rapidas`: leem as respostas **compartilhadas** como
  fonte de texto aprovado pelo escritório e usam como base da resposta (a redação final continua passando pelos vetos de 018).
- **Não pode:** ler resposta pessoal de atendente, criar, editar ou apagar resposta, nem enviar o texto cru sem os vetos.
- **Teste que prova:** agente com uma resposta compartilhada cadastrada a lista; a pessoal de outro usuário não aparece;
  tentativa de criar por ferramenta não existe no contrato.
- Se o Thiago preferir sem agente: motivo "é atalho de digitação do humano" e o "aprovado" dele na spec.

## Riscos

- `{{nome}}` literal chegar ao cliente: coberto pela regra 8.
- Atalho duplicado trocar o texto errado: coberto pela regra 11.
- Texto desatualizado (preço, prazo) enviado por hábito: o gestor é dono das compartilhadas; sem versão, voltar atrás é
  editar de novo. Apagar não tem volta.
- Migration nova, só tabela nova: volta atrás derrubando a tabela.

## Valor e medição

- **Loop de valor:** repetir um texto → digitar `/` → escolher → revisar e enviar → o atendente vê o texto pronto.
- **Hipótese:** se o atendente usa `/` no lugar de digitar, o tempo de resposta cai porque o texto repetido sai em um gesto.
- **Métrica principal:** respostas enviadas que vieram de uma resposta rápida ÷ respostas enviadas pelo atendente (7 dias).
- **Métricas de proteção:** `{{nome}}` literal enviado (deve ser 0); tempo da primeira resposta (não pode piorar).
- **Eventos:** `resposta_rapida.usada.v1` (sem texto nem nome do contato), `resposta_rapida.criada.v1`.
- **Linha de base:** primeira medição.
- **Comparar em:** 7 dias de uso → manter, ajustar ou remover.

## Como medir

Contagem dos eventos acima por escritório; a taxa de uso aparece no relatório básico (item 12 do MVP) quando ele existir.
