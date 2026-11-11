# 034 — Migração do NM ONE: Produção Jurídica (`/producao-juridica`)

- **Status:** aprovada pelo Thiago em 30/10/2026 (aceitas as propostas padrão de todos os A DEFINIR).
- **Base:** decisão 015 (NM ONE vira o front), 005 (front), 003 (dados), 010 (provedor de IA), spec 019 (MinutoNM),
  022 (base de conhecimento), 023 (teto de gasto da IA), 025 (central de chaves), 026 (processos), 031 (Controladoria, `clientes`).
- **Raspagem:** `docs/produto/raspagem/producao-juridica.md`, gerada por `scripts/raspa-nm-one.py` sobre o NM ONE `5fc32e5` (29/10/2026).

## Definição do dono

Só frases já registradas (decisão 015 e spec 030). O resto fica `A DEFINIR`.

- **Quem usa:** o escritório (Pedro e a equipe, que usam o NM ONE hoje), spec 030.
- **Por quê:** "o objetivo é migrar esse sistema todo e sobrepor o que nós fizemos do agente lá; a diferença lá é que o sistema tá todo vibe codado" (Thiago, 29/10/2026, decisão 015).
- **A ideia:** a tela do NM ONE, igual, falando com o NM 2.0 em vez do Supabase (spec 030).
- **O que a pessoa vê:** a mesma tela de hoje. Nada de layout, texto ou fluxo muda (spec 030).
- **A DEFINIR (central): Produção Jurídica e MinutoNM.** Ver "Produção Jurídica × MinutoNM" abaixo. Proposta: **módulo
  separado com a tela do NM ONE**, reaproveitando do MinutoNM a chave, o teto, a anonimização e a regra de citação;
  o MinutoNM continua item próprio no grupo Jurídico.

## O módulo em 5 linhas

1. `/producao-juridica` tem 4 abas (`src/pages/ProducaoJuridicaPage.tsx:350-353`): **Petições**, **Documentos**, **Fundamentação**, **IA Jurídica**.
2. Petições e Documentos são galerias de **modelos de texto** do escritório com `{{marcadores}}` (cliente, processo, advogado, data), favoritos por pessoa e os documentos gerados recentes.
3. "Usar modelo" escolhe cliente e processo, troca os marcadores pelos dados da pasta (o que falta vira `[campo]` visível) e abre o documento num editor simples: rascunho/finalizado, imprimir.
4. Fundamentação pergunta à **legislação carregada** (10 normas federais): busca os artigos no banco e a IA responde só com base neles, sem jurisprudência.
5. IA Jurídica é uma **conversa livre** com a IA, com anexo de PDF/texto; não cita jurisprudência e marca artigo de memória para conferir.

## Tamanho (raspagem)

- **Front:** 21 arquivos, 3.485 linhas, 3 acima de 250 (`ProducaoJuridicaPage` 523, `useProducaoJuridica` 379, `IaJuridicaTab` 275).
  Destes, 8 são de outros módulos (`useProcessos`, `useClientes`, `NewClienteModal`, `ClienteCombobox`, `ProcessoCombobox`, `useAuth`, `useUserRole`, `PageHeader`).
- **Tabelas:** 10, das quais 4 são do módulo (`producao_modelos`, `producao_favoritos`, `producao_documentos`, `producao_biblioteca`) e 1 de leitura (`legislacao_normas`, mais `legislacao_artigos` pela rpc `buscar_artigos`); o resto é da Controladoria (031) e de Processos (026).
- **Edge functions:** 2 (`ia-juridica`, `legislacao-perguntar`), ambas OpenAI `gpt-4o-mini`. A carga das normas é a `legislacao-sincronizar`, que a tela não chama.
- **RPC:** nenhuma na tela; `buscar_artigos` dentro da `legislacao-perguntar`. **Storage:** os 2 buckets são de outros módulos. **Tempo real:** nenhum.

## Problema

A Produção Jurídica só existe no NM ONE, sobre Supabase com dado mock. As políticas eram `USING (true)` (`supabase/migrations/20260731_producao_juridica_fase1.sql`, uma por operação) até o isolamento por `organizacao_id` de 27/10 (`20261027_isolamento_parte2_politicas.sql:640-660`). As duas IAs usam a OpenAI com a chave lida pela edge function, fora do teto de gasto (spec 023) e sem anonimização (spec 019, item 7).

