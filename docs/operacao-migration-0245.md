# Migration 0245 (importar do ClickUp por espaço): subir, conferir e voltar

Para quem opera a VPS. Comandos como root, salvo quando dito. Spec: `docs/specs/102-importar-clickup-por-espaco.md`.

## O que muda no banco

- `importacoes` ganha `espaco_ids`, `sincronizada_ate`, `previa`, `confirmada_em` e o estado `aguardando`.
- `importacoes_mapa` aceita também o tipo `espaco_membro`; `doc` e `pagina_doc`, da 0244, continuam.
- Tabelas novas: `importacoes_bloqueios`, `importacoes_bases`, `importacoes_conflitos` e `clickup_conexoes`.

Só acrescenta: a versão anterior da API funciona com ela aplicada. Roda numa transação só: ou entra inteira, ou nada muda.
Medido em 28/12/2026 com 200 mil linhas no mapa e 2 mil importações, numa máquina de desenvolvimento: cerca de 0,1 s para subir e
0,1 s para desfazer. Ao subir, `importacoes` e `importacoes_mapa` não respondem e `tenants` e `usuarios` não aceitam gravação. Ao desfazer,
as quatro não respondem, e o sistema inteiro espera, porque conferir o login lê `usuarios`. Se alguma transação longa segurar essas
tabelas, a migration desiste em 5 s e quem chegou depois dela espera junto.

## Antes de mesclar

O merge na `main` já aplica a migration (`scripts/atualiza-vps.sh`, a cada 2 min). Faça antes:

1. Backup na hora (o comando só volta quando termina):

```bash
systemctl start nm-backup.service && ls -lh /home/nm-backup/backups | tail -2
```

2. Conferência: restaura o último backup num banco descartável e compara as contagens. A última linha tem que ser `ok`.

```bash
systemctl start nm-restaura-teste.service; tail -1 /home/nm-backup/backups/restaura-teste.log
```

O servidor guarda só os 7 backups mais novos. Copie este para outro lugar se quiser mantê-lo por mais tempo.

3. Banco na 244, nenhuma importação rodando e nenhuma transação longa aberta (`244`, `0` e `0`). Outra versão: pare, porque este roteiro
não vale.

```bash
docker exec -i nm2-postgres-1 psql -U nm -d nm <<'SQL'
SELECT (SELECT max(version_id) FROM goose_db_version) AS versao_do_banco,
       (SELECT count(*) FROM importacoes WHERE estado IN ('na_fila', 'rodando')) AS importacoes_ativas,
       (SELECT count(*) FROM pg_stat_activity WHERE xact_start < now() - interval '5 seconds' AND datname = 'nm') AS transacoes_longas;
SQL
```

## Conferir depois

```bash
tail -3 /home/nm/nm2/.local/deploys.log
```

```bash
docker exec -i nm2-postgres-1 psql -U nm -d nm <<'SQL'
SELECT is_applied, tstamp FROM goose_db_version WHERE version_id = 245;
SELECT t, has_table_privilege('nm_app', t, 'SELECT, INSERT, UPDATE, DELETE') AS api_grava
FROM unnest('{importacoes_bloqueios,importacoes_bases,importacoes_conflitos,clickup_conexoes}'::text[]) AS t;
SELECT estado, count(*) FROM importacoes GROUP BY estado;
SQL
```

Certo: `ok` no log, uma linha com `t` na 245 e as quatro tabelas com `api_grava`. Se `nm_app` não existir, a API ainda usa o dono das
tabelas e a segunda consulta dá erro; nesse caso ignore-a.

**Se o deploy falhar na migration** (`falhou` no log, `lock timeout` em `journalctl --machine=nm@.host --user -u nm-atualiza -n 50`): nada
mudou no banco e a versão anterior continua no ar. O servidor tenta de novo em 2 min. Se repetir, ache a transação longa com o comando 3.

## Voltar, caminho 1: só o código

É o caminho normal: o banco fica com a 0245, sem uso.

**A versão anterior não tem prévia, escolha de espaços nem bloqueio de itens privados.** Uma importação ativa continuaria nela
gravando tudo, sem confirmação (o job mudou de nome para ela não pegar o que está na fila), e "Importar de novo" traria o workspace inteiro,
com Docs e anexos indo para a pasta do cliente. Por isso:

1. Pare as importações e apague os tokens do ClickUp (sem token, nenhuma versão importa):

```bash
docker exec -i nm2-postgres-1 psql -U nm -d nm -v ON_ERROR_STOP=1 -1 <<'SQL'
UPDATE importacoes SET estado = 'falhou', motivo = 'falha', atualizada_em = now() WHERE estado IN ('na_fila', 'rodando');
UPDATE importacoes SET token_cifrado = NULL WHERE token_cifrado IS NOT NULL;
DELETE FROM clickup_conexoes;
SQL
```

2. Reverta o PR (na sua máquina; ou o botão "Revert" no GitHub) e mescle o PR que ele abre:

```bash
gh pr revert 749
```

3. Espere o `ok` da versão revertida. Ela sobe pela troca azul-verde, sem queda:

```bash
tail -f /home/nm/nm2/.local/deploys.log
```

Avise a equipe para **não importar do ClickUp** até a versão nova voltar: colar um token na tela antiga importa sem as proteções.

