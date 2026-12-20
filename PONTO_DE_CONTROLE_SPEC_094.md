# Ponto de controle — Spec 094 (consulta estruturada do CACO)

Gravado em 20/12/2026, na pausa pedida pelo Thiago depois da Fase 2. Serve para outra sessão retomar deste ponto sem
depender da conversa anterior. Não há credencial, senha, token nem dado real de cliente neste documento.

**Situação:** Fases 0, 1 e 2 concluídas. **A Fase 3 NÃO foi iniciada e espera autorização expressa do Thiago.**
PR em rascunho, sem merge, sem deploy, sem acesso à produção, sem importação dos 573 registros reais.

## 1. Onde está

| Item | Valor |
|---|---|
| Repositório | `Crud-Make/nm2` |
| Branch | `claude/compassionate-goldberg-yofdny` (só este; nunca a `main`) |
| PR | [Crud-Make/nm2#729](https://github.com/Crud-Make/nm2/pull/729), **rascunho**, aberto |
| Último commit de código antes deste documento | `53c6586` (docs da auditoria); o commit deste documento vem logo depois (`git log -1`) |
| Tamanho | 47 commits à frente da `origin/main`, 217 arquivos, ~24,9 mil linhas |
| Backup da Fase 1 | tag local `backup-094-fase1-integracao` (não enviada) |
| Spec | [`docs/specs/094-consulta-estruturada-do-caco.md`](docs/specs/094-consulta-estruturada-do-caco.md) |
| Decisão | [`docs/decisoes/034-fotografia-historica-imutavel.md`](docs/decisoes/034-fotografia-historica-imutavel.md) |
| Validação da IA | [`docs/produto/094-validacao-ia.md`](docs/produto/094-validacao-ia.md) |
| Falhas que já existiam | [`docs/produto/094-falhas-preexistentes.md`](docs/produto/094-falhas-preexistentes.md) |
| Pendências técnicas | [`docs/produto/pendencias-tecnicas.md`](docs/produto/pendencias-tecnicas.md) (rotação da `CHAVE_CIFRA`) |

## 2. Objetivo e visão do CACO

O NM 2.0 é o CRM agêntico do escritório (WhatsApp e Instagram pela API oficial, multi-tenant); o **CACO** é o agente
que a equipe consulta. Até a 094 ele só tinha o RAG do acervo (specs 022 e 091): acha trechos parecidos, mas não conta,
não filtra e não agrupa. Perguntas como "quantas tarefas de benefício assistencial ficaram pendentes?" recebiam
estimativa com cara de número exato.

Visão do Thiago (20/12/2026): a consulta estruturada **complementa o RAG sem substituí-lo** e, no futuro, permite
consultas integradas sobre processos, prazos, tarefas, clientes, recebimentos e comercial. **A primeira implementação
cobre só os registros históricos do ClickUp**, fonte oficial `base_historica_573_metadados.jsonl` (no Drive do
escritório; nunca no repositório). A API atual do ClickUp não substitui o histórico.

Requisitos do dono: contagem determinística com deduplicação por ID; filtros por espaço, lista, status, responsável e
prazo; agrupamento e paginação; separação entre histórico e atual; rastreio até a fonte; isolamento por tenant e
respeito às permissões; ferramentas de leitura com parâmetros validados, sem SQL livre; auditoria de cada consulta;
classificador que separa busca semântica de consulta estruturada.

Conferência independente do Thiago sobre o arquivo real (Python, 20/12/2026): 573 registros, 573 IDs únicos, zero
duplicidades, 15 campos, 293.849 bytes, MD5 `fab299ff885076cb2d3b852a6bedc4a2`, SHA256
`024fa73496ff946a8e969bb19605cc2aec3e67f39c385b24bb3a079fddd5d425`; datas `MM/DD/YYYY hh:mm AM/PM (America/Sao_Paulo)`.

## 3. Decisões do Thiago (histórico)

| Quando | Decisão |
|---|---|
| Diagnóstico | Só leitura; nada de modificar arquivo, banco, commit, deploy ou produção |
| Revisão da spec | Fonte é o JSONL do Drive; fotografias versionadas e imutáveis; reconciliação por ID; permissões cumulativas; assinatura em cada número; chave liga/desliga; escalabilidade |
| Ajustes finais | Credenciais nunca chegam ao CACO, ao índice nem aos logs; original em armazenamento restrito e cópia sanitizada; permissão não identificada = restrita; cursor respeita mudança de permissão durante a consulta; rollback preserva histórico e auditoria; com a consulta desligada, o RAG não apresenta estimativa como contagem exata |
| Fase 0 | Só documentos (spec, decisão 034, contrato) no PR #729; sem arquivo real |
| Fase 1 | Cliente com processamento travado: histórico só para administradores, com isolamento entre escritórios. Drive direto fica para spec futura (v1 carrega por envio do arquivo). Rotação da `CHAVE_CIFRA` é pendência prioritária; a chave atual não muda e nenhum dado existente é tocado |
| Fase 2 | Cliente ou espaço inválido restringe; trava do cliente invalida a paginação (409); mesmo predicado em todos os caminhos; revisão auditável dos sanitizados; 422 sem fotografia; seletores no lugar de IDs digitados; CACO não inventa; testes com o modelo real preparados; lint e falhas antigas investigados; auditoria independente |
| Sempre | Respeitar escritório, espaço, área, cliente e direção cumulativamente; sem correspondência = restrito até validação do admin; contagem, agrupamento, candidatos e fontes não revelam o não autorizado; só branches isolados e dados sintéticos; mudança estrutural relevante pede autorização; o Thiago negou liberar `drive.google.com` na rede da sessão (não propor de novo) |

## 4. Arquitetura aprovada

- **Fotografia histórica imutável** (decisão 034): cada carga é uma versão; registros, fotografias e revisões têm gatilho
  que recusa UPDATE, DELETE e TRUNCATE (`recusar_alteracao_historica()`); correção vira fotografia nova. Migrations
  forward-only, Up idempotente, Down `SELECT 1;` (o rollback não apaga histórico nem auditoria).
- **Carga só pelo admin** (`POST /v1/historico/fotografias`): confere tamanho, MD5, SHA256, linhas, IDs únicos e as 15
  chaves contra o esperado; arquivo recusado devolve **422 `RelatorioRejeitado`** sem gravar nada.
- **Original e cópia:** o original fica cifrado em disco (`plataforma/cifra`, AAD com tenant, fotografia e finalidade,
  `os.OpenRoot`, permissão 0600); nenhuma rota o lê. O banco e o CACO só veem a **cópia sanitizada**; o que foi
  mascarado nasce `a_revisar`.
- **Permissões cumulativas** (`permissoes_registros_historicos`): espaço, área, cliente e direção, cada uma
  `identificada`, `liberada_admin` ou `nao_identificada`. Sem linha, ou com qualquer dimensão não identificada, só o
  admin vê. Cliente travado, inexistente ou excluído e espaço apagado ou fora dos visíveis restringem. Um só predicado
  SQL em contagem, agrupamento, valores de filtro, listagem, fontes e avisos.
- **Revisão dos sanitizados** (`GET/POST /v1/historico/fotografias/{id}/revisao`, migration 0235): o admin vê só a
  cópia mascarada; `liberar` ou `manter_restrito` com motivo; cada decisão gravada sem poder ser alterada, auditada, e
  sobe a versão das permissões.
- **Consulta do CACO** (`api/internal/agente/registros/`): ferramentas tipadas de contagem, agrupamento, valores de
  filtro e listagem, nas bases `historica` e `atual`; cada número vem com fotografia e assinatura. Cursor cifrado (AEAD,
  AAD `historico-cursor|<tenant>`) preso ao hash do escopo (papel, espaços, áreas, clientes travados e válidos) e à
  versão das permissões: qualquer mudança dá **409**.
- **Conferência da resposta:** número, responsável e prazo citados têm de estar no resultado das ferramentas, no papel
  certo; senão a resposta é trocada por uma montada pelo código. Resultado da ferramenta vai ao modelo marcado como dado
  não confiável.
- **Chave liga/desliga** (migration 0234, desligada por padrão): desligada, perguntas de contagem saem com o aviso de
  que o número não é contagem exata, em qualquer domínio do classificador.
- **Auditoria** em `consultas_agente_interno` (ferramenta, resultado, quantidades, fotografia, assinatura); motivo da
  revisão e valores de registro nunca vão para log ou auditoria.

## 5. Fases concluídas

- **Fase 0:** spec 094, decisão 034, proposta do contrato, conflitos de migration e dependências (PR #729 em rascunho).
- **Fase 1** (commit `747f107`, squash por causa do gitleaks): migrations 0231–0234, módulo `historico` (carga,
  integridade, sanitização, original cifrado, permissões, reconciliação, rotas), agente `registros` (cursor, assinatura,
  classificador, aviso do acervo, auditoria), tela em Conexões > Histórico do ClickUp.
- **Fase 2:** integração, correções, migration 0235, revisão dos sanitizados, seletores, 422 sem fotografia, conferência
  da resposta, testes integrados e com modelo real (preparado), teste no navegador, auditoria independente e correção
  dos achados.

## 6. Funcionalidades implementadas

| Rota ou peça | Quem | O que faz |
|---|---|---|
| `POST /v1/historico/fotografias` | admin | carrega o JSONL, confere integridade, sanitiza, guarda o original cifrado |
| `GET /v1/historico/fotografias` e detalhe | admin | lista e abre fotografias com o relatório |
| validar / tornar referência | admin | muda o estado da fotografia (com confirmação na tela) |
| `GET/PUT` permissões | admin | lista e define as quatro dimensões em lote, com versão e seletores |
| `GET/POST .../revisao` | admin | revisão auditável dos sanitizados |
| `.../reconciliacao` | admin | compara histórico, tarefas de hoje e acervo por ID, só leitura |
| chave do CACO | admin | liga e desliga a consulta estruturada |
| ferramentas do agente `registros` | CACO | contagem, agrupamento, valores de filtro, listagem, bases histórica e atual |
| Tela | admin | Conexões > Histórico do ClickUp: abas Relatório, Permissões, Revisão dos sanitizados, Reconciliação |

Rotas e esquemas exatos: `contrato/openapi.yaml`, caminhos `/v1/historico/*`.

## 7. Arquivos modificados (por área)

- **Banco:** `api/migrations/0231_cria_fotografias_historicas.sql`, `0232_cria_permissoes_registros_historicos.sql`,
  `0233_consultas_agente_interno_rastreio.sql`, `0234_caco_consulta_estruturada.sql`,
  `0235_cria_revisoes_registros_historicos.sql` e testes em `api/migrations/`.
- **Back histórico:** `api/internal/historico/` (71 arquivos: carga, integridade, `sanitizar*.go`, disco, permissões,
  revisão, reconciliação, consulta, cursor, assinatura, base atual, HTTP) e `historico/internal/db/`.
- **Back CACO:** `api/internal/agente/registros/` (conferência, colhedor, extenso, montagem, devolução marcada),
  `api/internal/orquestrador/` (classificador, aviso de contagem, auditor), `agente/acervo`, `agente/equipe`.
- **Outros módulos (queries que o histórico consome):** `controladoria` (clientes travados e válidos), `tarefa`
  (`TarefasAtuaisDoClickUp`, `DoMapa`, `Atual`), `conhecimento`, `plataforma/servidor` (gate de segurança).
- **Gerado:** os `models.go` de vários módulos (agenda, chat, financeiro etc.) mudam só pela regeneração do sqlc;
  `api/sqlc.yaml` ganhou o módulo `historico`.
- **Rotas:** `api/cmd/nm/rotas_historico.go` e testes em `api/cmd/nm/`.
- **Contrato:** `contrato/openapi.yaml` (rotas `/v1/historico/*`, `RelatorioRejeitado`, `RegistroEmRevisao`, exemplo no
  PATCH de grupos de clientes para o gate entre tenants).
- **Front:** `web/src/features/historico/` (36 arquivos), `web/src/features/conexoes/` (cartão do Drive, seção sem
  Drive), `web/src/app/router.tsx`.
- **Scripts e docs:** `scripts/eval-caco-registros.sh`, spec, decisão 034, docs de produto listados na seção 1.

Lista completa: `git diff --name-only origin/main...claude/compassionate-goldberg-yofdny`.

## 8. Resultados dos testes (20/12/2026, HEAD `53c6586`)

| Verificação | Resultado |
|---|---|
| Suíte Go completa (`go test -p 2 ./...`, banco PG18 novo com ICU) | **88 pacotes ok, nenhuma falha** |
| Pacotes da 094 (`historico`, `agente/registros`, `orquestrador`, `tarefa`, `controladoria`, `migrations`, `plataforma/servidor`, `cmd/nm`) | ok |
| `TestMatrizDeVazamento` (12 motivos × todos os caminhos) | ok; 6 mutações manuais na trava, todas pegas |
| Testes integrados com dados sintéticos (`TestIntegrado_*`) | ok: contagens, agrupamentos, filtros combinados, paginação, assinaturas, permissões, reconciliação, ambíguas, histórico × atual |
| `golangci-lint v2.14.0 --new-from-rev=origin/main ./...` | 0 apontamentos |
| gitleaks 8.30.1 sobre os commits do PR | nenhum vazamento |
| Front: `pnpm tipos`, `pnpm build`, `vitest` de `historico` e `conexoes` | ok; 10 arquivos, 33 testes |
| Teste no navegador (Playwright, admin sintético, claro e escuro) | carga, 422, validação, referência, permissões por seletor, revisão com motivo e confirmação, reconciliação, chave |
| Teste com o modelo real (`TestEvalCacoRegistrosComProvedor`) | **não rodou** (exige `NM_EVAL_CACO_CHAVE`; preparado) |

As capturas de tela ficaram no scratchpad da sessão anterior (efêmero, já perdido); para refazer, seção 12.

## 9. Falhas identificadas e corrigidas

Na integração e no navegador:
1. Panic "closed pool" no gate de segurança: teste montava `painel.Caco` sem fontes; o panic fechava o pool
   compartilhado. Não é bug de produção. Corrigido (`fontesDoGate`).
2. Registro com credencial mascarada nascia `a_revisar=false`. Corrigido, com teste.
3. Seção do histórico só aparecia com o Drive conectado. Corrigido.
4. `SubirVersaoPermissoes` nunca saía da versão 1: a segunda validação ou revisão dava 409 sempre (bug da Fase 1).
5. Teste integrado sem a fonte de clientes válidos (era o fail-closed funcionando).

Na auditoria independente (QA e segurança, agentes que não participaram da implementação):
6. Sanitização deixava passar `senha Abc@1`, `metadados.senha`, `Bearer`, `sk_live_`, `glpat-`, número JSON sob chave
   sensível, chave de objeto que é segredo. Agora olha o nome da chave, tem padrões novos, palavra sensível manda para a
   revisão e `clickup_id` com cara de segredo recusa a carga.
7. `manter_restrito` depois de `liberar` não escondia de novo. Agora volta `a_revisar=true` e invalida cursores.
8. Cliente `liberada_admin` furava a trava do cliente. Agora o `cliente_id` do mapa permanece e a trava vale sempre.
9. Base `atual` ignorava a trava do cliente. Agora a tarefa de hoje de cliente travado sai para quem não é admin.
10. Tela de permissões dizia "visível à equipe" para registro de cliente travado. Corrigido.
11. Conferência aceitava responsável de uma palavra, número no papel errado, número por extenso e prazo relativo.
12. Conteúdo dos registros entrava no modelo como texto confiável (prompt injection). Agora marcado como dado.
13. Com a chave desligada, o aviso de contagem só saía se o classificador escolhesse `registros`. Agora sai sempre.

Cada correção tem o teste que falhava antes e passa depois. Lint: os 13 apontamentos da 094 corrigidos. Migration
0234: teste de regressão (os 15 domínios aceitos, um inventado recusado).

## 10. Riscos e pendências remanescentes

- **Falhas que já existiam (fora da 094, em `094-falhas-preexistentes.md`):**
  - ordenação da `controladoria` quebra com collation C; risco em produção se o banco usar C;
  - `TestChat_AvisoSemTexto` instável em paralelo;
  - funções longas nas telas de conexões.
- **Conferência do CACO ainda não pega:**
  - conta derivada (soma, porcentagem);
  - "umas 30";
  - responsável citado sem gatilho ("Joana cuida disso");
  - "vence sexta";
  - número por extenso fora de frase de contagem ou acima de 999.

  Em todos esses casos o erro vai para o lado de recusar demais, nunca de mostrar o que é proibido. A lista completa
  está em `094-validacao-ia.md`.
- **Pontos de tela:**
  - "Por" e partes das permissões mostram o UUID do usuário, porque o contrato não traz o nome;
  - o seletor de cliente não mostra se o cliente está travado ou excluído.
- **Atomicidade do PUT:** a conferência de espaço e cliente no PUT de permissões roda fora da transação. O predicado
  da consulta ainda restringe; fechar de vez exige que as fontes recebam a `tx` (mudança na interface `Fontes`).
- **Migration 0234:** usa `NOT VALID` + `VALIDATE` na mesma transação, então não ganha nada no lock. O volume é
  pequeno.
- **Rotação da `CHAVE_CIFRA`:** pendência prioritária; a chave atual não foi alterada.

## 11. As quatro decisões que dependem do Thiago

1. **Hash sem sal da linha original** (`hash_linha_original`, migration 0231): é o sha256 dos bytes crus, guardado no
   banco. Quem lê o banco ou um backup descobre, por tentativa, uma senha curta ou PIN que foi mascarado. Proposta:
   trocar por HMAC com chave própria, ou deixar de guardar. **Recomendado decidir antes da Fase 3.**
2. **Trilha histórica das permissões:** `permissoes_registros_historicos` é mutável e guarda só a última validação; o
   histórico de quem mudou o quê fica só na auditoria. Decidir se vale uma tabela de eventos imutável.
3. **Critério de área na base atual:** a tarefa de hoje não tem área; `clientes.area` (cível, trabalhista…) não casa
   com `usuarios.areas` (jurídico, comercial…). Hoje a base atual filtra só por espaço e trava. Ligar os dois é regra
   nova.
4. **Cursor que invalida ao criar qualquer cliente:** o escopo inclui todos os clientes válidos, então criar um cliente
   dá 409 em paginações abertas. É seguro, mas incomoda; decidir se o escopo passa a usar só os clientes presentes na
   fotografia.

## 12. Reconstruir o ambiente de testes

Tudo local e sintético; nunca o arquivo real nem a produção. Valores de chave são gerados na hora e descartados.

1. **Checkout:**
   ```bash
   git fetch origin claude/compassionate-goldberg-yofdny
   git worktree add ../nm2-094 claude/compassionate-goldberg-yofdny
   ```
2. **Postgres 18 com pgvector:** preferir `scripts/testa-go.sh` (container descartável, decisão 029). Sem Docker, um
   PG18 local com socket próprio. A sessão anterior usou `/opt/pg18/bin`, dados em `/var/tmp/pg94/data`, porta 5434,
   rodando como `postgres`. Criar o banco **com ICU**, porque a collation C quebra dois testes da controladoria:
   ```bash
   psql -c "create database nm_teste template template0 locale_provider icu icu_locale 'en-US' locale 'C.UTF-8'"
   ```
3. **Suíte Go:**
   ```bash
   cd api && TEST_DATABASE_URL="postgres://postgres@/nm_teste?host=<socket>&port=<porta>" go test -p 2 ./...
   ```
   Go 1.27.3 com `GOTOOLCHAIN=local`; sqlc v1.31.1.
4. **Lint e segredos:**
   ```bash
   go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 run --new-from-rev=origin/main ./...
   ```
   ```bash
   gitleaks git --redact --no-banner --log-opts="origin/main..HEAD" .
   ```
   Credencial falsa em teste só por concatenação (`"AK"+"IA..."`), senão o gitleaks reprova o commit.
5. **Front:**
   ```bash
   cd web && pnpm install && pnpm gerar:api && pnpm gerar:ferramentas && pnpm tipos && pnpm build && npx vitest run src/features/historico src/features/conexoes
   ```
6. **Sistema no navegador:**
   - Banco dedicado, por exemplo `nm_navegador`.
   - Exportar `DATABASE_URL`, `ENDERECO=:8080` (o proxy do vite aponta para 8080), `MIDIA_DIR` numa pasta 0700 e
     `API_URL_PUBLICA=http://localhost:8080`.
   - Gerar na hora `CHAVE_CIFRA`, `CPF_CHAVE` e `MIDIA_CHAVE_URL` (`head -c 32 /dev/urandom | base64`), num arquivo
     0600 fora do repositório.
   - Os segredos de Meta e Microsoft levam valores de teste.
   - Subir:
     ```bash
     go build -o nm ./cmd/nm
     ./nm migrar
     ./nm criar-admin -email admin@escritorio-sintetico.invalid -nome "Admin Sintético" -escritorio "Escritório Sintético"
     ./nm servidor
     ```
     Depois, no `web/`:
     ```bash
     pnpm dev --port 5194
     ```
   - Senha do admin: gerada na hora, nunca gravada no repositório.
7. **Dados sintéticos:**
   - Pela API (`/v1/sessao`, `/v1/clicknm/espacos`, `/v1/clientes`), criar os espaços Previdenciário, Trabalhista e
     Diretoria (privado) e três clientes fictícios.
   - Gerar um JSONL de 20 linhas com as 15 chaves do arquivo real e IDs `sin001`…`sin020`. Colocar uma credencial falsa
     montada por concatenação em `metadados_parciais` (sin005) e outra no `titulo` (sin009).
   - Carregar em Conexões > Histórico do ClickUp; o MD5 errado deve dar 422.
8. **Teste com o modelo real (ambiente autorizado):**
   ```bash
   NM_EVAL_CACO_CHAVE=<chave de teste> scripts/eval-caco-registros.sh
   ```
   Usa chave de teste, nunca a de produção. O script recusa banco que não seja local.

## 13. Próximos passos

**Fase 3 — validação local com o arquivo real** (espera autorização; antes, decidir a seção 11, item 1):
- Baixar o JSONL num diretório restrito fora do repositório e conferir MD5 e SHA256 contra a seção 2.
- Carregar num banco local descartável:
  - a carga deve reproduzir 573 · 573 · 0 · 15 · 293.849 bytes;
  - os 573 ficam visíveis só ao admin;
  - a reconciliação sai sem alterar nada.
- Comparar umas 10 combinações de filtro, fixadas antes, com a contagem em Python do Thiago.
- Rodar o teste com o modelo real.
- Apagar o banco e o arquivo local no fim; nada entra no repositório.

**Fase 4 — produção (autorização à parte):**
- Merge do PR #729 pelo Thiago.
- Deploy com a chave **desligada**.
- Migrations 0231–0235.
- Carga do arquivo real pela tela, conferência do relatório.
- Validação das permissões em lote e revisão dos sanitizados.

**Fase 5 — ligar e acompanhar (proposta; a spec não define, o Thiago decide):**
- Ligar a chave para o escritório.
- Acompanhar a auditoria das consultas `registros`, as trocas por resposta montada e as perguntas mal classificadas.
- Tratar os pontos de tela da seção 10.
- Depois, estender a consulta estruturada às bases atuais (processos, prazos, clientes, recebimentos, comercial), cada
  uma com spec própria.

## 14. Como uma nova sessão retoma daqui

1. Ler `AGENTS.md` e as regras em `.claude/rules/`, depois este documento, a seção "Fase 2" da spec 094 e a decisão 034.
2. Criar worktree próprio a partir do branch `claude/compassionate-goldberg-yofdny` (seção 12, passo 1). Não trabalhar
   na `main` nem em worktree de outra sessão.
3. Conferir o estado:
   ```bash
   git log --oneline -3
   ```
   ```bash
   gh api repos/Crud-Make/nm2/pulls/729 --jq '.draft,.state'
   ```
   O esperado é `true` e `open`.
4. **Não fazer nada da Fase 3 sem a frase de autorização do Thiago.** Se ele autorizar, perguntar antes (ou seguir a
   resposta dele) sobre as quatro decisões da seção 11.
5. Proibido em qualquer caso:
   - merge na `main`;
   - deploy;
   - acesso à produção;
   - importar os 573 registros no repositório;
   - gravar credencial em arquivo, log ou chat;
   - trocar a `CHAVE_CIFRA`;
   - usar a API atual do ClickUp no lugar do histórico;
   - propor de novo a liberação de `drive.google.com` na rede.
6. Trabalho de código segue `.claude/rules/orquestracao.md`: a sessão principal orquestra e lança agentes por
   fronteira, cada um no próprio worktree. Commits levam o trailer da sessão e nenhum id de modelo.
7. Ao terminar cada fase: relatório (o que mudou, testes rodados e não rodados, riscos) e esperar a próxima autorização.