## Produção Jurídica × MinutoNM

O MinutoNM (spec 019, `back/internal/minutas/`, `web/src/features/minutonm/`) já está na `main`. Função por função:

| Função da Produção Jurídica | MinutoNM já faz? | Fica como |
|---|---|---|
| Modelo de **texto** com `{{marcadores}}` trocados por dado da pasta, sem IA (`useProducaoJuridica.ts:340-369`) | Não. O modelo de peça dele é **arquivo** (.docx/PDF) que guia a IA (019, item 3) | Novo, módulo `producao` |
| Favoritos por pessoa (`producao_favoritos`) | Não | Novo |
| Documento gerado com rascunho/finalizado e imprimir (`DocumentoEditorModal.tsx:48`, `:98`) | Editor TipTap com versões, timbrado e `.docx` (019, itens 8 e 13) | Novo e simples (tela igual); exportar `.docx` é `A DEFINIR` |
| Documento ligado a **cliente** e **processo** | Minuta liga a **contato** (`minutas.contato_id`) | Liga a `clientes` (031) e `processos` (026) |
| Peça a partir de movimentação ("Fazer peça" em Processos, `ProducaoJuridicaPage.tsx:360-372`) | Não | Novo (parte D) |
| Aviso de qualificação: o que a pasta tem e o que falta, com interruptor (`AvisoQualificacao.tsx`) | Não; o contexto vem montado da ficha (019, item 1) | Novo, regra no front |
| Geração de peça **com IA** a partir do caso | **Sim** (019, itens 1, 12, 18) | Referência: não se refaz aqui |
| Nunca inventar citação | **Sim** (019, item 6: `[CONFERIR: tema]`) | Mesma regra nas duas IAs daqui |
| Anonimizar antes da IA | **Sim** (019, itens 7 e 14) | Reaproveita no anexo e no documento aberto da IA Jurídica |
| Chave própria e custo por geração | **Sim** (`MINUTAS_ANTHROPIC_API_KEY`, 019 item 19; spec 025) | Reaproveita (`A DEFINIR` 2) |
| Revisão de peça enviada (apontamentos) | **Sim** (019, item 17) | Referência: "melhorar texto" na IA Jurídica não vira revisão |
| Conversa livre com IA e anexo (`ia-juridica`) | Não (só sugestão sobre trecho, 019 item 13) | Novo (parte C) |
| Pergunta à legislação com artigos do banco (`legislacao-perguntar`) | Não. A base de conhecimento (022) é do escritório, para o agente de atendimento, por vetor | Novo (parte B), base da plataforma |
| Biblioteca de teses e pareceres (`producao_biblioteca`) | Não; a 022 guarda FAQ e documento | `A DEFINIR` 4: a aba não aparece na tela |

**Proposta para o `A DEFINIR` central:** módulo separado. A Produção Jurídica é "modelo + dado da pasta", sem IA; o
MinutoNM é "contexto + modelo = minuta" com IA. Fundir mudaria a tela de um dos dois, e a 015 manda a tela do NM ONE
igual. Alternativa (se o Thiago preferir uma tela só): a Produção Jurídica vira a tela e o MinutoNM entra como uma 5ª
aba "MinutoNM"; muda a tela do NM ONE e a da 019.

## Divisão em partes

Cada parte é um PR de ~400 linhas, backend antes da tela (decisão 015):

| Parte | O que entra | Depende de |
|---|---|---|
| **034-A** | Modelos (Petições e Documentos), favoritos, usar modelo, documentos gerados e editor | 031-A (`clientes`), 026 |
| **034-B** | Fundamentação: normas e artigos da plataforma, carga (job), busca e resposta com IA | chave de IA (`A DEFINIR` 2) |
| **034-C** | IA Jurídica: conversa com anexo e documento aberto | 034-A, anonimização da 019 |
| **034-D** | "Fazer peça" a partir da movimentação e aviso de qualificação | 034-A, 031-B, tela de Processos convertida |

## Comportamento esperado

### 034-A. Modelos e documentos

