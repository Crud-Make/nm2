# 030 — Deploy sem queda na VPS (azul-verde)

- **Status:** aprovada pelo Thiago em 09/12/2026 ("deve ser blue green sem aplicação sair do ar"). Muda a 011 só em "Como atualiza".
- **Por quê:** o `atualiza-vps.sh` reiniciava a API no lugar: alguns segundos de 502 a cada merge, e um build ou
  migration quebrada deixava a versão nova sem aviso fácil de achar.

## Decisão

| Ponto | Decisão | Descartado |
|---|---|---|
| API | Duas cores do mesmo serviço, `nm-api@8080` e `nm-api@8082` (a 8081 é da Evolution). A nova sobe na porta livre, só segue depois do `/readyz` (60 s); então a antiga recebe SIGTERM (desligamento gracioso já existe) | Contêiner por versão, Kubernetes, segunda VPS: peça nova para 2 GB |
| Caddy | `reverse_proxy` com as duas portas, `lb_policy first` e checagem ativa no `/readyz`: o pedido vai para a que responde; na troca, segura até 10 s em vez de dar 502 | Recarregar o Caddy a cada deploy |
| Front | Build em `web/dist-<commit>`; `web/dist` vira link trocado por rename atômico. Guarda as 3 últimas | Apagar e mover a pasta (janela de 404) |
| Falha | Build, migration ou `/readyz` falhou: a cor nova para, a antiga segue no ar | — |
| Ver os deploys | `/version` devolve o commit no ar; `.local/deploys.log` tem uma linha por tentativa (data, commit, ok/falhou) | Painel novo |
| Migration | Roda antes da troca, com a versão antiga no ar: tem que ser compatível com ela (adicionar antes de usar; apagar coluna só no deploy seguinte) | — |

## Riscos

- Durante a troca (segundos), as duas cores rodam juntas: job periódico pode rodar duas vezes nesse intervalo.
- Migration incompatível derruba a versão antiga antes da troca; a regra acima é só disciplina, não trava.
- Voltar atrás: `ln -sfn dist-<commit> web/dist` e `systemctl --user start nm-api@<porta>` com o binário anterior.
