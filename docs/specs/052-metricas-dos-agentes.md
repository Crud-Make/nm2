# 052 — Métricas dos agentes: 1ª resposta, acerto do conhecimento e veto por versão

- **Status:** aprovada pelo Thiago em 05/11/2026 ("aprovado as 3, lança já")

## Definição do dono

- **Quem usa:** o Thiago e quem administra o agente, na tela Agente (aba Atendimentos / Comparar versões).
- **Por quê:** a spec 018 promete medir 1ª resposta, acerto da base de conhecimento e veto por versão; hoje isso só
  existe como dado gravado (evento ou coluna), sem consulta nem tela — não dá para provar se o agente está
  funcionando bem, nem comparar uma versão de instruções com a outra.
- **A ideia:** 3 números novos nas telas que já existem (não cria tela nova): tempo médio até a 1ª resposta no
  Resumo dos atendimentos; taxa de acerto da base de conhecimento (nota ≥ limite) ali também; contagem de veto por
  tipo, por versão, na tela Comparar versões.
- **O que a pessoa vê:** no Resumo dos atendimentos (últimos 30 dias), dois números novos ao lado do que já existe:
  "tempo médio até a 1ª resposta" e "% de consultas ao material com resposta boa". Na tela Comparar versões, ao lado
  do diff de texto, uma tabela "vetos desta versão vs. da anterior", por tipo de veto.

## Problema

- **1ª resposta:** `back/internal/agente/atendimentos.go:118,123` grava os timestamps de entrada e de resposta por
  atendimento, mas nenhum resumo calcula a diferença nem agrega por período.
- **Acerto do conhecimento:** `back/internal/conhecimento/buscar.go:60-69` grava `Acertos`/`MelhorNota` por consulta,
  mas não existe rota nem tela que agregue isso.
- **Veto por versão:** `agente/resumo_atendimentos.go:46-50` (`VetosDoResumo`) agrega veto sem dimensão de versão;
  `comparacao-de-versoes.tsx:1-18` só compara o texto das instruções, nunca o número de vetos.

## Comportamento esperado

1. **Dado** atendimentos fechados nos últimos 30 dias com timestamp de entrada e de 1ª resposta gravados,
   **quando** o Resumo dos atendimentos é consultado, **então** mostra o tempo médio e a mediana até a 1ª resposta,
   em segundos.
2. **Dado** consultas à base de conhecimento feitas nos últimos 30 dias (fora de ensaio, ver spec 051→item 10 já
   corrigido), **quando** o Resumo é consultado, **então** mostra a % de consultas com `MelhorNota` acima do limite
   já usado pelo agente para considerar a resposta "boa" (mesmo limite do código de busca).
3. **Dado** duas versões de instruções do mesmo agente, **quando** a tela Comparar versões é aberta, **então**
   mostra, por tipo de veto, quantos vetos aconteceram em atendimentos de cada versão (contagem simples, não
   percentual — versões recentes têm menos atendimentos).
4. **Dado** nenhum atendimento, consulta ou veto no período, **então** os três números mostram "sem dado" em vez de
   0% ou gráfico vazio enganoso.

## Fora do escopo

Alerta automático quando uma métrica piora (fica para quando houver histórico suficiente para definir o que é
"piorou"); comparar métricas entre tenants; exportar métrica em CSV/PDF.

## Dados

Nenhuma tabela nova: os dados já existem (`atendimentos`, consultas ao conhecimento, vetos). A agregação é feita na
consulta, não em tabela nova — evita manter mais uma cópia que pode ficar desatualizada.

## API

- `GET /v1/agentes/{id}/resumo` (já existe, spec 024): adiciona campos `primeiraRespostaMedioSegundos`,
  `primeiraRespostaMedianaSegundos`, `conhecimentoPctBom` à resposta. `x-agente: nao` (consulta interna da tela, não
  ferramenta do agente).
- `GET /v1/agentes/{id}/comparar-versoes` (já existe, spec 024): adiciona `vetosPorTipo` por versão ao payload.
  `x-agente: nao`.

## Agente integrado

**Sem agente** — é tela de medição para quem administra o agente, não ação do agente sobre o cliente; não há
trabalho manual de atendimento envolvido (o motivo pedido em `rules/produto.md` quando a feature não traz agente).

## Riscos

Baixo: só leitura, agrega dado que já existe. Risco de custo de consulta se o período crescer muito — por isso fica
em 30 dias, como o Resumo já usa hoje.

## Valor e medição

- **Loop de valor:** administrador abre o Resumo ou Comparar versões → vê o número → decide manter, ajustar texto ou
  trocar de versão → contexto preservado na mesma tela.
- **Hipótese:** se o administrador vir 1ª resposta, acerto do conhecimento e veto por versão, ele troca de versão
  com base em dado, não em impressão.
- **Métrica principal:** número de trocas de versão de instrução que citam um desses três números como motivo
  (hoje não medido; linha de base "não sei dizer").
- **Métricas de proteção:** tempo de carregamento da tela Resumo/Comparar versões não piora de forma perceptível.
- **Eventos:** nenhum evento novo — é leitura agregada do que já é gravado.
- **Linha de base:** primeira medição, no dia em que a tela for ao ar.
- **Comparar em:** 30 dias de uso.

## Como medir

Teste automatizado confere a agregação (cenários 1 a 4) contra dados de teste; em produção, o Thiago olha a tela e
diz se o número bate com o que ele percebe no dia a dia.
