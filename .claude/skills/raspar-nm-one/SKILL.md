---
name: raspar-nm-one
description: Use para converter um módulo do NM ONE (a tela do Pedro, que vira o front do NM 2.0 pela decisão 015) em spec do NM 2.0 sem Supabase. Roda a raspagem por script (tabelas, rpc, edge functions, storage, login, arquivos acima de 250 linhas, com arquivo:linha), o consultor-nm-one tira as regras e a orquestradora monta a spec com Dados, Contrato e Front. Acione com "/raspar-nm-one", "raspar o módulo", "raspagem do NM ONE", "converter a tela do Pedro", "próximo módulo do NM ONE".
---

# Raspar o NM ONE

Thiago (29/10/2026): "a raspagem já faça uma skill seguindo as regras". A raspagem é **script**, igual toda vez; o
julgamento (o que vale trazer, como fica no NM 2.0) vem depois, do consultor e da spec. Spec e código seguem a
`entregar-feature`; esta skill termina na spec com status `migração do NM ONE` (sem esperar "aprovado", Thiago 01/11/2026).

Esta é para o **módulo inteiro**, tela incluída (decisão 015). Uma função solta do NM ONE dentro de tela que já
existe no NM 2.0 segue pela `trazer-do-nm-one`.

## Passos

1. **Clone atualizado**, fora do nm2 (o mesmo do `consultor-nm-one`): `$NMONE` se existir, senão `/tmp/nm-one`.
   Sem clone: `gh repo clone pedromirandamelo91-coder/nm-one /tmp/nm-one -- -q --depth 1`. Com clone: `git -C <pasta> status
   --short`; alteração local **não se descarta**: avisar o Thiago e parar. Limpo: `git -C <pasta> pull -q --ff-only`.
2. **Índice:** `python3 -I scripts/raspa-nm-one.py <pasta> > docs/produto/raspagem/INDICE.md`. Mostra cada rota com
   arquivos, linhas, arquivos acima de 250, tabelas, rpc e edge functions: é por ele que o Thiago escolhe a ordem.
3. **Módulo:** as rotas pedidas (uma tela e o seu detalhe andam juntos, ex.: `/audiencias /audiencias/:id`):
   `python3 -I scripts/raspa-nm-one.py <pasta> <rota>... > docs/produto/raspagem/<modulo>.md`.
   Nunca listar à mão; se o script errar, corrigir o script. A raspagem é o teto: a coluna Imports mostra o que é
   de outro módulo, e a seção "Tabela por variável" o que o script não resolve.
   Todo módulo entra (decisão 015, "o sistema todo migra"). A parte que cair no "Fora" de `docs/produto/features.md`
   (campanha em massa, prospecção ativa, WhatsApp não oficial, telefonia) vai para "Fora do escopo" da spec como
   pergunta ao Thiago, sem travar o resto do módulo.
4. **Lançar na mesma mensagem**, em segundo plano:
   - `consultor-nm-one` com o caminho da raspagem: para cada tabela escrita, rpc e edge function que **não** sai,
     a regra de negócio, casos de borda, validações, prompts e textos ao cliente, com `arquivo:linha`; e o que é
     só mock ou rascunho lá;
   - `consultor-meta`, só se o módulo tocar no WhatsApp ou no Instagram.
5. **Enquanto rodam**, cruzar com o NM 2.0: `docs/specs/`, `back/banco/migrations/` e `contrato/openapi.yaml`. Tabela ou
   regra que o NM 2.0 já tem (ex.: processos na 026, leads e caixa) vira referência, não se refaz.
6. **Escrever a spec** `docs/specs/NNN-<modulo>.md` pelo `_modelo.md`, status `rascunho`, com tudo que o passo 3 da
   `trazer-do-nm-one` pede ("Definição do dono" com as palavras do Thiago, `A DEFINIR`, cenários de falha de
   `rules/spec.md`, "Valor e medição") e mais estas quatro seções:
   - **Dados:** tabelas novas no padrão `rules/banco.md` (tenant, plural, `snake_case`), com a tabela do NM ONE de
     onde vem cada uma; o isolamento que lá era política de RLS passa a ser a query com tenant.
   - **Contrato:** as rotas que substituem cada leitura e escrita da raspagem, agrupadas por caso de uso (não uma por
     `.from`); edge function que fica vira caso de uso ou job do River; ação que a pessoa faz na tela também é
     ferramenta do agente (`x-agente`, decisão 007).
   - **Front:** os arquivos do NM ONE que entram no `web/src/features/<modulo>/`, os acima de 250 linhas já com a
     quebra proposta; os hooks que trocam `supabase` pelo cliente gerado do contrato; as rotas que passam do
     `react-router-dom` ao TanStack Router; o `supabase.auth` que vira a sessão do NM 2.0; e o import de outro
     módulo que passa a ir pela API (decisão 005).
   - **Fora do escopo:** o que a raspagem marcou como **sai** (UAZAPI, `ai-sales-agent`) e o que depende de outro
     módulo ainda não convertido.
7. **Mostrar ao Thiago** o resumo em 5 linhas, o caminho da spec e o tamanho (arquivos, tabelas, edge functions);
   marcar `- **Status:** migração do NM ONE`, abrir o PR dela e seguir na hora pela `entregar-feature` (`gate-spec.sh`).
   O `INDICE.md` e a raspagem do módulo vão no PR da spec, gerados de novo do commit do NM ONE daquele dia.

## Proibido

- Copiar código do NM ONE (nem tela, nem SQL, nem prompt literal sem dizer a fonte): entra a regra.
- Rodar o NM ONE contra o Supabase dele, escrever no repositório do Pedro ou descartar alteração no clone.
- Trazer o front de um módulo antes do backend dele no Go, ou afrouxar trava para a tela passar.
