package migrations

import "testing"

// A 0233 e a 0234 (spec 094) sobem com as colunas de rastreio nulas, a chave desligada e o domínio registros; o Down
// não apaga nada (decisão 034) e subir de novo não quebra nem perde linha.
func TestConsultaEstruturada_UpDownUp(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 234); err != nil {
		t.Fatalf("aplicar 0234: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	usuario := inserir(t, conn, sqlUsuario, tenant)
	conversa := inserir(t, conn, `INSERT INTO chat_conversas (tenant_id, tipo, nome, criado_por)
		VALUES ($1, 'agente', 'Agente da equipe', $2) RETURNING id`, tenant, usuario)
	for _, dominio := range []string{"registros", "controladoria", "leis", "jurisprudencia"} {
		inserir(t, conn, `INSERT INTO pedidos_agente_interno (tenant_id, usuario_id, conversa_id, mensagem_id, dominio)
			VALUES ($1, $2, $3, uuidv7(), $4) RETURNING id`, tenant, usuario, conversa, dominio)
	}
	if _, err := conn.Exec(ctx, `INSERT INTO pedidos_agente_interno (tenant_id, usuario_id, conversa_id, mensagem_id,
		dominio) VALUES ($1, $2, $3, uuidv7(), 'inventado')`, tenant, usuario, conversa); err == nil {
		t.Fatal("aceitou domínio fora da lista")
	}
	inserir(t, conn, `INSERT INTO consultas_agente_interno (tenant_id, usuario_id, ferramenta, resultado, origem,
		fotografia_id, parametros, base, total, assinatura)
		VALUES ($1, $2, 'contar_registros', 'ok', 'caco', uuidv7(), '{"status":"aberta"}', 'historica', 3, 'ab')
		RETURNING id`, tenant, usuario)
	inserir(t, conn, `INSERT INTO consultas_agente_interno (tenant_id, ferramenta, resultado)
		VALUES ($1, 'buscar_acervo', 'ok') RETURNING id`, tenant)
	if _, err := conn.Exec(ctx, `INSERT INTO caco_config (tenant_id) VALUES ($1)`, tenant); err != nil {
		t.Fatal(err)
	}
	var ligada bool
	if err := conn.QueryRow(ctx, `SELECT consulta_estruturada FROM caco_config WHERE tenant_id = $1`, tenant).
		Scan(&ligada); err != nil || ligada {
		t.Fatalf("consulta_estruturada começou %v (%v), queria false", ligada, err)
	}

	if _, err := provedor.DownTo(ctx, 232); err != nil {
		t.Fatalf("desfazer 0234 e 0233: %v", err)
	}
	if _, err := provedor.UpTo(ctx, 234); err != nil {
		t.Fatalf("reaplicar 0233 e 0234: %v", err)
	}
	var pedidos, consultas, rastreadas int
	if err := conn.QueryRow(ctx, `SELECT (SELECT count(*) FROM pedidos_agente_interno),
		(SELECT count(*) FROM consultas_agente_interno),
		(SELECT count(*) FROM consultas_agente_interno WHERE origem = 'caco' AND total = 3 AND parametros ? 'status')`).
		Scan(&pedidos, &consultas, &rastreadas); err != nil {
		t.Fatal(err)
	}
	if pedidos != 4 || consultas != 2 || rastreadas != 1 {
		t.Fatalf("depois do Down e Up: %d pedidos, %d consultas, %d rastreadas; queria 4, 2, 1", pedidos, consultas, rastreadas)
	}
}
