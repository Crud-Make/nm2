# 094: falhas preexistentes da suíte Go (Fase 2, 20/12/2026)

Base: `ccb3eb7` (contém a `origin/main` `6a9fefe`), branch `feat/094f2-gate`. Banco: PostgreSQL 18 local, novo, migrado pelo `testebanco`.
Nenhuma falha foi resolvida com `t.Skip`, com rota tirada do gate ou com mudança de comportamento em produção.

## 1. `TestSecurityGateComSessao`: "closed pool", login 500 e panic

- **Sintoma.** Os subtestes falham com `criar usuário: closed pool` e o login dá 500. No fim, panic de nil pointer. A rota que cai
  muda a cada execução.
- **Causa.** O registro do gate em `api/internal/plataforma/servidor/rotas_plataforma_test.go:24` montava `painel.Caco` sem `Fontes`.
  Na rajada (`seguranca_sessao_test.go:106`), o `GET /v1/painel/bom-dia` com sessão admin válida chega a `Caco.Ver`, que chama `Gerar`,
  e `c.Fontes.Contar` num nil dá SIGSEGV (`api/internal/painel/bom_dia.go:145`, pilha `bom_dia_http.go:33`, `bom_dia.go:126`).
  Ao entrar em pânico, o `testing` roda os `Cleanup` antes de repanicar, e o `t.Cleanup(pool.Close)` de `testebanco.Pool`
  (`testebanco.go:45`) fecha o pool compartilhado. Os subtestes paralelos ainda vivos passam a ver "closed pool" e o login, 500.
  O sorteio do paralelismo decide quais caem. O registro sem Fontes entrou em `de0876f` (spec 093, Bom dia do Caco).
- **Impacto em produção.** Nenhum: `api/cmd/nm/rotas_bom_dia.go:30` passa `fontesBomDia`. O problema era só no teste. Enquanto ele
  existiu, porém, o gate de segurança inteiro deixou de valer como prova.
- **Feito.** `fontesDoGate`, umas fontes vazias no registro do gate (`rotas_plataforma_test.go`), no lugar do `fontesBomDia` do pacote `main`.
- **A 094 influencia?** Não.

## 2. `TestInventarioBateComRouter` e `TestSecurityGate`: `/v1/caco/suspender` e `/retomar`

- **Causa.** As rotas da spec 092 (`4669fb5`) existem em `api/cmd/nm/rotas_caco_emergencia.go`, mas não estavam registradas no gate do servidor.
- **Impacto em produção.** Nenhum. O gate não provava 401, 403 e 429 dessas duas rotas.
- **Feito.** Novo `rotas_caco_emergencia_test.go`. As duas rotas passam no gate sem sessão e no gate com sessão.
- **A 094 influencia?** Não.

## 3. `TestSecurityGate`: fábricas de tenant que faltavam (da `origin/main`)

- **Causa.** `PATCH`/`DELETE /v1/grupos-clientes/{id}` (`9b8cd49`, spec 092) e `POST /v1/documentos-producao/{id}/ajustar` (`59b0d48`,
  spec 093) entraram sem fábrica de "tenant A pedindo recurso do B".
- **Feito.**
  - Fábricas em `seguranca_tenant_rotas_novas_test.go`: `grupoClientesDoB` e `/ajustar` com `documentoProducaoDoB`.
  - As das rotas `/v1/historico/fotografias/{id}*` da 094, em `seguranca_tenant_historico_test.go`: `fotografiaHistoricaDoB`, uma
    fotografia sintética por SQL.
- **Pendente (contrato, da orquestradora).** O `requestBody` destas rotas não tem `example`:
  - `PATCH /v1/grupos-clientes/{id}`;
  - `PUT /v1/historico/fotografias/{id}/permissoes`;
  - `POST /v1/historico/fotografias/{id}/decisao`.

  Sem exemplo, o gate manda corpo vazio e recebe 400 (validação antes da busca) no lugar do 404 entre tenants. O 400 não vaza a
  existência do recurso, mas o isolamento dessas três rotas não fica provado enquanto o contrato não tiver o exemplo. O teste segue
  vermelho de propósito.

## 4. `internal/agente/analise`, `TestResponderEquipe_LeOsPaineis`: "ferramentas = 5"

- **Causa.** A spec 093 (`de0876f`) acrescentou `ler_bom_dia` a `analise.Ferramentas` (`analise.go`), e o teste fixava 4.
- **Impacto em produção.** Nenhum: era só teste velho.
- **Feito.** O teste compara com `len(Ferramentas)`.
- **A 094 influencia?** Não.

