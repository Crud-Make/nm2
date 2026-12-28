package migrations

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pressly/goose/v3"
)

// A 0245 com dados de dois escritórios: sobe sem perder nada, aceita os comandos da versão antiga da API, desce com as
// tabelas novas cheias para um esquema igual ao da 0244 e sobe de novo.

type banco0245 struct {
	*testing.T
	conn *pgx.Conn
	p    *goose.Provider
	// tenant, usuario e, por estado, a importação do A; do B, só tenantB e a concluída dele.
	tenant, usuario, tenantB, doB string
	imp                           map[string]string
}

func novoBanco0245(t *testing.T) banco0245 {
	t.Helper()
	url := esquemaIsolado(t)
	b := banco0245{T: t, conn: conectar(t, url), p: provedorDeTeste(t, url), imp: map[string]string{}}
	b.ate(244)
	b.tenant, b.tenantB = inserir(t, b.conn, sqlTenant), inserir(t, b.conn, sqlTenant)
	b.usuario = inserir(t, b.conn, sqlUsuario, b.tenant)
	const sqlImportacao = `INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome, estado, motivo, cursor, progresso,
		relatorio, token_cifrado, iniciada_em, concluida_em, indexar_no_caco) VALUES ($1, 'clickup', '9001', 'Escritório', $2, $3, $4,
		'{"fase":"tarefas"}', '{"falhas":[]}', $5, now(), CASE WHEN $2 = 'concluida' THEN now() END, $2 = 'concluida') RETURNING id`
	b.imp["concluida"] = inserir(t, b.conn, sqlImportacao, b.tenant, "concluida", nil, `{"fase":"fim"}`, []byte("tk1"))
	b.imp["falhou"] = inserir(t, b.conn, sqlImportacao, b.tenant, "falhou", "falha", `{"fase":"docs","doc":"d1","arquivados":true}`, nil)
	b.imp["rodando"] = inserir(t, b.conn, sqlImportacao, b.tenant, "rodando", nil, `{"fase":"vinculos","tarefa":"x1"}`, []byte("tk2"))
	b.imp["na_fila"] = inserir(t, b.conn, sqlImportacao, b.tenantB, "na_fila", nil, nil, []byte("tk3"))
	b.doB = b.imp["na_fila"]
	for _, tenant := range []string{b.tenant, b.tenantB} {
		imp := b.imp["concluida"]
		if tenant == b.tenantB {
			imp = b.doB
		}
		tarefa := inserir(t, b.conn, `INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo)
			VALUES ($1, 'Petição', 'importacao', 'abc', 'Importada do ClickUp') RETURNING id`, tenant)
		b.exec(`INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
			SELECT $1, 'clickup', tipo, 'x1', CASE WHEN tipo = 'tarefa' THEN $2::uuid ELSE uuidv7() END, $3
			FROM unnest('{espaco,pasta,lista,status,campo,opcao,tag,tarefa,checklist,item_checklist,comentario,anexo,tipo_tarefa,
				tempo,meta_pasta,meta,meta_alvo,doc,pagina_doc}'::text[]) AS tipo`, tenant, tarefa, imp)
	}
	return b
}

// ate sobe ou desce até a versão.
func (b banco0245) ate(versao int64) {
	b.Helper()
	atual, err := b.p.GetDBVersion(b.Context())
	if err == nil && atual > versao {
		_, err = b.p.DownTo(b.Context(), versao)
	} else if err == nil {
		_, err = b.p.UpTo(b.Context(), versao)
	}
	if err != nil {
		b.Fatalf("ir para %d: %v", versao, err)
	}
}

func (b banco0245) exec(sql string, args ...any) int64 {
	b.Helper()
	tag, err := b.conn.Exec(b.Context(), sql, args...)
	if err != nil {
		b.Fatalf("%s: %v", sql, err)
	}
	return tag.RowsAffected()
}