1. **Dado** a pessoa logada, **quando** abre Petições (ou Documentos), **então** vê os modelos daquele `tipo` (`peticao`/`documento`) em ordem de nome (`useProducaoJuridica.ts:135`), com área, categoria, autor e estrela de favorito; a busca do topo filtra por nome, descrição e palavras-chave.
2. **Favoritar** marca só para quem clicou (`UNIQUE (modelo_id, profile_id)`, migration fase1); favoritos aparecem primeiro. Repetir o clique não duplica.
3. **Criar/editar modelo** (`NewModeloModal.tsx`): tipo, área, categoria, nome (obrigatórios: tipo, categoria, nome), descrição, palavras-chave e conteúdo, com a lista de marcadores disponíveis (`useProducaoJuridica.ts:373-378`). **A DEFINIR 5:** quem cria e apaga modelo. Proposta: qualquer um da equipe cria e edita; apagar só o autor ou admin.
4. **Usar modelo** (`UsarModeloModal.tsx`): escolhe cliente (e pode cadastrar um novo, `NewClienteModal`) e processo; o conteúdo é preenchido trocando cada `{{marcador}}` pelo dado; **marcador sem dado vira `[marcador]`** visível, nunca some (`useProducaoJuridica.ts:366-368`). Marcador desconhecido também vira `[marcador]`.
5. Marcadores e origem no NM 2.0: `cliente_*` vêm de `clientes` (031: nome, cpf_cnpj, rg, estado_civil, profissao, endereco, cep, telefone, email); `processo_numero` e `parte_contraria` de `processos` (026); `data_hoje` por extenso em pt-BR no fuso do escritório. **A DEFINIR 6:** `processo_vara`, `processo_tribunal` e `advogado_nome` não existem no NM 2.0. Proposta: tribunal derivado do número CNJ, vara fica `[processo_vara]`, advogado é o responsável do cliente (031) e, sem ele, quem gera.
6. **O preenchimento roda no servidor** (`POST /v1/documentos-producao`), não na tela: o cliente e o processo são lidos com o tenant da sessão, e o documento nasce com o texto já preenchido e `status = rascunho`.
7. **Documentos recentes** de cada aba (`DocumentosRecentes`, `ProducaoJuridicaPage.tsx:109`): por `atualizado_em` desc, com cliente e número do processo num join (lá `namesById` fazia N consultas).
8. **Editor** (`DocumentoEditorModal.tsx`): edita nome e conteúdo, salva, alterna **rascunho ↔ finalizado** (`:48`) e imprime pelo navegador (`:98`). **A DEFINIR 7:** finalizado ainda edita? Lá edita. Proposta: igual a lá (tela igual), o status é só marcação.
9. **A DEFINIR 8:** exportar `.docx` com o timbrado, como o MinutoNM. Proposta: fora desta migração (a tela de hoje só imprime).
10. **Excluir** modelo apaga o modelo; os documentos já gerados ficam (`ON DELETE SET NULL`). Excluir documento pede confirmação.
11. **A DEFINIR 9:** os 4 modelos de exemplo da migration fase1 (salário-maternidade rural, contestação trabalhista e outros). Proposta: não entram; o escritório cria os seus (como a 019, "nenhum vem pronto").

### 034-B. Fundamentação (legislação)

12. A aba lista as normas carregadas com o número de artigos e a data da carga (`useLegislacao.ts:40`) e um seletor para restringir a uma norma.
13. **Dado** uma pergunta com menos de 4 caracteres, **então** "Escreva a pergunta com um pouco mais de detalhe." sem chamar nada (`legislacao-perguntar/index.ts`, validação inicial).
14. **Dado** uma pergunta, **então** o servidor busca até **8 artigos** por texto em português (radical, sem palavra vazia; lá `tsvector 'portuguese'` em `20260830000000_legislacao.sql`), e só eles vão à IA, cada um cortado em 2.200 caracteres.
15. **Regra da resposta** (intenção do prompt de `supabase/functions/legislacao-perguntar/index.ts`, não copiado): responder só com os artigos enviados; citar norma e artigo de cada afirmação; nunca citar artigo fora da lista nem jurisprudência, súmula, acórdão ou número de processo; sem resposta nos artigos, dizer que não encontrou. Temperatura 0.
16. **Nenhum artigo encontrado:** responde "não encontrei" com a dica de outras palavras, **sem chamar a IA**.
17. **Sem chave ou IA fora:** devolve os artigos encontrados com o aviso de que a IA não respondeu (lá `semIA` e `motivoIA`); a busca nunca se perde por causa da IA.
18. **Carga das normas:** job do River que baixa a norma da fonte oficial (lá `url_fonte` do Planalto, `legislacao-sincronizar/index.ts:93`), separa por artigo e grava; repetir não duplica (`UNIQUE (norma_id, numero, ordem)`). **A DEFINIR 10:** quem dispara e de quanto em quanto. Proposta: o dono da plataforma, na primeira subida e uma vez por mês.

