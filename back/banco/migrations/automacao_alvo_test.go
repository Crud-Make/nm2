package migrations

import "testing"

const (
	sqlRegra = `INSERT INTO regras_automacao (tenant_id, nome, gatilho, acoes, alvo_tipo)
                VALUES ($1, 'R', $2, '[]', $3) RETURNING id`
	sqlExecucao = `INSERT INTO execucoes_automacao (tenant_id, regra_id, chave_evento, alvo_tipo, conversa_id, tarefa_id)
                   VALUES ($1, $2, uuidv7()::text, $3, $4, $5) RETURNING id`
)

// A 0140 e a 0141 sobem com uma regra e uma execução de tarefa, o CHECK barra conversa e tarefa juntas e o gatilho
// fora do formato; descem apagando o que não cabe no modelo antigo e sobem de novo.
func TestAutomacaoAlvo_UpDownUp(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 141); err != nil {
		t.Fatalf("aplicar 0141: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	tarefa := inserir(t, conn, sqlTarefaSem, tenant)
	contato := inserir(t, conn, sqlContato, tenant, "whatsapp", "5511")
	conversa := inserir(t, conn, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) VALUES ($1, $2, 'whatsapp', now()) RETURNING id`, tenant, contato)
	deConversa := inserir(t, conn, sqlRegra, tenant, "lead.recebido", "conversa")
	deTarefa := inserir(t, conn, sqlRegra, tenant, "tarefa.criada", "tarefa")
	inserir(t, conn, sqlExecucao, tenant, deConversa, "conversa", conversa, nil)
	inserir(t, conn, sqlExecucao, tenant, deTarefa, "tarefa", nil, tarefa)

	recusados := map[string][]any{
		"conversa com tarefa":   {sqlExecucao, tenant, deConversa, "conversa", conversa, tarefa},
		"tarefa com conversa":   {sqlExecucao, tenant, deTarefa, "tarefa", conversa, tarefa},
		"tarefa sem tarefa":     {sqlExecucao, tenant, deTarefa, "tarefa", nil, nil},
		"alvo desconhecido":     {sqlRegra, tenant, "lead.recebido", "processo"},
		"gatilho fora do forma": {sqlRegra, tenant, "Tarefa Criada!", "tarefa"},
	}
	for nome, c := range recusados {
		if _, err := conn.Exec(ctx, c[0].(string), c[1:]...); err == nil {
			t.Errorf("%s: aceito", nome)
		}
	}

	if _, err := provedor.DownTo(ctx, 139); err != nil {
		t.Fatalf("desfazer 0140 e 0141: %v", err)
	}
	var regras, execucoes, colunas int
	err := conn.QueryRow(ctx, `SELECT (SELECT count(*) FROM regras_automacao), (SELECT count(*) FROM execucoes_automacao),
		(SELECT count(*) FROM information_schema.columns WHERE table_schema = current_schema()
		 AND column_name IN ('alvo_tipo', 'escopo', 'tarefa_id', 'fonte')
		 AND table_name IN ('regras_automacao', 'execucoes_automacao'))`).Scan(&regras, &execucoes, &colunas)
	if err != nil || regras != 1 || execucoes != 1 || colunas != 0 {
		t.Fatalf("depois do Down: %d regras, %d execuções, %d colunas (%v); quero 1, 1, 0", regras, execucoes, colunas, err)
	}
	if _, err := provedor.UpTo(ctx, 141); err != nil {
		t.Fatalf("reaplicar 0141: %v", err)
	}
}
