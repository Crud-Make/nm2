# 019 — MinutoNM: o NM 2.0 escreve a peça a partir do caso, no lugar do MinutaIA

- **Status:** aprovada pelo Thiago em 25/10/2026: itens 1–11 ("aporvado", com os padrões propostos nos `A DEFINIR`) e itens 12–18 ("aprovado")

## Definição do dono

- **Quem usa:** os advogados do escritório.
- **Por quê:** o Thiago (25/10/2026): "ele paga esse valor de 140 ai pra usar essas coisas vamos incrementar aqui
  tudas as funcoes". O escritório paga o MinutaIA (jAI, cobrança "MINUTAIAJAI", plano Individual I, R$ 140/mês,
  100 minutas) e quer cancelar.
- **A ideia:** o que o plano entrega passa a existir no NM 2.0, ligado ao cliente que já conversa pelo WhatsApp.
- **O que a pessoa vê:** item "MinutoNM" no menu lateral, num grupo novo **Jurídico** (spec 014; Thiago, 25/10/2026: "no grupo jurídico e a aba fica"), e aba "MinutoNM" na ficha do cliente com as minutas dele.
- **Nome:** MinutoNM (Thiago, 25/10/2026: "troque o nome pra minutonm"); o documento gerado continua sendo "minuta".
- **Que peças o escritório gera hoje:** não informado; o escritório sobe os próprios modelos (item 3), nenhum vem pronto.

## Problema

O advogado copia os fatos da conversa e os documentos do cliente para outro sistema pago, que não conhece o caso,
para receber a minuta. Fonte das funções: `minutaia.com.br` e `minutaia.com.br/lancamento` (lidos em 25/10/2026);
o MinutaIA não tem API pública (`jai.com.br`), então integrar não é possível, só substituir.

## Comportamento esperado

Funções do plano Individual I trazidas como padrão proposto (o Thiago corta o que não quiser):

1. **Contexto sai do caso** (MinutaIA: "Contexto + Modelo = Minuta"). **Dado** um cliente com conversa e documentos,
   **quando** o advogado pede uma minuta, **então** o contexto já vem montado da ficha, do resumo da conversa e dos
   anexos; ninguém copia e cola.
2. **Processo inteiro** (MinutaIA: "Processamento Completo", até 6 mil páginas). **Dado** um PDF do processo anexado,
   **quando** a minuta é pedida, **então** o texto é extraído (OCR se for imagem) e usado; PDF acima do limite
   (2.000 páginas) avisa e não gera pela metade.
3. **Modelos do escritório.** **Dado** peças antigas enviadas como modelo (`.docx`/PDF), **quando** a minuta usa um
   modelo, **então** segue a estrutura dele (seções, pedidos, fecho).
4. **Estilo do advogado** (MinutaIA: "Aprendizado de Estilo"). **Dado** ao menos 3 peças do advogado, **quando** ele
   gera, **então** o texto segue o vocabulário e a forma dele; sem peças, estilo neutro, dito na tela.
5. **Habilidades legíveis** (MinutaIA: "Habilidades"). **Dado** uma geração, **então** a tela mostra quais orientações
   (do escritório ou do modelo de peça) entraram; o escritório escreve e edita as suas.
6. **Citação nunca inventada** (MinutaIA confere em 91 tribunais; o NM 2.0 não tem base de jurisprudência).
   **Dado** uma minuta, **então** só cita lei, súmula ou julgado que veio do usuário ou do modelo; o resto vira marcação
   `[CONFERIR: tema]` para o advogado pesquisar (JurisprudênciaIA da jAI é gratuita).
7. **Anonimização antes da IA** (MinutaIA: "tarja-1"). **Dado** o contexto, **quando** sai para o provedor de IA
   (decisão 010), **então** nome, CPF, RG, endereço, telefone e e-mail viram `[NOME_0001]` etc. no servidor do NM 2.0,
   e voltam ao texto real na resposta. Parte (a): a ficha não guarda endereço, então só o CEP é tarjado, e telefone e
   id do canal não vão à IA. Processo em segredo de justiça: `A DEFINIR`.
8. **Editor** (MinutaIA: "novo editor"). A minuta abre num editor com timbrado do escritório, histórico de versões e
   exportação para `.docx` e PDF.
9. **Geração em lote em etapas** (MinutaIA: "Geração em Lote"). **Dado** vários clientes com o mesmo pedido,
   **quando** o advogado aprova a minuta do primeiro, **então** ela vira molde dos demais.