### 034-C. IA Jurídica

19. Conversa na tela: a pessoa escreve, pode anexar `.pdf`, `.txt`, `.md`, `.rtf` (`IaJuridicaTab.tsx:230`); o texto do PDF é extraído no navegador (`src/lib/pdf-texto.ts`) e enviado pronto. Copiar resposta (`:60`).
20. Limites: as últimas **12** mensagens do histórico e **24.000** caracteres de anexo e de documento aberto (`ia-juridica/index.ts`, `MAX_HISTORICO`, `MAX_ANEXO`). Mensagem vazia: "Escreva sua pergunta." sem chamar a IA.
21. **Regra da resposta** (intenção do prompt de `supabase/functions/ia-juridica/index.ts`, não copiado): nunca citar jurisprudência, súmula, acórdão ou número de processo; artigo de lei de memória sai marcado para conferir, salvo se veio no anexo; nunca inventar dado do cliente, que fica entre colchetes; ao reescrever, devolver só o texto. Anexo e documento entram separados da pergunta. Mesma marcação `[CONFERIR: tema]` da 019, item 6.
22. **Anonimização:** anexo e documento aberto passam pela anonimização da 019 (itens 7 e 14) antes de sair; a resposta volta com o texto real.
23. **A DEFINIR 11:** a conversa fica guardada? Lá não (só na memória da tela). Proposta: não guarda conversa; grava só tokens e custo.
24. **A DEFINIR 12:** o documento aberto no editor entra no contexto (lá o corpo aceita `documentoAberto`, mas a aba não manda). Proposta: igual a lá, não manda.

### 034-D. Peça a partir da movimentação e qualificação

25. **Dado** o botão "Fazer peça" numa movimentação de Processos, **quando** a tela abre com `cliente`, `processo`, `movimentacao`, `assunto` e `numero` no endereço (`ProducaoJuridicaPage.tsx:365-372`), **então** aparece a faixa "peça a partir de uma movimentação" e o "Usar modelo" já vem com cliente e processo; o documento guarda a movimentação de origem.
26. **Aviso de qualificação** (`AvisoQualificacao.tsx`): com cliente escolhido, mostra quais de CPF/CNPJ, RG, endereço, CEP, estado civil e profissão a pasta tem e quais faltam; interruptor ligado preenche, desligado deixa todos como `[marcador]`. **Nunca preenche escondido.**
27. Os ids do endereço são conferidos no servidor com o tenant da sessão; id de outro escritório → 404, e a faixa não aparece.

### Cenários de falha (padrão proposto)

28. **Primeira execução:** sem modelos, a galeria mostra o estado vazio com "Novo modelo"; sem normas carregadas, a Fundamentação diz que a legislação ainda não foi carregada.
29. **IA fora ou timeout** (30 s): mensagem pelo motivo (`sem_credito`, `chave_invalida`, `limite`, `falha`, como `IaJuridicaTab.tsx:35`) e a pergunta volta ao campo (`:138`).
30. **Sem chave:** "A IA ainda não foi conectada" e aviso na Central (spec 013); a Fundamentação ainda devolve os artigos.
31. **Teto de gasto** (spec 023) estourado: a IA não é chamada e o motivo aparece; a busca de artigos continua.
32. **Repetição:** criar documento com a mesma `Idempotency-Key` devolve o mesmo; favoritar duas vezes não duplica.
33. **Dado inválido:** tipo fora de `peticao`/`documento`, nome vazio ou status fora de `rascunho`/`finalizado` → 422 com o campo.
34. **Edição simultânea do documento:** `versao` no `PUT`; versão velha → 409 "o documento mudou, recarregue" (lá vence a última gravação). **A DEFINIR 13:** proposta 409.

## Fora do escopo

