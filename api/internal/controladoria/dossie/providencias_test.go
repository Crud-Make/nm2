package dossie

import (
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
)

// lista cria um espaço, privado ou não, com uma lista.
func (c *cenario) lista(t *testing.T, privado bool) pgtype.UUID {
	t.Helper()
	return c.id(t, `WITH e AS (INSERT INTO espacos (tenant_id, nome, ordem, privado) VALUES ($1, 'Benefícios', 'a', $2) RETURNING id)
		INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'Recursos', 'a' FROM e RETURNING id`, privado)
}

// Spec 116, item 24: a mudança de status e o item de checklist marcado por alguém entram no feito com o nome do status e quem fez, a troca
// que grava duas linhas sai uma vez e a conclusão não sai de novo como mudança. O que a importação gravou não é providência.
func TestLer_MudancaDeStatusEItemMarcado(t *testing.T) {
	c := escritorio(t)
	lista := c.lista(t, false)
	status := func(nome, grupo string, ordem int) string {
		return c.id(t, `INSERT INTO status_tarefa (tenant_id, lista_id, nome, grupo, ordem) VALUES ($1, $2, $3, $4, $5) RETURNING id`, lista, nome, grupo, ordem).String()
	}
	protocolado, feito, arquivado := status("Protocolado", "ativo", 1), status("Feito", "fechado", 2), status("Arquivado", "fechado", 3)
	recurso := c.id(t, `INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, criada_em) VALUES ($1, $2, 'Montar o recurso', 'pessoa', '2026-02-10T13:00:00Z') RETURNING id`, c.maria)
	mudar := func(tarefa pgtype.UUID, dia, fonte string, autor any, campo, depois string) {
		c.gravar(t, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, em, fonte, autor_id, campo, depois)
			VALUES ($1, $2, $3::date + time '13:00' AT TIME ZONE 'UTC', $4, $5, $6, to_jsonb($7::text))`, tarefa, dia, fonte, autor, campo, depois)
	}
	c.gravar(t, `INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, autor_id, texto, criado_em) VALUES ($1, $2, $3, 'Juntei o laudo', '2026-03-01T13:00:00Z')`, recurso, c.ana)
	mudar(recurso, "2026-03-02", "pessoa", c.ana, "status", "em_andamento")
	mudar(recurso, "2026-03-02", "pessoa", c.ana, "statusId", protocolado)
	h := c.ler(t, c.admin, "Maria Souza")
	quer := Fato{Quando: "02/03/2026 10:00", Tipo: "mudança de status", Quem: "Ana Souza", OQue: "Tarefa “Montar o recurso”: passou para Protocolado",
		Link: linkDaTarefa + recurso.String()}
	if u := h.UltimaProvidencia; u == nil || *u != quer || h.Feito.Total != 2 {
		t.Errorf("última providência: %+v, feito:\n%s", u, strings.Join(oQueFoiFeito(h), "\n"))
	}

	mudar(recurso, "2026-03-03", "automacao", nil, "status", "em_andamento")
	mudar(recurso, "2026-03-04", "agente", nil, "statusId", "0192f0a1-7c3e-7000-8000-0000000000ff")
	mudar(recurso, "2026-03-20", "sistema", nil, "statusId", feito)
	c.checklist(t, "Montar o recurso", "Acessos", "Cópia do RG", "Meu INSS abacate123", "Importado", "Por fazer")
	c.gravar(t, `UPDATE checklist_itens SET feito_em = '2026-03-05T13:00:00Z', feito_por = $2 WHERE tenant_id = $1 AND texto = 'Cópia do RG'`, c.ana)
	c.gravar(t, `UPDATE checklist_itens SET feito_em = '2026-03-08T13:00:00Z', feito_por = $2 WHERE tenant_id = $1 AND texto LIKE 'Meu INSS%'`, c.ana)
	c.gravar(t, `UPDATE checklist_itens SET feito_em = '2026-03-21T13:00:00Z' WHERE tenant_id = $1 AND texto = 'Importado'`)
	cnis := c.id(t, `INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, status, concluida_em, concluida_por, criada_em)
		VALUES ($1, $2, 'Pedir CNIS', 'pessoa', 'concluida', '2026-03-06T13:00:00Z', $3, '2026-02-01T13:00:00Z') RETURNING id`, c.maria, c.ana)
	mudar(cnis, "2026-03-06", "pessoa", c.ana, "status", "concluida")
	mudar(cnis, "2026-03-06", "pessoa", c.ana, "statusId", feito)
	mudar(cnis, "2026-03-07", "pessoa", c.ana, "statusId", arquivado)
	h = c.ler(t, c.admin, "Maria Souza")
	fatos := []string{
		"08/03/2026 item de checklist: Na tarefa “Montar o recurso”, item marcado como feito: Acessos: Meu INSS " + conhecimento.CredencialRemovida + " [Ana Souza]",
		"07/03/2026 mudança de status: Tarefa “Pedir CNIS”: passou para Arquivado [Ana Souza]",
		"06/03/2026 tarefa concluída: Pedir CNIS [Ana Souza]",
		"05/03/2026 item de checklist: Na tarefa “Montar o recurso”, item marcado como feito: Acessos: Cópia do RG [Ana Souza]",
		"04/03/2026 mudança de status: Tarefa “Montar o recurso”: passou para status removido [agente de IA]",
		"03/03/2026 mudança de status: Tarefa “Montar o recurso”: passou para em andamento [automação]",
		"02/03/2026 mudança de status: Tarefa “Montar o recurso”: passou para Protocolado [Ana Souza]",
		"01/03/2026 comentário: Na tarefa “Montar o recurso”: Juntei o laudo [Ana Souza]",
	}
	if veio := oQueFoiFeito(h); !slices.Equal(veio, fatos) || h.Feito.Total != len(fatos) {
		t.Errorf("feito (%d):\n%s\nquer:\n%s", h.Feito.Total, strings.Join(veio, "\n"), strings.Join(fatos, "\n"))
	}
	outro := escritorio(t)
	if f := outro.ler(t, outro.admin, "Maria Souza").Feito; f.Total != 0 {
		t.Errorf("a Maria de outro escritório leu %+v", f)
	}
}

// A tarefa que se repete reabre sozinha na mesma hora em que alguém a fecha: a última providência é a que veio por último.
func TestLer_ReaberturaNaMesmaHora(t *testing.T) {
	c := escritorio(t)
	tarefa := c.id(t, `INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem) VALUES ($1, $2, 'Conferir o extrato', 'pessoa') RETURNING id`, c.maria)
	for range 5 {
		c.gravar(t, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, depois, fonte, autor_id, em) VALUES
			($1, $2, 'status', '"concluida"', 'pessoa', $3, '2026-03-02T13:00:00Z'), ($1, $2, 'status', '"pendente"', 'automacao', NULL, '2026-03-02T13:00:00Z')`, tarefa, c.ana)
	}
	h := c.ler(t, c.admin, "Maria Souza")
	if u := h.UltimaProvidencia; h.Feito.Total != 10 || u == nil || u.Quem != "automação" || !strings.HasSuffix(u.OQue, "passou para pendente") {
		t.Errorf("última: %+v, feito:\n%s", u, strings.Join(oQueFoiFeito(h), "\n"))
	}
	for i, f := range h.Feito.Itens {
		if quem := []string{"automação", "Ana Souza"}[i%2]; f.Quem != quem {
			t.Fatalf("%dº fato de %s, quer %s", i+1, f.Quem, quem)
		}
	}
}
