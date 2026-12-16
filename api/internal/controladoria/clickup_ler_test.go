package controladoria

import "testing"

const mdFicticio = "# Lista: Cliente Exemplo\n\n<!-- registro-clickup:abc1 -->\n\n#### Pedir documentos\n\n" +
	"**Status:** complete\n\n**Prioridade:** urgent\n\n**Prazo:** 2026-01-10\n\n**Descrição original**\n\n" +
	"```text\nVer processo 0000001-23.2025.8.26.0100\n```\n\nComentário · data · autor\n\n```text\nCerto\n```\n\n" +
	"<!-- registro-clickup:abc2 -->\n\n#### Segunda\n\n**Status:** open\n\n**Descrição original**\n\n```text\n<p><br/></p>\n```\n"

func TestLerClickUp(t *testing.T) {
	regs := LerClickUp(mdFicticio)
	if len(regs) != 2 {
		t.Fatalf("registros = %d, quer 2", len(regs))
	}
	a := regs[0]
	if a.ID != "abc1" || a.Titulo != "Pedir documentos" || a.Status != "concluida" || a.Prioridade != "urgente" || a.Prazo == nil {
		t.Errorf("primeiro registro = %+v", a)
	}
	if len(a.Comentarios) != 1 || a.Comentarios[0] != "Certo" {
		t.Errorf("comentarios = %q", a.Comentarios)
	}
	if b := regs[1]; b.Status != "pendente" || b.Descricao != "" || b.Prioridade != "media" {
		t.Errorf("segundo registro = %+v", b)
	}
	if c := CNJsDoTexto(a.Descricao + " 0000001-23.2025.8.26.0100"); len(c) != 1 || c[0] != "00000012320258260100" {
		t.Errorf("cnj = %q", c)
	}
}