// recusa confere que o comando cai na restrição.
func (b banco0245) recusa(restricao, sql string, args ...any) {
	b.Helper()
	_, err := b.conn.Exec(b.Context(), sql, args...)
	pe, ok := errors.AsType[*pgconn.PgError](err)
	if !ok || !strings.Contains(pe.ConstraintName, restricao) {
		b.Errorf("%s: %v, queria %s", sql, err, restricao)
	}
}

func (b banco0245) texto(sql string, args ...any) string {
	b.Helper()
	var s pgtype.Text
	if err := b.conn.QueryRow(b.Context(), sql, args...).Scan(&s); err != nil {
		b.Fatalf("%s: %v", sql, err)
	}
	return s.String
}

// esquema descreve colunas (na ordem, sem contar as apagadas), restrições, índices, gatilhos e permissões do teste.
func (b banco0245) esquema() string {
	b.Helper()
	return b.texto(`SELECT string_agg(l, E'\n' ORDER BY l) FROM (
		SELECT concat_ws(' ', 'coluna', table_name,
			row_number() OVER (PARTITION BY table_name ORDER BY ordinal_position), column_name, data_type, is_nullable, column_default) AS l
		FROM information_schema.columns WHERE table_schema = current_schema()
		UNION ALL SELECT concat_ws(' ', 'restrição', conrelid::regclass, conname, pg_get_constraintdef(oid), convalidated)
		FROM pg_constraint WHERE connamespace = current_schema()::regnamespace
		UNION ALL SELECT 'índice ' || indexdef FROM pg_indexes WHERE schemaname = current_schema()
		UNION ALL SELECT 'gatilho ' || pg_get_triggerdef(g.oid) FROM pg_trigger g JOIN pg_class c ON c.oid = g.tgrelid
		WHERE c.relnamespace = current_schema()::regnamespace AND NOT g.tgisinternal
		UNION ALL SELECT concat_ws(' ', 'tabela', relname, relkind, relowner::regrole, relacl) FROM pg_class
		WHERE relnamespace = current_schema()::regnamespace) AS x`)
}

// dados é o retrato das linhas da 0244; o impede que a 0245 anota no cursor sai da comparação.
func (b banco0245) dados() string {
	b.Helper()
	return b.texto(`SELECT string_agg(l, E'\n' ORDER BY l) FROM (
		SELECT jsonb_set_lax(to_jsonb(i) - ARRAY['espaco_ids', 'sincronizada_ate', 'previa', 'confirmada_em'], '{cursor}',
			i.cursor - 'impede')::text AS l FROM importacoes i
		UNION ALL SELECT to_jsonb(m)::text FROM importacoes_mapa m
		UNION ALL SELECT to_jsonb(t)::text FROM tarefas t) AS x`)
}

func TestImportacoes0245_SobeEDesceComDados(t *testing.T) {
	b := novoBanco0245(t)
	esquema, dados := b.esquema(), b.dados()
	b.ate(245)
	depois := b.esquema()
	if b.dados() != dados {
		t.Fatal("o Up mudou dados da 0244")
	}
	if n := b.texto(`SELECT count(*)::text FROM importacoes WHERE espaco_ids = '{}' AND sincronizada_ate IS NULL AND previa IS NULL
		AND confirmada_em IS NULL`); n != "4" {
		t.Fatalf("importações com os valores padrão: %s, queria 4", n)
	}
	if e := b.texto(`SELECT string_agg(estado, ',' ORDER BY estado) FROM importacoes WHERE cursor ? 'impede'`); e != "falhou,rodando" {
		t.Fatalf("impede em %q, queria só as não concluídas com cursor", e)
	}
	b.encherTabelasNovas()
	b.ate(244)
	if d := diferenca(esquema, b.esquema()); d != "" {
		t.Fatalf("esquema depois do Down diferente do da 0244:\n%s", d)
	}
	aguardava := b.texto(`DELETE FROM importacoes WHERE workspace_id = '9002' RETURNING estado || ' ' || motivo || ' ' || encode(token_cifrado, 'escape')`)
	if aguardava != "falhou falha tk4" {
		t.Fatalf("a que aguardava desceu como %q", aguardava)
	}
	if d := diferenca(dados, b.dados()); d != "" {
		t.Fatalf("dados depois do Down:\n%s", d)
	}
	b.ate(245)
	if d := diferenca(depois, b.esquema()); d != "" {
		t.Fatalf("esquema do segundo Up diferente do primeiro:\n%s", d)
	}
}

