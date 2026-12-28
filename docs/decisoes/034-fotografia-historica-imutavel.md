# 034 — Fotografia histórica imutável e migrations que não apagam

- **Data:** 20/12/2026
- **Status:** aceita (Thiago, Fase 0 da spec 094 autorizada em 20/12/2026)

## Contexto

A spec 094 guarda o histórico do ClickUp como uma fotografia carregada de um arquivo (`base_historica_573_metadados.jsonl`).
O Thiago pediu: "Uma nova importação não poderá sobrescrever a fotografia original"; "O rollback não deverá eliminar
fotografias históricas nem registros de auditoria"; e que o rollback não comprometa "o controle de versões das
migrations". Credenciais "não poderão ser disponibilizadas ao CACO, indexadas ou registradas em logs".

O repositório tem gatilhos só `AFTER INSERT` (`0092_cria_barema.sql:113-120`), nenhum de imutabilidade, nenhum `REVOKE`
(uma só role de aplicação, dona das tabelas), e todas as migrations têm Down que desfaz. A regra já é "só para frente"
(`rules/banco.md:14`, decisão 003:25).

## Decisão

1. **Versão por arquivo.** Cada arquivo carregado é uma fotografia (`fotografias_historicas`), identificada pelo sha256
   (`UNIQUE (tenant_id, sha256)`). Arquivo novo cria versão nova; nenhuma carga altera versão anterior. Correção de dado
   histórico é fotografia nova, nunca `UPDATE`.
2. **Registro imutável no banco.** A tabela de registros da fotografia ganha gatilho `BEFORE UPDATE OR DELETE` por linha
   e `BEFORE TRUNCATE` por comando, que levantam exceção (`docs/referencia/postgres/plpgsql-trigger.md:41-43`).
   `RULE` está descartada (`boas-praticas-dont-do-this.md:88-89`); `REVOKE` não tem infraestrutura no repo. A tabela da
   fotografia (cabeçalho) não ganha gatilho: estado e referência mudam.
3. **Original separado da cópia de trabalho.** O arquivo original fica só cifrado em disco (`plataforma/cifra`, dado
   associado `historico-original|<tenant>|<fotografia>`), sem rota de leitura. O banco e o agente usam a cópia
   sanitizada; o hash dos bytes crus de cada linha prova o original sem guardá-lo.
4. **Migrations desta família:** Up idempotente (`IF NOT EXISTS`, `DROP TRIGGER IF EXISTS` + `CREATE`, CHECK com
   `DROP CONSTRAINT IF EXISTS` + `NOT VALID` + `VALIDATE`); Down roda sem erro e não apaga nada (`SELECT 1;` com o
   porquê). Um `goose down` só tira a versão de `goose_db_version`; o `up` seguinte reaplica sem erro e sem perder linha.
   Desfazer de verdade é migration nova (para frente) mais a chave liga/desliga da feature.

## Consequências

- O dono da tabela ainda consegue `DISABLE TRIGGER`; a garantia vale contra o código da aplicação, não contra quem opera
  o banco à mão.
- Apagar dado histórico (pedido de eliminação, LGPD) não tem caminho automático: é procedimento manual, autorizado e
  registrado, fora do código.
- O teste da migration sobe, grava, roda `DownTo` e `UpTo` e confere que linhas, hashes e auditoria continuam
  (padrão de `api/migrations/clicknm_importacoes_test.go`).
- O backup do servidor precisa incluir o diretório do original cifrado; a chave (`CHAVE_CIFRA`) não tem rotação hoje
  (decisão 013:16), e trocá-la exige recifrar em lote.
