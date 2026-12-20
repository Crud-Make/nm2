package acervo

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// modeloAuditor pede auditar_acervo e responde com o que voltou.
type modeloAuditor struct{ ofereceu bool }

func (m *modeloAuditor) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	if len(p.Mensagens) > 1 {
		ultima := p.Mensagens[len(p.Mensagens)-1]
		return ia.Resposta{Texto: "Auditoria: " + ultima.Texto}, nil
	}
	m.ofereceu = slices.ContainsFunc(p.Ferramentas, func(f ia.Ferramenta) bool { return f.Nome == AuditarAcervo.Nome })
	return ia.Resposta{Chamadas: []ia.Chamada{{ID: "1", Nome: AuditarAcervo.Nome, Entrada: []byte(`{}`)}}}, nil
}

// Spec 091, item 8: com a auditoria ligada, o Caco ganha auditar_acervo, que roda pelo tenant de quem pergunta e
// conta como material achado (a resposta não vira SemAcervo).
func TestAuditarAcervo_PeloTenantDeQuemPergunta(t *testing.T) {
	buscar := func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) { return nil, nil }
	tenant := pgtype.UUID{Bytes: [16]byte{7}, Valid: true}
	var auditado pgtype.UUID
	auditar := func(_ context.Context, t pgtype.UUID) (any, error) {
		auditado = t
		return map[string]int{"trechosComCredencial": 0}, nil
	}
	m := &modeloAuditor{}
	p := equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "audite o acervo"}}}
	p.Quem.TenantID, p.Quem.Papel = tenant, sessao.Admin // spec 092: a auditoria do acervo inteiro é só da direção
	r, err := New(buscar, m).ComAuditoria(auditar).ResponderEquipe(context.Background(), p)
	if err != nil || !m.ofereceu || auditado != tenant || r.Texto == SemAcervo || !strings.HasPrefix(r.Texto, "Auditoria") {
		t.Fatalf("ofereceu=%v tenant=%v texto=%q err=%v", m.ofereceu, auditado, r.Texto, err)
	}
}

func TestAuditarAcervo_DesligadaSemFerramenta(t *testing.T) {
	fs, _ := New(nil, nil).ferramentas()
	if slices.ContainsFunc(fs, func(f ia.Ferramenta) bool { return f.Nome == AuditarAcervo.Nome }) {
		t.Fatal("auditar_acervo oferecida sem a auditoria ligada")
	}
}
