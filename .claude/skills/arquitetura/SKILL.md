---
name: arquitetura
description: Use antes de escrever ou mudar código Go no api/ do NM 2.0 (feature nova, correção, melhoria do Caco, "onde coloco isto?", "essa arquitetura está certa?"). Diz em que pacote o código mora, quem pode chamar quem e os limites medidos por scripts/arquitetura.go, para o sistema não crescer sem controle. Para dividir o que já passou do limite, use a skill refatorar.
---

# Arquitetura do back

Thiago (29/12/2026): "não podemos apenas vibe codar, mas sim seguir regras e parâmetros."

O estilo do Go está em `.claude/rules/go.md` e os motivos nas decisões 004, 006 e 020. Aqui ficam o lugar do código e o tamanho dele.

## Passo a passo

1. **Meça o pacote** antes de escrever: `go run scripts/arquitetura.go <pacote>` (ex.: `orquestrador`, `agente/registros`).
2. **Escolha o lugar** pela tabela abaixo e consulte o gopls (`rules/documentacao-e-mcps.md`): o que já existe se reusa.
3. **Escreva.** O que ia passar do limite nasce fora, em subpacote ou tipo próprio.
4. **Meça de novo** antes do PR: `go run scripts/arquitetura.go` (cerca de 1 s). Branch que não saiu da `main`: `-base <branch>`.
5. `PIOROU` na saída: conserte ou escreva no PR, numa linha, por que ficou assim. É aviso, não trava.

## Limites

| O que se mede | Limite | Passou, o que fazer |
|---|---|---|
| Linhas da função | 40 | Dividir em etapas com nome |
| Complexidade da função (1 + cada `if`, `for`, `case`, `&&`, `\|\|`) | 15 | O mesmo; muitos `case` parecidos viram um mapa |
| Linhas do arquivo | 250 | Um arquivo por caso de uso |
| Arquivos no pacote | 40 | O assunto novo nasce em subpacote: `<módulo>/<assunto>/` |
| Métodos num tipo | 30 | O assunto novo nasce em tipo próprio, só com os campos que usa |
| Outros módulos que o pacote importa | 8 | Receber a função pronta do `cmd/nm`, ou publicar evento |

**Quem já passou do limite não pode piorar.** Ninguém para tudo para arrumar o antigo, mas nada novo entra nele.
Correção de bug que aumenta poucas linhas segue em frente, com a linha no PR.

As contas não incluem teste, código gerado nem linha em branco. Os três primeiros limites já eram do projeto; os três
últimos nasceram aqui, medidos no código de 29/12/2026. Mudou de ideia, mude em `scripts/arquitetura.go` e nesta tabela.

## Onde o código mora

| O que é | Onde |
|---|---|
| Regra de negócio, consulta ou comando | No módulo dono da tabela (`docs/esqueleto/modulos.md`), um arquivo por caso de uso |
| SQL | `queries.sql` do módulo dono, pelo sqlc; nunca escrito dentro do `.go` |
| Rota nova | Handler fino no módulo e registro em `cmd/nm/rotas_<modulo>.go` |
| Ligar um módulo no outro | `cmd/nm`, que só monta: sem regra e sem SQL |
| Cliente de serviço externo ou peça técnica comum | `internal/plataforma/<peça>` |
| Ferramenta nova do Caco | `internal/agente/<área>/`, no agente da área |
| Memória, internet, voz ou avaliação do Caco | Tipo ou subpacote próprio; o `orquestrador.Interno` não ganha método novo |

## Quem chama quem

- **Precisa da resposta agora:** função pública do módulo dono. **Pode ser depois:** evento na fila.
- **Mesma transação:** quem começou abre e passa o `tx` para a função do outro módulo.
- **Tabela de outro módulo:** nunca leia nem grave direto; peça ao dono.
- **Interface:** só na fronteira externa (Meta, modelo de IA) ou com duas implementações reais, declarada por quem usa.
- **Ciclo de importação:** é sinal de assunto no lugar errado. Mova o que é comum para o pacote de baixo, sem criar interface só para escapar.

## Pede decisão escrita antes (`docs/decisoes/`)

Dependência nova, fila, cache, serviço separado, módulo novo em `internal/` ou outro jeito de fazer algo que o projeto já faz.
