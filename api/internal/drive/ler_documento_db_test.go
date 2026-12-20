package drive

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 092, regra 1 e teste 1 do Dr. Carlos: perfil sem a área da fonte não lê o documento por id, link nem nome.
func TestLerDocumentoFiltraPorArea(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	admin := sessao.Identidade{Papel: sessao.Admin}
	err := pool.QueryRow(ctx, `WITH tn AS (INSERT INTO tenants (nome) VALUES ('drive 092') RETURNING id)
		INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		SELECT id, uuidv7()::text || '@d.com', 'Admin', 'admin', 'h' FROM tn RETURNING tenant_id, id`).Scan(&admin.TenantID, &admin.UsuarioID)
	if err != nil {
		t.Fatal(err)
	}
	var fonte pgtype.UUID
	err = pool.QueryRow(ctx, `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, hash_conteudo, criada_por, areas)
		VALUES ($1, 'Acordo Trabalhista Sigiloso', 'documento', 'h092', $2, '{financeiro}') RETURNING id`,
		admin.TenantID, admin.UsuarioID).Scan(&fonte)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `INSERT INTO drive_arquivos (tenant_id, arquivo_id, modificado_em, fonte_id)
		VALUES ($1, '1AbCdEfGhIjKlMnOpQrStUvWxYz0920', now(), $2)`, admin.TenantID, fonte); err != nil {
		t.Fatal(err)
	}
	m := &Modulo{pool: pool}
	semArea := sessao.Identidade{TenantID: admin.TenantID, UsuarioID: admin.UsuarioID, Papel: sessao.Atendente, Areas: []string{"comercial"}}
	for _, ref := range []string{fonte.String(), "https://drive.google.com/file/d/1AbCdEfGhIjKlMnOpQrStUvWxYz0920/view", "Sigiloso"} {
		d, err := m.LerDocumento(ctx, semArea, ref, 1)
		if !errors.Is(err, ErrDocumentoSemAcesso) || d.Nome != "" || len(d.Candidatos) != 0 {
			t.Fatalf("%s: sem a área leu %+v, %v", ref, d, err)
		}
	}
	comArea := semArea
	comArea.Areas = []string{"financeiro"}
	for _, quem := range []sessao.Identidade{comArea, admin} {
		if d, err := m.LerDocumento(ctx, quem, "Sigiloso", 1); err != nil || d.Nome != "Acordo Trabalhista Sigiloso" {
			t.Fatalf("%s: não leu: %+v, %v", quem.Papel, d, err)
		}
	}
	outro := sessao.Identidade{TenantID: pgtype.UUID{Bytes: [16]byte{9}, Valid: true}, Papel: sessao.Admin}
	if _, err := m.LerDocumento(ctx, outro, fonte.String(), 1); !errors.Is(err, ErrDocumentoNaoAchado) {
		t.Fatalf("outro tenant: %v", err)
	}
}
