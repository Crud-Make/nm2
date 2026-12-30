package drive

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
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

// Spec 116, item 1a: fora da direção, o documento da pasta de cliente travado é sem acesso e não aparece na procura; no arquivo que
// junta tarefas de vários clientes, só a tarefa dele sai do texto.
func TestLerDocumento_ClienteTravado(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	admin := sessao.Identidade{Papel: sessao.Admin}
	if err := pool.QueryRow(ctx, `WITH tn AS (INSERT INTO tenants (nome) VALUES ('drive 116') RETURNING id)
		INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		SELECT id, uuidv7()::text || '@d.com', 'Admin', 'admin', 'h' FROM tn RETURNING tenant_id, id`).Scan(&admin.TenantID, &admin.UsuarioID); err != nil {
		t.Fatal(err)
	}
	importadateste.FonteComTrechos(t, pool, admin.TenantID, admin.UsuarioID, "Drive · Ficha da Rosa", "1ficha0116", "", "Ficha")
	importadateste.FonteComTrechos(t, pool, admin.TenantID, admin.UsuarioID, "Drive · Exportação", "1exporta0116", "86aaaaaa1", "Rosa pediu o CNIS.", "Rosa mandou o CNIS.")
	importadateste.Gravar(t, pool, `UPDATE trechos_conhecimento SET tarefa_id = '86bbbbbb2', conteudo = 'João mandou o PPP.'
		WHERE tenant_id = $1 AND posicao = 1`, admin.TenantID)
	importadateste.Gravar(t, pool, `UPDATE versoes_conhecimento SET trechos = 2 WHERE tenant_id = $1`, admin.TenantID)
	importadateste.Gravar(t, pool, `WITH c AS (INSERT INTO clientes (tenant_id, nome, processamento_autorizado) VALUES ($1, 'Rosa Fictícia', false) RETURNING id),
		ta AS (INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo, cliente_id)
			SELECT $1, 'CNIS', 'importacao', 'clickup:86aaaaaa1', 'Importada', id FROM c)
		UPDATE fontes_conhecimento SET cliente_id = (SELECT id FROM c) WHERE tenant_id = $1 AND nome = 'Drive · Ficha da Rosa'`, admin.TenantID)
	m, gestor := &Modulo{pool: pool}, sessao.Identidade{TenantID: admin.TenantID, UsuarioID: admin.UsuarioID, Papel: sessao.Gestor}
	if d, err := m.LerDocumento(ctx, gestor, "Ficha da Rosa", 1); !errors.Is(err, ErrDocumentoSemAcesso) || d.Nome+d.Texto != "" {
		t.Errorf("fora da direção leu %+v, %v", d, err)
	}
	if d, err := m.LerDocumento(ctx, admin, "Ficha da Rosa", 1); err != nil || d.Texto != "Ficha" {
		t.Errorf("a direção leu %+v, %v", d, err)
	}
	if d, err := m.LerDocumento(ctx, gestor, "Exportação", 1); err != nil || d.Texto != avisoTravado+"\nJoão mandou o PPP." {
		t.Errorf("fora da direção leu a exportação %q, %v", d.Texto, err)
	}
	if d, err := m.LerDocumento(ctx, admin, "Exportação", 1); err != nil || d.Texto != "Rosa pediu o CNIS.\nJoão mandou o PPP." {
		t.Errorf("a direção leu a exportação %q, %v", d.Texto, err)
	}
	if as, err := m.ProcurarArquivos(ctx, admin.TenantID, ""); err != nil || len(as) != 1 || as[0].Nome != "Drive · Exportação" {
		t.Errorf("fora da direção achou %+v, %v", as, err)
	}
	if as, err := m.ProcurarArquivos(conhecimento.ComDirecao(ctx), admin.TenantID, ""); err != nil || len(as) != 2 {
		t.Errorf("a direção achou %+v, %v", as, err)
	}
}
