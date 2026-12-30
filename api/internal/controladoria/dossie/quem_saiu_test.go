package dossie

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func (c *cenario) pessoa(t *testing.T, nome string) pgtype.UUID {
	t.Helper()
	return c.id(t, `INSERT INTO usuarios (tenant_id, nome, email, senha_hash, papel) VALUES ($1, $2, uuidv7() || '@exemplo.test', 'x', 'atendente') RETURNING id`, nome)
}

// Spec 116, item 34: quem saiu do escritório aparece marcado onde o histórico diz quem cuida hoje; no que a pessoa fez, só o nome.
func TestLer_QuemSaiuDoEscritorio(t *testing.T) {
	c := escritorio(t)
	c.comHistorico(t)
	rui, bia := c.pessoa(t, "Rui Prado"), c.pessoa(t, "Bia Reis")
	c.gravar(t, `UPDATE clientes SET advogado_id = $2, estagiario_id = $3 WHERE tenant_id = $1`, rui, bia)
	c.gravar(t, `UPDATE tarefas SET responsavel_id = $2 WHERE tenant_id = $1`, rui)
	c.gravar(t, `INSERT INTO tarefas_responsaveis (tenant_id, tarefa_id, usuario_id) VALUES ($1, $2, $3)`, c.tarefa, bia)
	c.gravar(t, `UPDATE tarefas_comentarios SET autor_id = $2 WHERE tenant_id = $1`, rui)
	c.gravar(t, `UPDATE audiencias SET advogado_id = $2 WHERE tenant_id = $1`, rui)
	c.checklist(t, "Protocolar o benefício", "Documentos", "RG")
	c.gravar(t, `UPDATE checklist_itens SET responsavel_id = $2 WHERE tenant_id = $1`, rui)
	c.gravar(t, `INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id) VALUES ($1, 'Ligar para Maria Souza', 'pessoa', $2)`, rui)
	c.gravar(t, `UPDATE usuarios SET ativo = false WHERE tenant_id = $1 AND id = $2`, rui)

	const saiu = "Rui Prado (saiu do escritório)"
	h := c.ler(t, c.admin, "Maria Souza")
	if h.Pasta.Advogado != saiu || h.Pasta.Estagiario != "Bia Reis" {
		t.Errorf("pasta: advogado %q, estagiária %q", h.Pasta.Advogado, h.Pasta.Estagiario)
	}
	if r := h.TarefasAbertas.Itens[0].Responsaveis; !slices.Equal(r, []string{"Bia Reis", saiu}) {
		t.Errorf("responsáveis da tarefa: %q", r)
	}
	if a, i, s := h.ProximasAudiencias.Itens[0].Advogado, h.ItensDeChecklist.Itens[0].Responsavel, h.TarefasSemPasta.Itens[0].Responsaveis; a != saiu ||
		i != saiu || !slices.Equal(s, []string{saiu}) {
		t.Errorf("audiência %q, item %q, tarefa sem pasta %q", a, i, s)
	}
	var quem []string
	for _, f := range h.Feito.Itens {
		if f.Tipo == "comentário" || f.Tipo == "audiência" {
			quem = append(quem, f.Quem)
		}
	}
	if !slices.Equal(quem, []string{"Rui Prado", "Rui Prado"}) || h.UltimaProvidencia.Quem != "Rui Prado" {
		t.Errorf("no que foi feito: %q, última %q", quem, h.UltimaProvidencia.Quem)
	}
	c.gravar(t, `INSERT INTO clientes (tenant_id, nome, advogado_id) VALUES ($1, 'Maria Souza', $2)`, rui)
	for _, d := range c.ler(t, c.admin, "Maria Souza").Candidatos {
		if d.Advogado != saiu {
			t.Errorf("homônimo com o advogado %q", d.Advogado)
		}
	}
}