O que esperava confirmação (`aguardando`) fica parado: a versão anterior não a roda, "Importar de novo" responde que falta token (mesmo
colando um), e ela não impede criar outra. Quando a versão nova voltar, o administrador cadastra o token de novo.

Para trazer a versão nova de volta, reverta o PR de reversão. Mesclar o mesmo branch outra vez não traz nada.

### Sem esperar a reversão (emergência)

Volta em segundos ao programa anterior, que fica no servidor até o próximo deploy. Só serve se o último deploy foi o da 0245. Faça o
passo 1 acima antes.

```bash
systemctl --machine=nm@.host --user stop nm-atualiza.timer
```

```bash
cd /home/nm/nm2/.local && atual=$(cat porta-no-ar) && antiga=$([ "$atual" = 8080 ] && echo 8082 || echo 8080)
systemctl --machine=nm@.host --user start "nm-api@$antiga"
curl -fsS --retry 60 --retry-delay 1 --retry-all-errors "http://127.0.0.1:$antiga/readyz" && curl -fsS "http://127.0.0.1:$antiga/version"
```

Só se o `/version` mostrar o commit anterior, troque o front (`ls -dt /home/nm/nm2/web/dist-*` lista as builds) e pare a versão nova:

```bash
runuser -u nm -- ln -sfn dist-COMMIT_ANTERIOR /home/nm/nm2/web/dist
systemctl --machine=nm@.host --user stop "nm-api@$atual"
systemctl --machine=nm@.host --user disable "nm-api@$atual"
systemctl --machine=nm@.host --user enable "nm-api@$antiga"
echo "$antiga" | runuser -u nm -- tee porta-no-ar
```

Depois mescle a reversão do PR e religue o timer. Ligado antes disso, o próximo merge põe a versão nova de volta.

```bash
systemctl --machine=nm@.host --user start nm-atualiza.timer
```

## Voltar, caminho 2: desfazer também o banco

Só se a 0245 em si atrapalhar. **Antes, o caminho 1 completo**: com o arquivo ainda na `main`, o servidor reaplica a migration no
deploy seguinte, e a versão nova da API não funciona sem as colunas.

1. Backup, como em "Antes de mesclar".

2. Confira se nenhuma migration posterior mexe nas mesmas tabelas. A última linha tem que ser a `0244_clicknm_importacao_vinculos.sql`:

```bash
cd /home/nm/nm2 && runuser -u nm -- git grep -lE 'importacoes|clickup_conexoes' origin/main -- 'api/migrations/*.sql'
```

Se houver outra depois, pare: este SQL devolve as regras da 0244 por cima das dela.

3. Monte o SQL a partir da última versão do arquivo antes da reversão. O último comando tem que mostrar `4`:

```bash
cd /home/nm/nm2 && f=api/migrations/0245_importacoes_por_espaco.sql
c=$(runuser -u nm -- git log origin/main --full-history --diff-filter=D --format=%H -1 -- "$f")
{ echo "SET lock_timeout = '5s';"; runuser -u nm -- git show "$c^:$f" | sed -n '/^-- +goose Down/,$p'
  echo "DELETE FROM goose_db_version WHERE version_id = 245;"; } > /root/desfaz-0245.sql
grep -c '^DROP TABLE' /root/desfaz-0245.sql
```

4. Rode. O `-1` põe tudo numa transação:

```bash
docker exec -i nm2-postgres-1 psql -U nm -d nm -v ON_ERROR_STOP=1 -1 < /root/desfaz-0245.sql
```

5. Confira: nenhuma linha na 245, tabela nova inexistente (vazio), e as tarefas e os Docs importados no lugar.

```bash
docker exec -i nm2-postgres-1 psql -U nm -d nm <<'SQL'
SELECT count(*) AS linhas_da_245 FROM goose_db_version WHERE version_id = 245;
SELECT to_regclass('clickup_conexoes') AS tabela_nova;
SELECT count(*) AS tarefas_importadas FROM tarefas WHERE origem = 'importacao';
SELECT count(*) AS docs_no_mapa FROM importacoes_mapa WHERE tipo IN ('doc', 'pagina_doc');
SQL
```

Não use `goose down-to 244`: ele desfaz também toda migration posterior à 0245. Com número menor é pior: apaga o mapa dos Docs (0244) e os
tokens e as bases do canal de conhecimento (0243). O `nm migrar` só sobe.

**Se falhar no meio:** nada mudou, porque a transação inteira volta. Com `lock timeout`, espere a transação longa acabar e rode o passo 4 de novo.
Com outro erro, pare e guarde a mensagem: o sistema segue funcionando na versão anterior com a 0245 aplicada.

| Perde | Não perde |
|---|---|
| Token cadastrado, prévias, bloqueios e conflitos | Espaços, pastas, listas, tarefas, comentários, anexos e Docs importados |
| Quais espaços cada importação escolheu e o marco do incremental: a próxima rodada relê tudo | O mapa que impede duplicar e o histórico de importações |
| O resumo que detecta mudança nos dois lados | Quem é membro de cada espaço |
| A anotação de quem o importador pôs no espaço: passa a contar como posto à mão | |

A que esperava confirmação vira `falhou`. Para reaplicar, reverta a reversão do PR: o deploy roda a 0245 outra vez.

Restaurar o backup é o último recurso: perde tudo o que o escritório fez depois dele.