- **Geração de peça com IA** e revisão de peça: já são do MinutoNM (019).
- **Rol de testemunhas** (`{{testemunhas_lista}}`, `audiencia_id` em `producao_documentos`, `20260809000000_audiencias_centro_preparacao.sql:136`): depende de Audiências (033). Até lá o marcador vira `[testemunhas_lista]`.
- **Aba Produção Jurídica dentro da pasta do cliente** (031-E): fica com a 031, que lista pela rota desta spec.
- **Busca da plataforma** sobre documentos (`20260911_busca_na_plataforma.sql:141`): outro módulo.
- **Biblioteca** (`BibliotecaTab`, `ProducaoJuridicaPage.tsx:251`) e `EmConstrucaoTab` (`:298`): definidas mas não renderizadas na tela; `A DEFINIR` 4.
- **Cadastro público, telas de outros módulos** (`NewClienteModal` usa a rota da 031; `ProcessoCombobox` a da 026).
- Nada da raspagem cai em UAZAPI, `ai-sales-agent`, campanha ou telefonia.

## Dados

Módulo dono: **producao** (novo, `back/internal/producao/`). Nada a migrar (decisão 015). `id uuidv7()`, `tenant_id`, índice começando por `tenant_id`, `UNIQUE (tenant_id, id)` e FKs compostas como na `0060`. RLS vira `WHERE tenant_id = $sessao` em toda query, com o teste "tenant A não lê B".

| Tabela NM 2.0 | Vem de (NM ONE) | Notas |
|---|---|---|
| `modelos_producao` | `producao_modelos` | tipo (CHECK `peticao`/`documento`), area, categoria (1–80), nome (1–160), descricao, palavras_chave, conteudo (texto, até 200 mil), autor_id → `usuarios` (SET NULL), criado_em, atualizado_em. Índice `(tenant_id, tipo, nome)` |
| `favoritos_producao` | `producao_favoritos` | modelo_id (FK composta, cascade), usuario_id; PK `(tenant_id, modelo_id, usuario_id)`; favoritar é `ON CONFLICT DO NOTHING` |
| `documentos_producao` | `producao_documentos` | modelo_id (SET NULL), tipo, nome, cliente_id → `clientes` (031, SET NULL), processo_id → `processos` (026, SET NULL), movimentacao_id → `movimentacoes` (SET NULL), conteudo, status (CHECK `rascunho`/`finalizado`), versao int, autor_id, criado_em, atualizado_em. Índices `(tenant_id, tipo, atualizado_em DESC)`, `(tenant_id, cliente_id)` |
| `normas_legislacao` | `legislacao_normas` | **da plataforma, sem `tenant_id`** (lei é pública; exceção declarada no comentário, como pede `rules/banco.md`): apelido UNIQUE, nome_oficial, url_fonte, area, ordem, artigos_count, carregada_em |
| `artigos_legislacao` | `legislacao_artigos` | norma_id (cascade), numero, ordem, texto, `busca tsvector GENERATED ('portuguese')` com índice GIN; `UNIQUE (norma_id, numero, ordem)` |
| `usos_ia_producao` | `registrarUso` das duas edge functions | tenant_id, usuario_id, funcao (`fundamentacao`/`ia_juridica`), tokens_entrada, tokens_saida, custo_centavos, criado_em; sem texto. **A DEFINIR 2** decide se é tabela própria ou o registro da 023 |

- `producao_biblioteca` não entra até o `A DEFINIR` 4.
- `profiles` → `usuarios` (`0030`); nome do autor num join.
- **Corridas:** favoritar por PK + `ON CONFLICT`; salvar documento por update condicional `WHERE versao = $versao` (0 linhas → 409); criar documento com `Idempotency-Key`; carga de norma em transação por norma, `ON CONFLICT` nos artigos e `carregada_em` só no fim; nenhuma chamada à IA com transação aberta.

## Contrato

Rotas novas em `contrato/openapi.yaml`, `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente` salvo nota. Toda escrita aceita `Idempotency-Key`. JSON em `camelCase`.