10. **Cota e custo.** Cada geração grava tokens e custo (decisão 010); limite por mês `A DEFINIR` (padrão: sem limite,
    só medido).
11. **O advogado aciona** (Thiago, 26/10/2026: "nao o minuta e um sistema aparte pra intergar o fluxo aonde o dr aciona
    o documento la"). O MinutoNM é um sistema à parte, ligado ao fluxo do NM 2.0: o caso do cliente chega pronto, mas
    **quem pede a minuta é sempre o advogado**. O agente de atendimento não gera minuta, nem sozinho nem por ferramenta;
    continua só lendo (modelos, documentos, minutas) para responder sobre o andamento.
    **Atualização (Thiago, 05/11/2026: "essa feature não vai ser usada por agentes, somente pra criar as coisas lá com IA,
    documentos"):** nenhum agente lê o MinutoNM; as rotas de leitura passam a `x-agente: nao` (fechamento na spec 056, parte 0).
19. **Chave de IA própria** (Thiago, 26/10/2026: "o minuta vai ter api separada pra gerar os documentos", resposta
    "Chave de IA própria"). A geração, a sugestão e o lote usam `MINUTAS_ANTHROPIC_API_KEY`, separada da chave do agente
    de atendimento (`ANTHROPIC_API_KEY`, decisão 010), para medir e limitar o custo à parte. Sem ela, a minuta fica
    "não gerada" com o motivo, como hoje; a chave do agente nunca é usada no lugar. A chave fica na Central de chaves
    (spec 025) como terceira linha, "Anthropic — MinutoNM" (Thiago, 28/10/2026: "Terceira chave na tela"); o `.env` vale
    quando a tela está vazia.

Acoplados em 25/10/2026 (Thiago: "verifique a documentacao do minuta ia e verifique o que ele faz e ai so acoplar";
fonte: `minutaia.com.br`, relida em 25/10/2026). Padrão proposto:

12. **Geração em etapas** (MinutaIA: "Múltiplos perfis integrados"). **Dado** um pedido, **então** a geração roda em
    passos: (1) extrair os fatos do contexto, (2) montar a estrutura pelo modelo, (3) redigir; a tela mostra o passo atual.
13. **Editor completo** (MinutaIA: "Novo editor"). Além do item 8: tabelas, cabeçalho e rodapé com número de página,
    comentários do advogado no texto, e **sugestão da IA** num trecho selecionado ("reescrever", "resumir",
    "fortalecer o argumento") que aparece marcada para aceitar ou recusar; nada muda sem o aceite.
14. **Anonimização mais larga** (MinutaIA: tarja-1 detecta "nomes, endereços, CPFs, valores"). Também tarjar endereço
    escrito no texto dos PDFs e valores em reais; checar o texto já tarjado antes de sair e barrar se sobrar CPF, e-mail
    ou telefone (regra do nm-connect, `lib/ai/anonymize/index.ts:161`).
15. **Processo em segredo de justiça** (MinutaIA: "Para processos sob sigilo"). Fecha o `A DEFINIR` do item 7:
    o advogado marca o documento ou o caso como sigiloso; aí também os nomes de terceiros nos PDFs são tarjados
    e voltam ao texto real na resposta; a minuta fica visível só para quem a criou e para o admin.
16. **Apagar os dados** (MinutaIA: "Controle total dos seus dados"). O advogado apaga uma minuta, as versões e os
    PDFs dela de vez (banco e disco); a ação pede confirmação e grava o evento `minuta.apagada.v1` sem dado pessoal.
17. **Revisão de peça** (MinutaIA PRO: "Revisão", só a parte que não depende de base de jurisprudência). **Dado** uma
    peça enviada pelo advogado (dele ou da parte contrária), **então** volta com apontamentos trecho a trecho e cada
    citação de lei ou julgado marcada `[CONFERIR]` quando não veio de documento do caso.

18. **Fluxo de uso igual ao do MinutaIA** (Thiago, 25/10/2026: "vamos deixa o fluxo igual", resposta "Igual ao MinutaIA").
    Gerar segue os passos dele, nesta ordem: **Contexto** (o caso já vem montado, item 1) → **Modelo** (escolher a peça,
    item 3) → **Geração em etapas** com o passo atual na tela (item 12) → **Editor** (itens 8 e 13) → exportar.
    "Contexto + Modelo = Minuta" é o resumo que aparece na tela de pedir.

Ficam de fora, de propósito: Jurisprudência Inteligente, Conecta (extensão), ON, MAP, DEEP, Consenso, Calculadora,
Autocompletar e o painel para Word (ver "Fora do escopo"); Prints do Processo continua na fase seguinte.

Cenários de falha (padrão proposto):
- **Provedor fora ou sem chave:** a minuta fica "não gerada" com o motivo e o botão de tentar de novo; aviso na Central (spec 013).
- **Repetição:** pedir duas vezes a mesma minuta não gera duas (chave de idempotência por pedido).
- **PDF ilegível ou protegido:** avisa qual arquivo e não gera com contexto faltando.
- **Falha parcial no lote:** os que geraram ficam; os que falharam mostram o motivo e podem ser refeitos.

## Fora do escopo

- **Minuta automática ao fechar o atendimento e ferramenta `gerar_minuta` do agente** (era o item 11): o advogado
  aciona o documento (Thiago, 26/10/2026).

- **Extensão para o tribunal** (MinutaIA Conecta: PJe, eproc, e-SAJ…): um conector por tribunal, manutenção contínua.
- **Busca e conferência de jurisprudência** em tribunais: sem base própria; fica a JurisprudênciaIA gratuita.
- **Recursos do plano PRO** (monitorar processo, jurimetria, pesquisa profunda, revisão por vários modelos, extensão
  para Word): o escritório não paga por eles hoje.
- **Prints do processo como imagem na peça:** fase seguinte, se o Thiago quiser.
- **Transcrição de audiência** (TranscreveIA): outro produto.

## Dados

Parte (a), módulo `minutas` (dono das tabelas e das queries). Todas com `tenant_id` primeiro no índice e
`UNIQUE (tenant_id, id)` para as FKs compostas (decisão 003). Arquivos no disco pela decisão 008:
`<MIDIA_DIR>/<tenant_id>/minutas/<arquivo_id>`; o banco guarda só metadados e o texto extraído.

- `arquivos_minuta`: `id`, `tenant_id`, `contato_id` (nulo para modelo e timbrado), `tipo`
  (`modelo` | `processo` | `timbrado`), `nome_arquivo`, `mime`, `tamanho`, `sha256`, `paginas`, `texto`,
  `estado` (`extraindo` | `pronto` | `ilegivel` | `grande_demais`), `motivo`, `criado_por` (usuário), `criado_em`.
  Um timbrado por tenant (índice único parcial `WHERE tipo = 'timbrado'`). Mesmo `sha256` no mesmo contato e tipo
  devolve o arquivo que já existe (idempotência do upload).
- `modelos_peca`: `id`, `tenant_id`, `nome` (1–120), `arquivo_id` (FK composta para `arquivos_minuta`), `ativo`,
  `criado_em`.
- `minutas`: `id`, `tenant_id`, `contato_id` (FK composta), `modelo_id` (nulo), `titulo` (1–160), `instrucao`
  (até 4.000), `documento_ids uuid[]`, `estado` (`gerando` | `pronta` | `falhou` | `descartada`), `motivo_falha`,
  `chave_idempotencia uuid` (`UNIQUE (tenant_id, chave_idempotencia)`), `versao_atual`, `tokens_entrada`,
  `tokens_saida`, `custo_centavos numeric(12,4)`, `criada_por` (usuário, nulo quando foi o agente), `criada_em`,
  `atualizada_em`. Índice `(tenant_id, contato_id, criada_em DESC)` e `(tenant_id, criada_em DESC)`.
- `versoes_minuta`: `id`, `tenant_id`, `minuta_id` (FK composta, cascade), `numero`, `conteudo jsonb` (documento do
  TipTap), `criada_por`, `criada_em`; `UNIQUE (minuta_id, numero)`.

Corrida: salvar manda `versaoBase`; a gravação é `UPDATE minutas SET versao_atual = versao_atual + 1 WHERE ... AND
versao_atual = $versaoBase` na mesma transação da versão nova; 0 linhas → 409. A geração roda num job do River
(`minutas.gerar`) com o id da minuta; o job que acha a minuta fora de `gerando` não faz nada.

## API

Todas `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente` (exceto timbrado: `admin`), id de outro tenant → 404.

| Rota | O que faz | `x-agente` | `x-externos` |
|---|---|---|---|
| `GET /v1/modelos-peca` | lista os modelos ativos | `nao` (era `ler_modelos_peca`; Thiago, 05/11/2026: sem agentes no MinutoNM) | — |
| `POST /v1/modelos-peca` (multipart: `arquivo` .docx/.pdf até 20 MB, `nome`) | sobe modelo e extrai o texto | não (o advogado escolhe o modelo) | — |
| `DELETE /v1/modelos-peca/{id}` | desativa | não | — |
| `GET /v1/contatos/{id}/documentos-minuta` | PDFs do processo do contato, com estado | `nao` (era `ler_documentos_minuta`; Thiago, 05/11/2026: sem agentes no MinutoNM) | — |
| `POST /v1/contatos/{id}/documentos-minuta` (multipart: `arquivo` PDF até 100 MB) | sobe e extrai em segundo plano (`pdftotext`, depois `tesseract`) | não | — |
| `GET /v1/minutas?contatoId=&cursor=` | lista (do contato ou do escritório) | `nao` (era `listar_minutas`; Thiago, 05/11/2026: sem agentes no MinutoNM) | — |
| `POST /v1/minutas` (`contatoId`, `modeloId?`, `titulo`, `instrucao`, `documentoIds[]`, `chaveIdempotencia`) | 202, estado `gerando`; repetir a chave devolve a mesma | não (Thiago, 26/10: "aonde o dr aciona"); evento `minuta.pedida.v1` | `anthropic` |
| `GET /v1/minutas/{id}` | minuta com o conteúdo da versão atual | `nao` (era `ler_minuta`; Thiago, 05/11/2026: sem agentes no MinutoNM) | — |
| `PUT /v1/minutas/{id}/conteudo` (`conteudo`, `versaoBase`) | nova versão; 409 se `versaoBase` velha | não (só o advogado edita) | — |
| `GET /v1/minutas/{id}/versoes` e `GET /v1/minutas/{id}/versoes/{numero}` | histórico | não | — |
| `POST /v1/minutas/{id}/tentar-de-novo` | só de `falhou`; volta a `gerando` | não | `anthropic` |
| `POST /v1/minutas/{id}/descartar` | estado `descartada`, evento `minuta.descartada.v1` | não | — |
| `GET /v1/minutas/{id}/docx` | baixa o `.docx` com o timbrado; evento `minuta.exportada.v1` | não | — |
| `GET /v1/timbrado`, `PUT /v1/timbrado` (multipart: PNG/JPEG até 2 MB) | imagem do cabeçalho | não | — |

Limites: 30/min por sessão nas escritas, 10/min em `POST /v1/minutas`, 120/min nas leituras.
Eventos sem dado pessoal: ids, estado, tokens e custo. `minuta.gerada.v1` sai do job.

## Parte (b): dados e API (padrão proposto, fixado antes dos agentes)

Migration nova (a 0053 já está na `main` e não muda):
- `arquivos_minuta.tipo` ganha `estilo` (peça antiga do advogado; `contato_id` nulo, `criado_por` = o advogado).
  A geração usa o estilo do advogado que pediu quando ele tem **3 ou mais** peças `pronto`; senão, estilo neutro.
- `habilidades_minuta`: `id`, `tenant_id`, `nome` (1–120), `texto` (1–4.000), `ativa`, `criado_em`; `UNIQUE (tenant_id, id)`.
  O escritório escreve as suas; todas as ativas entram na geração.
- `modelos_peca.orientacao` (até 4.000, padrão vazio): a habilidade do próprio modelo.
- `minutas` ganha `etapa` (`fatos` | `estrutura` | `redacao`, nulo fora de `gerando`), `estilo` (`proprio` | `neutro`),
  `habilidade_ids uuid[]` (as que entraram) e `lote_id` (nulo; FK composta para `lotes_minuta`).
- `lotes_minuta`: `id`, `tenant_id`, `modelo_id` (nulo), `titulo`, `instrucao`, `molde_minuta_id` (FK composta),
  `estado` (`aguardando_molde` | `gerando` | `concluido`), `chave_idempotencia` (`UNIQUE (tenant_id, chave_idempotencia)`),
  `contato_ids uuid[]` (2–50, o primeiro é o molde; guarda os demais até o molde ser aprovado), `criado_por`, `criado_em`.
  O lote vira `concluido` quando nenhuma minuta dele está mais em `gerando`. Tirar uma peça do estilo apaga de vez; repetir dá 404.

Geração (item 12): o job faz três chamadas, gravando `etapa` antes de cada uma: fatos do contexto → estrutura pelo
modelo → redação. Tokens e custo somam as três. Falhou numa etapa: `falhou` com a etapa no motivo.

Sugestão da IA (item 13): síncrona, o trecho é anonimizado como o contexto; tokens e custo somam na minuta.
Comentários e tabelas ficam dentro do documento do TipTap (`conteudo`); sem tabela nova. O `.docx` sai com tabelas,
cabeçalho (timbrado) e rodapé com "Página N de M"; comentários não vão para o `.docx`.

Lote (item 9): pedir cria o lote e gera só a minuta do primeiro contato (molde). Aprovar o molde gera os demais
com o conteúdo do molde como estrutura. Os que falham usam o "tentar de novo" de sempre.

OCR fora do servidor: binário ausente (`pdftotext`, `pdftoppm`, `tesseract`) não é tentado de novo; o arquivo vai a
`ilegivel` com o motivo "o servidor está sem o leitor de PDF; o suporte foi avisado" e abre o aviso `ocr_indisponivel`
(crítico) na Central.

| Rota | O que faz | `x-agente` |
|---|---|---|
| `GET /v1/estilo`, `POST /v1/estilo` (multipart `.docx`/PDF até 20 MB) | peças do próprio advogado e se o estilo está ativo (≥ 3) | não (é do advogado) |
| `DELETE /v1/estilo/{id}` | tira a peça do estilo | não |
| `GET /v1/habilidades`, `POST /v1/habilidades` | lista e cria as orientações | `nao` (era `ler_habilidades`; Thiago, 05/11/2026: sem agentes no MinutoNM) |
| `PUT /v1/habilidades/{id}`, `DELETE /v1/habilidades/{id}` | edita e desativa | não |
| `PATCH /v1/modelos-peca/{id}` (`orientacao`) | orientação do modelo | não |
| `POST /v1/minutas/{id}/sugestao` (`trecho` até 8.000, `acao` `reescrever`/`resumir`/`fortalecer`) | devolve o texto sugerido; nada é gravado | não (o advogado aceita ou recusa) |
| `POST /v1/lotes` (`contatoIds` 2–50, `modeloId?`, `titulo`, `instrucao`, `chaveIdempotencia`) | cria o lote e gera o molde | não (o advogado aprova o molde) |
| `GET /v1/lotes/{id}` | lote com as minutas e os estados | `nao` (era `ler_lote`; Thiago, 05/11/2026: sem agentes no MinutoNM) |
| `POST /v1/lotes/{id}/aprovar-molde` | só com o molde `pronta`; gera os demais | não |

`Minuta` na API ganha `etapa`, `estilo`, `habilidades` (`[{id, nome}]`, inclusive a do modelo) e `loteId`.
Limites: sugestão 20/min, lote 5/min, o resto como na parte (a).

Tela (item 18): pedir a minuta é um passo a passo **Contexto → Modelo → Geração → Editor**, com "Contexto + Modelo = Minuta"
no topo. Durante a geração aparece a etapa atual. Na minuta pronta, "Estilo: seu" ou "Estilo neutro (envie 3 peças suas)"
e a lista de habilidades usadas. O formulário mostra erro e carregando da lista de documentos.

## Parte (d): dados e API (padrão proposto, fixado antes dos agentes)

Tarja (item 14), no servidor, antes de qualquer texto sair para a IA (geração, sugestão, revisão):
- endereço escrito (`Rua|Av.|Avenida|Travessa|Alameda|Praça|Rodovia|Estrada|Largo` + nome até o número) vira `[ENDERECO_0001]`;
  valor em reais (`R$ 1.234,56`) vira `[VALOR_0001]`; os dois voltam ao texto real na resposta, como os outros marcadores;
- **guarda de vazamento:** depois da tarja, se ainda sobrar CPF (com ou sem pontos), e-mail ou telefone, nada sai: a minuta
  vai a `falhou` com "sobrou dado pessoal no texto; confira o documento <nome>" (sugestão e revisão: 422 com o mesmo motivo).

Sigilo (item 15):
- `arquivos_minuta.sigiloso` (padrão falso): o advogado marca o PDF do processo como sigiloso; só quem enviou o PDF ou o admin muda.
- `minutas.sigilosa`: o advogado marca ao pedir, e é verdadeira sozinha quando algum documento escolhido é sigiloso.
- Minuta sigilosa: além do item 14, os nomes de terceiros também são tarjados (`[PESSOA_0001]`), achados por nome próprio
  com primeiro nome da lista de nomes pt-BR (regra do nm-connect, `lib/ai/anonymize/pt-br-first-names.ts`), e voltam ao
  texto real na resposta. Só quem criou e o admin a veem (lista, detalhe, versões, `.docx`, sugestão); os demais recebem 404.
- Lote: minuta de lote nunca é sigilosa (o molde passa a outros clientes); o lote não leva documentos, então não há sigilo a herdar.

Apagar (item 16): `DELETE /v1/minutas/{id}` apaga a minuta e as versões; os PDFs dela saem do banco e do disco quando
nenhuma outra minuta os usa. Molde de lote não se apaga (409). Repetir dá 404. Evento `minuta.apagada.v1` (ids, sem dado pessoal).
Só quem criou a minuta ou o admin apaga; minuta em `gerando` não se apaga (409).
A peça enviada para revisão (item 17) não tem "apagar" nesta parte: fica para depois, se o Thiago pedir.

Revisão de peça (item 17):
- `arquivos_minuta.tipo` ganha `revisao` (contato nulo, `criado_por` = o advogado).
- `revisoes_peca`: `id`, `tenant_id`, `arquivo_id` (FK composta), `estado` (`revisando` | `pronta` | `falhou`), `motivo`,
  `apontamentos jsonb` (lista de `{trecho, tipo: citacao|argumento|forma, comentario}`), `tokens_entrada`, `tokens_saida`,
  `custo_centavos`, `chave_idempotencia` (`UNIQUE (tenant_id, chave_idempotencia)`), `criado_por`, `criado_em`.
- Job `minutas.revisar` (chave do MinutoNM, item 19): texto tarjado (itens 14 e 15: revisão é sempre tratada como sigilosa,
  porque a peça pode ser da parte contrária); cada citação de lei ou julgado vira apontamento `citacao` com `[CONFERIR]`.
  Falha da IA: `falhou` com motivo e "tentar de novo", como a minuta. Só quem enviou vê.

| Rota | O que faz | `x-agente` |
|---|---|---|
| `PATCH /v1/documentos-minuta/{id}` (`sigiloso`) | marca ou desmarca o PDF do processo | não (decisão do advogado) |
| `POST /v1/minutas` ganha `sigilosa?` | — | como hoje (não) |
| `DELETE /v1/minutas/{id}` | apaga de vez | não |
| `POST /v1/revisoes` (multipart `.docx`/PDF até 20 MB, `chaveIdempotencia`) | 202, `revisando` | não |
| `GET /v1/revisoes`, `GET /v1/revisoes/{id}` | as revisões de quem pede, com os apontamentos | não (são do advogado) |
| `POST /v1/revisoes/{id}/tentar-de-novo` | só de `falhou` | não |

Limites: revisão 5/min; o resto como na parte (a). Tela: aba "Revisar peça" no MinutoNM; "Sigiloso" no documento e no passo
Contexto; "Apagar de vez" na minuta, com confirmação que diz o que some.

## Riscos

- Peça errada assinada sem revisão: a minuta nasce como "rascunho para revisão" e nunca é enviada sozinha ao cliente.
- Dado pessoal no provedor de IA: anonimização (item 7) e termos da decisão 010.
- Tamanho: a feature é grande; padrão proposto é entregar em 3 partes — (a) itens 1, 2, 3, 6, 7, 8 e 10;
  (b) 4, 5, 9, 12, 13 e 18; (d) 14, 15, 16 e 17. A parte (c) saiu: o item 11 virou "o advogado aciona".
- Voltar atrás: o escritório mantém o MinutaIA até a parte (a) estar em uso.

## Valor e medição

- **Loop de valor:** cliente fecha → contexto pronto → minuta gerada → advogado revisa e exporta → peça protocolada.
- **Hipótese:** se a minuta nasce do caso que já está no NM 2.0, o advogado deixa de copiar dados para outro sistema e
  o escritório cancela os R$ 140/mês.
- **Métrica principal:** minutas exportadas por mês (comparar com as 100 do plano).
- **Métricas de proteção:** minutas descartadas sem exportar; tempo entre gerar e exportar; custo por minuta.
- **Eventos (sem dado pessoal):** `minuta.pedida.v1`, `minuta.gerada.v1`, `minuta.exportada.v1`, `minuta.descartada.v1`.
- **Linha de base:** primeira medição.
- **Comparar em:** 30 dias de uso → cancelar o MinutaIA, ajustar ou remover.

## Como medir

Minutas exportadas e custo por minuta no mês, contra os R$ 140 e as 100 minutas do plano.
