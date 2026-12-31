# 002 — DevOps e testes

- **Status:** aprovada em 21/10/2026; o que diz do GitHub Actions foi substituído pela [041](041-ci-na-maquina.md)
- **Princípio:** "subiu, testou, passou, mesclou, próxima". A máquina local é modesta: o CI no GitHub
  Actions é quem testa. O que deixou o projeto anterior lento foi o tamanho (471 mil linhas de teste,
  `test:db` com 17 dos 18 minutos do CI), não a existência de testes.

## Testes e CI

| Ponto | Decisão |
|---|---|
| Onde roda | Lint, segurança, front e travas no GitHub Actions. O teste do Go roda na máquina (decisão 029) |
| Meta de tempo | CI do PR abaixo de 5 minutos, medido. Passou disso: dividir ou cortar antes de virar problema |
| O que se testa | Regra de negócio, contratos e gates. Sem teste de enfeite |
| Banco nos testes | Postgres de verdade, subido uma vez por execução; cada teste numa transação desfeita no fim |
| Pista rápida (todo PR) | Lint, testes, segurança, API Quality Gate |
| Pista lenta (toda noite) | Teste de carga (k6), ZAP, eval completo da IA, fuzzing longo |

## Auto-merge

- O job `auto-merge` é o último do `ci.yml` e só roda depois de todos os outros passarem.
- `scripts/pode-mesclar.sh` decide: só PR que mexe nas regras do projeto (CI, hooks, scripts, `AGENTS.md`)
  ganha a etiqueta `precisa-ok` e espera aprovação. Código, migration e contrato mesclam com o CI verde
  (mudado em 22/10/2026: o ok a cada PR virou o gargalo).
- Etiqueta `segurar`: desliga o auto-merge daquele PR.
- O agente implementador autônomo (futuro) nunca mescla sozinho.
- Feito no próprio CI porque o plano free não tem proteção de branch em repo privado
  (o auto-merge nativo mesclaria sem esperar o CI).

## Ambientes e deploy (quando houver código para subir)

| Ponto | Decisão |
|---|---|
| Servidor | VPS na Hostinger, de preferência com servidor no Brasil (LGPD). Contratar só quando a etapa 1 estiver pronta |
| Ambientes | `local` (Compose), `staging` (dados falsos; ZAP, k6, replay) e `produção` |
| Imagem | Uma imagem Docker por commit, construída uma vez no CI e promovida de staging para produção |
| Deploy | Compose + Caddy, blue-green: sobe a nova, espera `/readyz`, troca o destino, SIGTERM na antiga |
| Migrations | Passo separado antes do deploy; expandir e depois contrair |
| Rollback | Um comando: voltar para a imagem anterior |
| Backup | Diário, com restauração testada automaticamente |
| Segredos | GitHub Secrets e variáveis do servidor, nunca no repositório |
| Saúde | `/healthz`, `/readyz` e `/version` (commit no ar) |
| Alertas | Fila de falhas crescendo, webhook lento, disco cheio, backup falho |

## Suplentes

Kubernetes (k3s) e Terraform/OpenTofu quando houver mais de um servidor ou exigência de alta disponibilidade.
Banco gerenciado quando operar o Postgres pesar mais do que custa.