| Caso de uso | Rota | Substitui | `x-agente` | Parte |
|---|---|---|---|---|
| Listar modelos com favorito | `GET /v1/modelos-producao?tipo&busca` | `useModelos`, `useFavoritos` | `ler_modelos_producao`, executar | A |
| Criar, editar, apagar modelo | `POST /v1/modelos-producao`, `PATCH`/`DELETE /v1/modelos-producao/{id}` | `useCreateModelo`, `useUpdateModelo`, `useDeleteModelo` | não | A |
| Favoritar | `PUT`/`DELETE /v1/modelos-producao/{id}/favorito` | `useToggleFavorito` | não | A |
| Gerar documento do modelo | `POST /v1/documentos-producao` (`modeloId`, `clienteId?`, `processoId?`, `movimentacaoId?`, `preencherQualificacao`) | `preencherModelo` + `useCreateDocumento` | não (quem redige é a pessoa) | A, D |
| Listar e abrir documentos | `GET /v1/documentos-producao?tipo&clienteId&cursor`, `GET /v1/documentos-producao/{id}` | `useDocumentos` | `listar_documentos_producao`, executar | A |
| Salvar, finalizar, apagar | `PUT /v1/documentos-producao/{id}` (`nome`, `conteudo`, `status`, `versao`), `DELETE /v1/documentos-producao/{id}` | `useUpdateDocumento`, `useDeleteDocumento` | não | A |
| Marcadores disponíveis | `GET /v1/modelos-producao/marcadores` | `PLACEHOLDERS_DISPONIVEIS` | não | A |
| Normas carregadas | `GET /v1/legislacao/normas` | `useNormas` | não | B |
| Perguntar à legislação | `POST /v1/legislacao/perguntas` (`pergunta` 4–1.000, `norma?`) → `{encontrouArtigos, artigos[], resposta?, motivoIA?}` | `legislacao-perguntar` | `consultar_legislacao`, executar (`A DEFINIR` 3) | B |
| Carregar normas | `POST /v1/plataforma/legislacao/carga` (`x-papel: plataforma`), job River `legislacao.carregar` | `legislacao-sincronizar` | não | B |
| Conversar com a IA Jurídica | `POST /v1/ia-juridica/mensagens` (`mensagem`, `historico[]` até 12, `anexo?` até 24.000) → `{resposta, tokens}` | `ia-juridica` | não | C |

- `x-externos`: `anthropic` (ou o provedor do `A DEFINIR` 2) nas duas rotas de IA e `planalto.gov.br` no job de carga.
- `x-limites`: IA 20/min por sessão; escritas 30/min; leituras 120/min; listas até 50 por página.
- **Edge functions:** as duas viram casos de uso síncronos em Go (resposta na hora, como hoje); a carga vira job do River.

## Front

Em `web/src/features/producao-juridica/` (`api/`, `componentes/`, `index.ts`), rota TanStack Router `/producao-juridica` com `validateSearch` para `cliente`, `processo`, `movimentacao`, `assunto`, `numero` (lá `useSearchParams`). `supabase.auth.getUser` (4 chamadas, para achar o `profile`) some: o autor vem da sessão no servidor. `ExigeArea area="juridica"` (`src/App.tsx:134`) vira a guarda de área da 032.

| NM ONE | Entra como | Quebra |
|---|---|---|
| `src/pages/ProducaoJuridicaPage.tsx` (523) | rota + `cartao-do-modelo`, `galeria-de-modelos`, `documentos-recentes`, `faixa-da-movimentacao` | 5 arquivos < 250; `BibliotecaTab`/`EmConstrucaoTab` não entram (código morto) |
| `src/hooks/useProducaoJuridica.ts` (379) | `api/modelos.ts`, `api/documentos.ts`, `api/favoritos.ts` com o cliente gerado; `preencherModelo` sai do front (cenário 6) | 3 |
| `components/producao/IaJuridicaTab.tsx` (275) | `ia-juridica`, `mensagem-da-ia`, `anexo-da-conversa` | 3 |
| `FundamentacaoTab`, `NewModeloModal`, `UsarModeloModal`, `DocumentoEditorModal`, `NewBibliotecaItemModal`, `AvisoQualificacao` (< 250) | iguais, em `kebab-case`; `NewBibliotecaItemModal` só com o `A DEFINIR` 4 | — |
| `useLegislacao.ts`, `lib/pdf-texto.ts` | `api/legislacao.ts`; `pdf-texto` fica no front (import dinâmico do `pdfjs-dist`) | — |
| `useClientes`, `ClienteCombobox`, `NewClienteModal`, `useProcessos`, `ProcessoCombobox` | **não entram**: a rota usa a `index.ts` das features `controladoria` (031) e `processos` (decisão 005) | — |
| `useAuth`, `useUserRole`, `use-toast`, `PageHeader`, `gravatar` | sessão (030), casca comum | — |

## Riscos