// encherTabelasNovas grava uma linha em cada tabela da 0245, um espaco_membro e uma importação aguardando.
func (b banco0245) encherTabelasNovas() {
	b.Helper()
	imp := inserir(b.T, b.conn, `INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome, estado, previa, espaco_ids, token_cifrado)
		VALUES ($1, 'clickup', '9002', 'W', 'aguardando', '{"itens":[]}', '{7001}', 'tk4') RETURNING id`, b.tenant)
	b.exec(`INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
		VALUES ($1, 'clickup', 'espaco_membro', '7001:u', $2, $3)`, b.tenant, b.usuario, imp)
	b.exec(sqlBloqueio, b.tenant, imp, "tarefa", "t1", "privado")
	b.exec(sqlBase, b.tenant, "t1", "{}")
	b.exec(sqlConflito, b.tenant, imp, "t1", b.usuario, nil)
	b.exec(sqlConexao, b.tenant, "abcd", b.usuario)
}

// O git juntou sem conflito dois CHECKs do mapa que se substituem: o da 0244 (doc e pagina_doc, spec 100) e o da 0245
// (espaco_membro). Com a 0245 aplicada valem os três; o Down só tira o dela.
func TestImportacoes0245_MapaAceitaDocEEspacoMembro(t *testing.T) {
	b := novoBanco0245(t)
	b.ate(245)
	for _, tipo := range []string{"doc", "pagina_doc", "espaco_membro"} {
		b.exec(antigaGravarMapa, b.tenant, "clickup", tipo, b.imp["concluida"], []string{"novo"}, []string{b.usuario})
	}
	b.ate(244)
	if tipos := b.texto(`SELECT string_agg(tipo, ',' ORDER BY tipo) FROM importacoes_mapa WHERE id_externo = 'novo'`); tipos != "doc,pagina_doc" {
		t.Fatalf("no mapa depois do Down: %q, queria doc,pagina_doc", tipos)
	}
}

const (
	sqlBloqueio = `INSERT INTO importacoes_bloqueios (tenant_id, importacao_id, tipo, id_externo, motivo, espaco_externo)
		VALUES ($1, $2, $3, $4, $5, '7001')`
	sqlBase     = `INSERT INTO importacoes_bases (tenant_id, fonte, id_externo, origem, nm) VALUES ($1, 'clickup', $2, $3, '{}')`
	sqlConflito = `INSERT INTO importacoes_conflitos (tenant_id, importacao_id, fonte, id_externo, tarefa_id, campos, origem, resolvido_por, resolvido_em)
		VALUES ($1, $2, 'clickup', $3, uuidv7(), '[]', '{}', $4, $5)`
	sqlConexao = `INSERT INTO clickup_conexoes (tenant_id, token_cifrado, token_final, cadastrada_por) VALUES ($1, '\x01', $2, $3)`
)

