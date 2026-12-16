package conhecimento

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
)

// Trava fixa: material interno nunca chega ao agente de atendimento, nem vinculado à força.
func TestAtendimentoNuncaVeMaterialInterno(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	f, err := b.s.Criar(ctx, b.a, "E-mail interno", tipoDocumento, "Os honorários do cliente X foram negociados em segredo.")
	if err != nil {
		t.Fatal(err)
	}
	var interno pgtype.UUID
	if err := interno.Scan(f.ID); err != nil {
		t.Fatal(err)
	}
	if err := b.s.Indexar(ctx, tenant, interno); err != nil {
		t.Fatal(err)
	}
	if err := b.s.DefinirFontesDoAgente(ctx, tenant, agente.PapelAtendimento, []pgtype.UUID{interno}); !errors.Is(err, errFonteInterna) {
		t.Fatalf("vínculo de material interno aceito: %v", err)
	}
	w := httptest.NewRecorder()
	falhar(w, httptest.NewRequestWithContext(ctx, http.MethodPut, "/", nil), "definir", errFonteInterna)
	if w.Code != http.StatusConflict {
		t.Fatalf("status = %d, quero 409", w.Code)
	}
	if _, err := b.pool.Exec(ctx, `INSERT INTO fontes_agente (tenant_id, agente_id, fonte_id)
		SELECT $1, id, $2 FROM agentes WHERE tenant_id = $1 AND papel = 'atendimento'`, tenant, interno); err != nil {
		t.Fatal(err)
	}
	if r, err := b.s.Buscar(ctx, tenant, agente.PapelAtendimento, "honorários", 5, false); err != nil || len(r.Itens) != 0 {
		t.Fatalf("atendimento recebeu material interno: %+v %v", r, err)
	}
	if tem, err := b.s.TemFontes(ctx, tenant, agente.PapelAtendimento); err != nil || tem {
		t.Fatalf("material interno conta como fonte do atendimento: %v %v", tem, err)
	}
	if r, err := b.s.Buscar(ctx, tenant, "", "honorários", 5, false); err != nil || len(r.Itens) != 1 {
		t.Fatalf("busca interna (sem papel) perdeu o material: %+v %v", r, err)
	}
}