## 5. `internal/agente/tarefas`: `CriarTarefaFaltando`, `CriarTarefaCompleta` e `CriadaSobreviveAoErro`

- **Causa.** A spec 092 (`a48ae48`) passou `criar_tarefa_pela_conversa` para nível 3 (`conversa_ferramentas.go:40`). Sem portão no
  contexto vale `TetoPadrao` = 2 (`agente/equipe/nivel.go:20`), e o `barrar` nega com "acima do que o escritório liberou".
  - Os dois primeiros testes recebiam a negação.
  - O terceiro recebia a negação, o modelo seguia para a `Falha` e a tarefa não existia ("provedor indisponível").
- **Impacto em produção.** Nenhum: o Orquestrador liga o portão com o teto do tenant. É a trava intencional da 092, e o teste estava velho.
- **Feito.** Os testes rodam com `equipe.ComPortao(..., &equipe.Portao{Teto: equipe.NivelExecutivo})`, o mesmo padrão de
  `agente/controladoria/controladoria_test.go:51`. A trava continua coberta em `agente/equipe/nivel_test.go`.
- **A 094 influencia?** Não.

## 6. `internal/controladoria`: `TestClientes_ListaFiltraBuscaEPagina` e `TestClientes_CarteiraFiltraEIsola`

- **Causa.** O ambiente, não o código. `ListarClientes` ordena por `c.nome` (`controladoria/queries.sql`, `ORDER BY ... c.nome, c.id`).
  - O banco local deste PostgreSQL (conda) nasce com `datcollate = C.UTF-8`, que ordena byte a byte: "Bia, Carla, Davi, ana".
  - O banco do script oficial (`scripts/testa-go.sh`, imagem `pgvector/pgvector:0.8.1-pg18`, Debian) usa a colação de idioma, que dá
    "ana, Bia, Carla".
  - Num banco `LOCALE_PROVIDER icu ICU_LOCALE 'en-US'` os dois testes passam sem mudança.
- **Impacto em produção.** Só se o banco de produção for criado com colação C: aí a carteira sai com as maiúsculas antes das
  minúsculas. Com a imagem oficial, nenhum.
- **Feito.** Nada no teste.
- **Pendente.** Decidir se a ordem da carteira deve ser independente da colação (por exemplo, `ORDER BY lower(c.nome)` ou um
  `COLLATE` explícito). É mudança de comportamento, então fica para o dono da controladoria.
- **A 094 influencia?** Não.

## 7. `internal/controladoria`: `TestVincularImportados_*` (só com banco reaproveitado)

- **Causa.** E-mails fixos (`x@x.com`, `y@x.com`) num `usuarios.email` único global (`78c696f`). A segunda execução no mesmo banco dá 23505.
- **Impacto em produção.** Nenhum.
- **Feito.** E-mail `uuidv7()::text || '@x.invalid'`.

## Rotas da 094 ainda vermelhas no gate (entram na integração)

- `GET` e `POST /v1/historico/fotografias/{id}/revisao`: estão no contrato da Fase 2 (`ccb3eb7`) e ainda não foram implementadas
  (f2-revisao). Dão 404 em tudo e também quebram `TestInventarioBateComRouter` e `cmd/nm TestRegistroDeProducaoBateComContrato`.
- O exemplo de corpo de `permissoes` (PUT) e `decisao` (item 3) falta no contrato.

Prova depois da integração:

```
cd api && TEST_DATABASE_URL=<banco novo, colação en-US> go test ./internal/plataforma/servidor/ ./cmd/nm/ -count=1 \
  -run 'TestSecurityGate|TestInventarioBateComRouter|TestRegistroDeProducaoBateComContrato'
```

## 8. `internal/chat`, `TestChat_AvisoSemTexto` (instável, fora da 094)

Falhou uma vez na suíte inteira com `-p 4` (auditoria de QA de 20/12/2026) e passou 3 de 3 sozinho e na suíte com `-p 2`.
A 094 só regenerou o `models.go` do chat. Impacto: ruído na suíte; nenhum na 094.

## 9. Lint nas telas de conexões (de antes da 094)

`CartaoGoogle` (79 → 82 linhas), `Tabela` (42 → 47) e `LinhasProprias` (52) já passavam de 40 na `origin/main`;
a 094 somou de 3 a 5 linhas para montar o histórico. O lint não é gate do CI; a quebra das funções fica para a feature dona.