func TestImportacoes0245_Restricoes(t *testing.T) {
	b := novoBanco0245(t)
	b.ate(245)
	falhou, concluida := b.imp["falhou"], b.imp["concluida"]
	b.recusa("importacoes_estado_check", `UPDATE importacoes SET estado = 'pausada', motivo = NULL WHERE id = $1`, falhou)
	b.exec(`UPDATE importacoes SET estado = 'aguardando', motivo = NULL WHERE id = $1`, falhou)
	b.recusa("importacoes_espaco_ids_check", `UPDATE importacoes SET espaco_ids = array_fill('1'::text, ARRAY[101]) WHERE id = $1`, falhou)
	b.recusa("importacoes_previa_check", `UPDATE importacoes SET previa = '[]' WHERE id = $1`, falhou)
	b.recusa("importacoes_mapa_tipo_check", `UPDATE importacoes_mapa SET tipo = 'outro' WHERE tipo = 'tag'`)

	b.exec(sqlBloqueio, b.tenant, falhou, "tarefa", "t1", "privado")
	b.exec(sqlBloqueio, b.tenant, falhou, "doc", "d1", "privado")
	b.recusa("importacoes_bloqueios_pkey", sqlBloqueio, b.tenant, falhou, "tarefa", "t1", "nao_verificado")
	b.recusa("importacoes_bloqueios_tipo_check", sqlBloqueio, b.tenant, falhou, "meta", "t2", "privado")
	b.recusa("importacoes_bloqueios_motivo_check", sqlBloqueio, b.tenant, falhou, "tarefa", "t2", "outro")
	b.recusa("importacoes_bloqueios_tenant_id_importacao_id_fkey", sqlBloqueio, b.tenant, b.doB, "tarefa", "t2", "privado")

	b.exec(sqlBase, b.tenant, "t1", "{}")
	b.exec(sqlBase, b.tenantB, "t1", "{}")
	b.recusa("importacoes_bases_pkey", sqlBase, b.tenant, "t1", "{}")
	b.recusa("importacoes_bases_origem_check", sqlBase, b.tenant, "t2", "[]")

	b.exec(sqlConflito, b.tenant, falhou, "t1", nil, nil)
	b.recusa("uq_importacoes_conflitos_aberto", sqlConflito, b.tenant, concluida, "t1", nil, nil)
	b.exec(`UPDATE importacoes_conflitos SET resolvido_em = now(), resolvido_por = $1`, b.usuario)
	b.exec(sqlConflito, b.tenant, concluida, "t1", nil, nil)
	b.recusa("importacoes_conflitos_tenant_id_importacao_id_fkey", sqlConflito, b.tenantB, falhou, "t1", nil, nil)

	b.exec(sqlConexao, b.tenant, "abcd", b.usuario)
	b.recusa("clickup_conexoes_pkey", sqlConexao, b.tenant, "efgh", b.usuario)
	b.recusa("clickup_conexoes_token_final_check", sqlConexao, b.tenantB, "abc", nil)
	b.recusa("clickup_conexoes_tenant_id_cadastrada_por_fkey", sqlConexao, b.tenantB, "abcd", b.usuario)
	b.cascatas(falhou)
}

// cascatas: apagar o usuário só esvazia quem fez; apagar a importação leva os bloqueios e conflitos dela, não as bases.
func (b banco0245) cascatas(imp string) {
	b.Helper()
	b.exec(`DELETE FROM usuarios WHERE id = $1`, b.usuario)
	if n := b.texto(`SELECT concat((SELECT count(*) FROM clickup_conexoes WHERE cadastrada_por IS NULL), ' ',
		(SELECT count(*) FROM importacoes_conflitos WHERE resolvido_em IS NOT NULL AND resolvido_por IS NULL))`); n != "1 1" {
		b.Errorf("depois de apagar o usuário: %s, queria 1 1", n)
	}
	b.exec(`DELETE FROM importacoes WHERE id = $1`, imp)
	if n := b.texto(`SELECT concat((SELECT count(*) FROM importacoes_bloqueios), ' ', (SELECT count(*) FROM importacoes_conflitos), ' ',
		(SELECT count(*) FROM importacoes_bases))`); n != "0 1 2" {
		b.Errorf("bloqueios, conflitos e bases depois de apagar a importação: %s, queria 0 1 2", n)
	}
}

