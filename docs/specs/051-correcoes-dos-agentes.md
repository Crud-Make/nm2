# 051 — Correções dos agentes: Fechador calado, opt-out sem aviso, ferramenta sem rótulo

- **Status:** aprovada pelo Thiago em 05/11/2026 ("aprovado as 3, lança já")

## Definição do dono

- **Quem usa:** o escritório, pela Central de Avisos e pela aba Atendimentos (quem já usa os agentes hoje).
- **Por quê:** três falhas achadas no estudo `docs/produto/estudos/melhorar-agentes.md` (05/11): o Fechador cancela
  trabalho sem avisar ninguém, o opt-out de um contato trava uma leitura para sempre sem sinal, e ferramentas novas do
  agente aparecem com nome técnico cru na tela.
- **A ideia:** aplicar aos três casos o mesmo padrão que já existe em `leitor.go`/`aviso_cliente.go` (aviso crítico na
  Central + marcar como avisado), e completar o mapa de rótulos com um teste que não deixa passar ferramenta nova
  sem rótulo.
- **O que a pessoa vê:** aviso na Central quando o Fechador falha de verdade; leitura de contato bloqueado marcada
  (não mais "pendente para sempre" silenciosa); nome em português na aba Atendimentos para toda ferramenta do agente.

## Problema

- `back/internal/agente/operador.go:96-98`: chave recusada, recusa da IA (`ia.ErrRecusado`) ou JSON inválido cancelam
  o job do Fechador (`river.JobCancel`) sem abrir aviso; e as 5 tentativas esgotadas por outro erro também não
  avisam (sem `ultimaTentativa`, ao contrário de `leitor.go:78-80` e `aviso_cliente.go:78-80`). Resultado: minuta ou
  parecer que devia fechar nunca fecha, e ninguém no escritório sabe.
- `back/internal/agente/aviso_cliente.go:105-107`: contato bloqueado (opt-out) só loga `agente.aviso.pulado` e
  retorna; a leitura nunca é marcada como avisada, fica pendente para sempre sem aparecer em lugar nenhum.
- `web/src/features/agente/textos-dos-atendimentos.ts:48-61`: a tabela de rótulos cobre só 4 arquivos de ferramenta;
  `consultar_equipe`/`atualizar_consulta`/`fechar_consulta` (spec 021), `trocar_de_agente` (spec 029),
  `consultar_proxima_audiencia`/`marcar_item_preparo_audiencia` (spec 033), `gerar_link_agendamento` (spec 047),
  `cadastrar_candidato`/`agendar_entrevista`/`convidar_para_entrevista` (spec 048) caem no nome cru (`?? nome`,
  linha 61). O teste de hoje é uma lista fixa que não é conferida contra o registro real de ferramentas
  (`ferramentasConhecidas`, `agente/ferramentas.go:145`), então uma ferramenta nova pode entrar sem rótulo e sem o
  teste pegar.

## Comportamento esperado

**A. Fechador avisa em falha**

1. **Dado** o Fechador recebe `ErrChaveRecusada`, `ia.ErrRecusado` ou `errJSONInvalido` ao tentar gerar a minuta ou o
   parecer, **quando** o job cancela, **então** abre o mesmo aviso crítico que `leitor.go` abre hoje para o mesmo
   erro (um por escritório/caso enquanto aberto), citando o que não foi gerado.
2. **Dado** o Fechador esgota as 5 tentativas por qualquer outro erro, **quando** a última tentativa falha,
   **então** abre aviso "o fechamento não terminou", com o mesmo padrão de `ultimaTentativa` já usado em `leitor.go`
   e `aviso_cliente.go`.

**B. Opt-out marca e avisa**

3. **Dado** uma leitura de movimentação para um contato com opt-out ativo, **quando** o aviso ao cliente é pulado,
   **então** a leitura é marcada como avisada (não fica "pendente" para sempre) e abre um aviso informativo (não
   crítico) "o cliente está em opt-out, avise por fora" na Central, citando o processo.

**C. Toda ferramenta tem rótulo, e o teste garante**

4. **Dado** qualquer nome em `ferramentasConhecidas` (`agente/ferramentas.go:145`), **então** existe uma entrada
   correspondente em `textos-dos-atendimentos.ts` com texto em português.
5. **Dado** um novo nome de ferramenta registrado no backend sem entrada no mapa de rótulos, **quando** o teste
   `textos-dos-atendimentos.test.ts` roda, **então** ele falha citando o nome que falta (teste gerado a partir do
   registro real, não mais lista fixa).

## Fora do escopo

Generalizar o padrão de aviso para todo o pacote `agente` de uma vez (fica para quem achar o próximo caso); mudar o
texto do opt-out para o cliente (a regra "não insista" da spec 008 continua); tela nova — usa a Central já existente.

## Dados

Nenhuma tabela nova. Usa as tabelas e o módulo `aviso` já existentes.

## API

Nenhuma rota nova. Nenhuma mudança de contrato.

## Agente integrado

**Agentic Feature** parcial: é correção de comportamento de um agente que já executa sozinho (Fechador, Leitor). Não
ganha ferramenta nova; os três itens só fazem o agente avisar quando falha, em vez de falhar calado. O teste que
prova: cenários 1, 2 e 3 acima, cada um com um teste que força o erro e confere o aviso aberto.

## Riscos

Baixo: muda só caminho de erro e tela de rótulo. Se o aviso de opt-out virar crítico por engano, pode gerar ruído na
Central à toa — por isso o item 3 propõe aviso informativo, não crítico.

## Valor e medição

- **Loop de valor:** erro no Fechador ou no opt-out → aviso aparece na Central → equipe age → nada fica perdido
  calado.
- **Hipótese:** se o Fechador e o opt-out avisarem a Central, cai para zero o número de minutas/pareceres perdidos
  sem ninguém notar.
- **Métrica principal:** avisos abertos pelos três cenários novos, por semana (deve ser > 0 sempre que o erro
  ocorrer, nunca silencioso).
- **Métricas de proteção:** nenhum aumento de aviso crítico fora dos cenários 1 e 2.
- **Eventos:** reaproveita o evento de abertura de aviso já existente (`aviso.aberto.v1`), sem dado pessoal.
- **Linha de base:** hoje, zero avisos nesses três cenários (são silenciosos).
- **Comparar em:** 30 dias de uso — confirma que os avisos aparecem quando o erro ocorre de fato.

## Como medir

Teste automatizado de cada cenário (1 a 5) força o erro e confere o aviso/rótulo; em produção, contagem de avisos
abertos pelos três motivos novos na Central.
