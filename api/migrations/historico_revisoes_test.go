package migrations

import (
	"strings"
	"testing"
)

const sqlRevisao = `INSERT INTO revisoes_registros_historicos (tenant_id, fotografia_id, id_externo, decisao, motivo,
	usuario_id) VALUES ($1, $2, 'abc', 'liberar', 'conferido pelo admin', uuidv7()) RETURNING id`

// A 0236 (spec 094, Fase 2; decisão 034): a revisão recusa UPDATE, DELETE e TRUNCATE, confere decisão e motivo, e o
// Down não apaga nada: o Up seguinte reaplica com as linhas e os gatilhos.
func TestRevisoesHistoricas_ImutavelEDownNaoApaga(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 236); err != nil {
		t.Fatalf("aplicar 0236: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	foto := inserir(t, conn, sqlFotografia, tenant, strings.Repeat("4", 64))
	inserir(t, conn, sqlRegistro, tenant, foto)
	inserir(t, conn, sqlRevisao, tenant, foto)

	recusa(t, conn, "decisão fora da lista", `INSERT INTO revisoes_registros_historicos (tenant_id, fotografia_id,
		id_externo, decisao, motivo, usuario_id) VALUES ($1, $2, 'abc', 'apagar', 'motivo longo', uuidv7())
		RETURNING id`, tenant, foto)
	recusa(t, conn, "motivo curto", `INSERT INTO revisoes_registros_historicos (tenant_id, fotografia_id,
		id_externo, decisao, motivo, usuario_id) VALUES ($1, $2, 'abc', 'liberar', 'ok', uuidv7()) RETURNING id`,
		tenant, foto)
	recusa(t, conn, "motivo acima de 500", `INSERT INTO revisoes_registros_historicos (tenant_id, fotografia_id,
		id_externo, decisao, motivo, usuario_id) VALUES ($1, $2, 'abc', 'liberar', repeat('x', 501), uuidv7())
		RETURNING id`, tenant, foto)
	recusa(t, conn, "registro inexistente", `INSERT INTO revisoes_registros_historicos (tenant_id, fotografia_id,
		id_externo, decisao, motivo, usuario_id) VALUES ($1, $2, 'nao-existe', 'liberar', 'motivo longo', uuidv7())
		RETURNING id`, tenant, foto)

	for _, sql := range []string{
		`UPDATE revisoes_registros_historicos SET motivo = 'outro motivo'`,
		`DELETE FROM revisoes_registros_historicos`,
		`TRUNCATE revisoes_registros_historicos`,
	} {
		if _, err := conn.Exec(ctx, sql); err == nil || !strings.Contains(err.Error(), "imutável") {
			t.Errorf("%s: esperava recusa, veio %v", sql, err)
		}
	}

	if _, err := provedor.DownTo(ctx, 235); err != nil {
		t.Fatalf("desfazer 0236: %v", err)
	}
	if _, err := provedor.UpTo(ctx, 236); err != nil {
		t.Fatalf("reaplicar 0236: %v", err)
	}
	var revisoes int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM revisoes_registros_historicos
		WHERE motivo = 'conferido pelo admin'`).Scan(&revisoes); err != nil {
		t.Fatal(err)
	}
	if revisoes != 1 {
		t.Fatalf("depois do Down/Up: %d revisões, queria 1", revisoes)
	}
	if _, err := conn.Exec(ctx, `DELETE FROM revisoes_registros_historicos`); err == nil {
		t.Fatal("gatilho sumiu depois do Down/Up")
	}
}

// A revisão de um tenant não aponta para o registro de outro (FK composta).
func TestRevisoesHistoricas_IsolamentoDeTenant(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)

	if _, err := provedor.UpTo(t.Context(), 236); err != nil {
		t.Fatalf("aplicar 0236: %v", err)
	}
	a, b := inserir(t, conn, sqlTenant), inserir(t, conn, sqlTenant)
	fotoA := inserir(t, conn, sqlFotografia, a, strings.Repeat("5", 64))
	inserir(t, conn, sqlRegistro, a, fotoA)

	recusa(t, conn, "revisão com registro de outro tenant", sqlRevisao, b, fotoA)
	inserir(t, conn, sqlRevisao, a, fotoA)
}

// Regressão da 0235: todo domínio que o código grava em pedidos_agente_interno passa no CHECK. A lista são as
// constantes de orquestrador/interno.go:33-47 (as que o classificador devolve, interno_classificar.go:64-71, e
// dominioNenhum, interno_livre.go:28) mais o literal de cmd/nm/explicar_documento.go:135 ("controladoria").
func TestPedidosAgenteInterno_DominiosDoCodigo(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 236); err != nil {
		t.Fatalf("aplicar 0236: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	usuario := inserir(t, conn, sqlUsuario, tenant)
	conversa := inserir(t, conn, `INSERT INTO chat_conversas (tenant_id, tipo, nome, criado_por)
		VALUES ($1, 'agente', 'Agente da equipe', $2) RETURNING id`, tenant, usuario)
	const sqlPedido = `INSERT INTO pedidos_agente_interno (tenant_id, usuario_id, conversa_id, mensagem_id, dominio)
		VALUES ($1, $2, $3, uuidv7(), $4) RETURNING id`
	for _, dominio := range []string{"financeiro", "analise", "tarefas", "agenda", "processos", "comercial",
		"atendimento", "ensino", "acervo", "email", "controladoria", "leis", "jurisprudencia", "registros", "nenhum"} {
		inserir(t, conn, sqlPedido, tenant, usuario, conversa, dominio)
	}
	recusa(t, conn, "domínio inventado", sqlPedido, tenant, usuario, conversa, "inventado")
}