// A versão antiga da API segue no ar com a 0245 aplicada (decisão 030): os comandos dela, um a um, com o ciclo inteiro.
func TestImportacoes0245_ComandosDaVersaoAntiga(t *testing.T) {
	b := novoBanco0245(t)
	b.ate(245)
	uma := func(nome string, n int64) {
		t.Helper()
		if n != 1 {
			t.Fatalf("%s mudou %d linhas, queria 1", nome, n)
		}
	}
	uma("terminar", b.exec(antigaMudarEstadoImportacao, "concluida", nil, b.tenant, b.imp["rodando"], []string{"rodando"}))
	chave := "0194d6a0-0000-7000-8000-000000000001"
	id := inserir(t, b.conn, antigaCriarImportacao, b.tenant, "clickup", "9001", "Escritório", []byte("tk"), b.usuario, chave, true)
	b.recusa("uq_importacoes_ativa", antigaCriarImportacao, b.tenant, "clickup", "9001", "Escritório", []byte("tk"), b.usuario, nil, false)
	if n := b.exec(antigaCriarImportacao, b.tenant, "clickup", "9001", "Escritório", []byte("tk"), b.usuario, chave, true); n != 0 {
		t.Fatalf("a mesma chave criou %d", n)
	}
	uma("travar", b.exec(antigaTravarImportacao, b.tenant, id))
	uma("gravar cursor", b.exec(antigaGravarCursorImportacao, `{"fase":"docs","doc":"d1"}`, `{"fase":"docs"}`, b.tenant, id))
	uma("gravar relatório", b.exec(antigaGravarRelatorioImportacao, `{}`, b.tenant, id))
	for _, tipo := range []string{"status", "status", "doc", "pagina_doc"} {
		uma("gravar mapa "+tipo, b.exec(antigaGravarMapa, b.tenant, "clickup", tipo, id, []string{"s1"}, []string{id}))
	}
	uma("ler mapa", b.exec(antigaMapaDosExternos, b.tenant, "clickup", "doc", []string{"s1"}))
	uma("ler mapa com a data", b.exec(antigaMapaDatadoDosExternos, b.tenant, "clickup", "pagina_doc", []string{"s1"}))
	uma("tarefas da fase vinculos", b.exec(antigaTarefasParaVincular, b.tenant, "", 25))
	uma("percorrer mapa", b.exec(antigaProximoDoMapa, b.tenant, "clickup", "status", id, ""))
	uma("falhar", b.exec(antigaMudarEstadoImportacao, "falhou", "falha", b.tenant, id, []string{"rodando"}))
	uma("retomar a que falhou", b.exec(antigaRetomarImportacao, nil, nil, b.tenant, id))
	uma("travar de novo", b.exec(antigaTravarImportacao, b.tenant, id))
	uma("concluir", b.exec(antigaMudarEstadoImportacao, "concluida", nil, b.tenant, id, []string{"rodando"}))
	uma("rodar de novo a concluída", b.exec(antigaRetomarImportacao, []byte("novo"), false, b.tenant, id))
	uma("apagar token", b.exec(antigaApagarTokenImportacao, b.tenant, id))
	uma("ver", b.exec(antigaBuscarImportacao, b.tenant, id))
	if n := b.exec(antigaListarImportacoes, b.tenant); n != 4 {
		t.Fatalf("listar = %d, queria 4", n)
	}
	b.aguardandoNaVersaoAntiga(id)
}

// aguardandoNaVersaoAntiga: a que espera confirmação fica parada, sem travar o job, sem retomar e sem ocupar a vaga.
func (b banco0245) aguardandoNaVersaoAntiga(id string) {
	b.Helper()
	b.exec(`UPDATE importacoes SET estado = 'aguardando', token_cifrado = 'tk' WHERE id = $1`, id)
	if n := b.exec(antigaTravarImportacao, b.tenant, id) + b.exec(antigaRetomarImportacao, []byte("tk"), nil, b.tenant, id); n != 0 {
		b.Errorf("a versão antiga mexeu na que aguardava: %d", n)
	}
	inserir(b.T, b.conn, antigaCriarImportacao, b.tenant, "clickup", "9001", "Escritório", []byte("tk"), b.usuario, nil, false)
}

// diferenca lista as linhas que só estão num dos dois retratos.
func diferenca(antes, depois string) string {
	so := func(a, b, sinal string) (r []string) {
		tem := map[string]bool{}
		for l := range strings.SplitSeq(b, "\n") {
			tem[l] = true
		}
		for l := range strings.SplitSeq(a, "\n") {
			if !tem[l] {
				r = append(r, sinal+l)
			}
		}
		return r
	}
	return strings.Join(append(so(antes, depois, "- "), so(depois, antes, "+ ")...), "\n")
}
