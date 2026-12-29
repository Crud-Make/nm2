---
name: arquitetura-front
description: Use antes de escrever ou mudar código em web/ do NM 2.0 (tela nova, correção, ajuste de componente, "onde coloco isto?", "esse componente está grande?", dividir ou refatorar tela). Diz em que pasta o código mora, onde o estado fica, como a tela busca dado e carrega, e os limites medidos por `pnpm arquitetura`. Para o Go, use a skill arquitetura.
---

# Arquitetura do front

Thiago (29/12/2026): "não podemos apenas vibe codar, mas sim seguir regras e parâmetros."

O nome é **arquitetura modular por funcionalidade** (*feature-based*), no modelo do Bulletproof React; o back é o par dela, um
monólito modular. Os motivos e as fontes estão na decisão 005. O visual está em `rules/telas.md`. Aqui ficam o lugar do código e o tamanho dele.

## Passo a passo

1. **Meça a pasta** antes de escrever, em `web/`: `pnpm arquitetura <feature>` (ex.: `chat`, `minutonm/componentes`).
2. **Escolha o lugar** pelas tabelas abaixo. Procure antes em `src/ui/` e na própria feature: o que já existe se reusa.
3. **Escreva.** O que ia passar do limite nasce fora, em componente, hook ou função própria.
4. **Meça de novo** antes do PR: `pnpm arquitetura` (cerca de 4 s, já com as fronteiras). Branch que não saiu da `main`: `-base <branch>`.
5. `PIOROU` ou violação de fronteira na saída: conserte ou escreva no PR, numa linha, por que ficou assim. É aviso, não trava.

## Limites

| O que se mede | Limite | Passou, o que fazer |
|---|---|---|
| Linhas da função em `.ts` (hook, regra) | 40 | Dividir em etapas com nome |
| Linhas da função em `.tsx` (o componente leva a marcação junto) | 60 | Separar um pedaço da tela que tenha nome próprio |
| Complexidade da função | 15 | Tirar a decisão do meio da marcação e pôr numa função pura; muitos `case` viram um mapa |
| Linhas do arquivo | 250 | Um componente principal por arquivo |
| Imports no arquivo (fora o `router.tsx`) | 15 | A tela está juntando assuntos demais: dividir por assunto |
| Arquivos numa pasta | 40 | O assunto novo nasce em subpasta: `componentes/<assunto>/` |
| `useState` num arquivo | 5 | Juntar o que muda junto, calcular o que dá para calcular, levar para a URL ou para um hook |

Teste: 80 linhas por função e 400 por arquivo. Linha em branco e comentário não contam. Os limites moram no `web/.oxlintrc.json`
(os de pasta e `useState`, no `web/scripts/arquitetura.mjs`): mudou de ideia, mude lá e nesta tabela.

**Quem já passou do limite não pode piorar.** Ninguém para tudo para arrumar o antigo, mas nada novo entra nele.
Dividir não é espalhar: se o pedaço novo precisa de muitas propriedades para funcionar, o corte está no lugar errado.
Passe o conteúdo pronto (`children`) ou mova o estado junto.

## Onde o código mora

| O que é | Onde |
|---|---|
| Tela e pedaço de tela | `features/<feature>/componentes/`, com subpasta por assunto |
| Buscar e gravar dado | `features/<feature>/api/`: chave, `queryOptions` e o hook juntos; o componente nunca chama `fetch` nem `cliente` |
| Regra pura da tela (formatar, agrupar, validar, decidir) | Um `.ts` sem React na feature, com teste ao lado |
| Rota e busca da URL | `app/rota*.tsx`; o componente da rota, que junta as features, em `app/telas/` |
| Peça visual sem regra, usada por duas features | `ui/` |
| Regra de negócio, permissão e cálculo que vale dinheiro ou prazo | No Go, nunca só no front |