- **Duas telas de peça** (Produção Jurídica e MinutoNM) confundem a equipe. Mitigação: o `A DEFINIR` central antes do 034-A; textos da tela iguais aos de lá.
- **Depende da 031:** sem `clientes`, não há preenchimento. Mitigação: 034-A só depois do 031-A; 034-B pode ir antes.
- **Resposta inventada** da IA (artigo ou acórdão) é risco profissional. Mitigação: só artigos do banco na Fundamentação; regra de citação da 019; eval com perguntas sem resposta nos artigos.
- **Dado de cliente na IA:** anexo e documento anonimizados (019). **Carga da norma** quebra se o Planalto mudar o HTML: o job falha com motivo, as normas antigas ficam.
- **Reverter:** cada parte é um PR; migration só para frente, então reverter o front e deixar as tabelas.

## Valor e medição

Tela existente, sem mudança visível (como a 030 e a 031).

- **Loop de valor:** peça a fazer → escolher modelo → dados da pasta entram sozinhos → revisar o que ficou `[marcador]` → finalizar e imprimir.
- **Hipótese:** com o preenchimento ligado à pasta da 031, a peça sai sem redigitar a qualificação.
- **Métrica principal:** tela igual ao NM ONE nos 4 estados, nas capturas do PR; depois, % de documentos sem `[marcador]` de qualificação.
- **Métricas de proteção:** zero chamada a Supabase; teste de tenant passando; zero citação de jurisprudência no eval da Fundamentação e da IA Jurídica.
- **Eventos (sem dado pessoal):** `documento_producao.gerado.v1` (modelo, marcadores faltando em número), `documento_producao.finalizado.v1`, `legislacao.consultada.v1` (encontrou ou não, quantos artigos), `ia_juridica.respondida.v1` (tokens, custo).
- **Linha de base:** primeira medição. **Comparar em:** 14 dias de uso.

## Como medir

Pelos eventos: documentos gerados por semana e marcadores faltando por documento; na Fundamentação, a taxa de "não encontrei" mostra norma faltando na carga.

## Critérios de aceitação

- Cada cenário de A a D vira teste (Go para regra, tenant e preenchimento; Vitest + MSW na tela).
- Eval das duas IAs: perguntas pedindo jurisprudência e perguntas fora dos artigos devolvem a recusa.
- `pnpm fronteira`, `scripts/trava-front.py` e as travas do CI passam; captura lado a lado com o NM ONE em cada PR.

## A DEFINIR (resumo para o Thiago)

1. **Central:** Produção Jurídica separada ou dentro do MinutoNM → **proposta:** separada, tela do NM ONE, reaproveitando chave, teto e anonimização do MinutoNM.
2. Provedor e chave das duas IAs (lá OpenAI `gpt-4o-mini`) → **proposta:** Anthropic com a `MINUTAS_ANTHROPIC_API_KEY` e o custo no teto da 023.
3. Agente de atendimento consulta a legislação (`consultar_legislacao`) → **proposta:** não nesta migração; só a equipe.
4. Biblioteca de teses (tabela sem aba na tela) → **proposta:** não entra; se voltar, vira material da base de conhecimento (022).
5. Quem cria e apaga modelo → **proposta:** equipe cria e edita; apagar só autor ou admin.
6. Marcadores sem campo no NM 2.0 (vara, tribunal, advogado) → **proposta:** tribunal pelo CNJ, vara como `[processo_vara]`, advogado responsável do cliente ou quem gera.
7. Documento finalizado edita → **proposta:** sim, como lá.
8. Exportar `.docx` com timbrado → **proposta:** fora; a tela só imprime.
9. Modelos de exemplo da migration de lá → **proposta:** não entram.
10. Carga das normas → **proposta:** dono da plataforma, na subida e mensal.
11. Guardar a conversa da IA Jurídica → **proposta:** não; só tokens e custo.
12. Documento aberto no contexto da IA → **proposta:** não, como a tela de hoje.
13. Edição simultânea do documento → **proposta:** 409 com "recarregue".


## Decisões de 05/11/2026 (Thiago: "segue com as propostas padrão nas decisões")

- **Protocolada:** a peça ganha o status `protocolada`, depois de `finalizado`, com a data `protocolada_em` gravada na transição (migration nova altera o CHECK; nunca editar a 0072). O cartão "Protocoladas" do painel da 042 conta esse status no período, e o "Protocolar" da linha da carteira (031-A/B) faz a transição.