Mão única: `app` → `features` → `ui`, `api`, `tempo-real`. Uma feature não importa outra: a rota junta as duas.
De fora, só pela `index.ts` da feature, que exporta por nome, sem `export *`. Dentro da feature, importe o arquivo direto, nunca a própria `index.ts`.
Código nasce perto de quem usa e só sobe para `ui/` quando a segunda feature precisar.

## Onde o estado mora

Pare na primeira que servir:

1. **Dá para calcular** com o que já existe? Calcule ao desenhar; não é estado.
2. **Veio do servidor?** Fica no TanStack Query. Não copie para `useState`; a exceção é o rascunho de formulário.
3. **Precisa sobreviver a recarregar ou ir num link** (filtro, aba, página, item aberto)? Vai na URL, lida no `validateSearch`.
4. **Só este pedaço usa?** `useState` nele. Irmãos também usam? Sobe para o pai comum.
5. **Muitos estados mudam juntos?** `useReducer`, com situações que se excluem num tipo só (`{ situacao: "enviando" } | { situacao: "erro"; motivo: string }`), não vários `boolean`.
6. **Muitos níveis abaixo precisam?** Primeiro `children`; contexto só se não resolver. Store global pede decisão nova.

## Dado do servidor

- `queryOptions` junta chave e função num lugar só; o hook, a rota e a invalidação usam o mesmo objeto.
- A chave leva tudo que muda o resultado (filtro, página, id).
- Gravou: `invalidateQueries` pela chave de cima. A resposta já traz o objeto inteiro: `setQueryData`.
- Fora do hook, `queryClient.query(opcoes)`; `ensureQueryData`, `fetchQuery` e `prefetchQuery` estão depreciados na versão instalada.

## Efeito

`useEffect` só para falar com o que está fora do React (conexão, relógio, microfone, foco). Cada efeito cuida de uma coisa e desfaz o que abriu.
Não serve para calcular dado, reagir a clique, buscar dado da API nem zerar estado (troque a `key`).

## Tela e rota

- **Toda tela baixa só quando a rota abre.** O arquivo da rota fica com `path`, `validateSearch` e `beforeLoad`; o componente mora em
  `app/telas/<rota>.tsx` e entra por `component: lazyRouteComponent(() => import("./telas/producao"), "RotaProducao")`.
  Dentro dele, `getRouteApi("/autenticada/producao-juridica")` lê a busca e a sessão; importar o arquivo da rota vira ciclo.
- Um `import` comum da tela em `router.tsx`, `rota*.tsx`, `layout.tsx` ou `cabecalho.tsx` traz a feature de volta para a abertura.
  Confira no `pnpm build`: o `index-*.js` tem cerca de 500 kB.
- Parte pesada que só aparece por clique: `lazyRouteComponent` com `<Suspense>` próprio em volta (exemplo: `telas/conexoes/`).
  Sem o `Suspense`, a página inteira some enquanto baixa.
- CSS de feature: nome de classe e de `@keyframes` só dela. A ordem dos arquivos depende da tela que a pessoa abriu primeiro.
- Biblioteca pesada (PDF, Word, gráfico) entra por `import()` na hora do uso.
- Toda tela tem carregando, vazio, erro e com dados. Erro inesperado cai no `ErroDaRota`.
- Componente nunca é declarado dentro de outro. `memo`, `useMemo` e `useCallback` só com lentidão medida.
- Tipo da API sai do contrato. Dado de fora chega como `unknown` e é validado; sem `any`, `as unknown as` nem `enum`.
- Campo com rótulo ligado, botão que é `button`, erro com `role="alert"`. O teste procura por papel e rótulo, como a pessoa faz.

## Refatorar uma tela

Uma coisa por PR e sem mudar o que a pessoa vê. Meça, confira se há teste do comportamento, tire primeiro a regra pura, depois os
dados, depois os pedaços da tela, e meça de novo. Confira antes se há PR aberto no mesmo arquivo.

## Pede decisão escrita antes (`docs/decisoes/`)

Dependência nova, store global, outro jeito de buscar dado, outra biblioteca de tela ou outra organização de pastas.
