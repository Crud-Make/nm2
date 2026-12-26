package main

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 092, regra 1: buscar_arquivos_drive pelo Caco só mostra o arquivo cuja fonte quem pede vê.
func TestAcervoDeQuem_BuscarArquivosDrive(t *testing.T) {
	pool := testebanco.Pool(t)
	var tenant, u pgtype.UUID
	if err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('drive visao') RETURNING id)
		INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		SELECT id, uuidv7()::text || '@d.com', 'Admin', 'admin', 'h' FROM tn RETURNING tenant_id, id`).Scan(&tenant, &u); err != nil {
		t.Fatal(err)
	}
	for nome, marcas := range map[string][2]string{"livre.pdf": {"false", "{}"}, "sigiloso.pdf": {"true", "{}"}, "daarea.pdf": {"false", "{financeiro}"}} {
		if _, err := pool.Exec(t.Context(), `WITH f AS (INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, hash_conteudo, criada_por, restrita_direcao, areas)
				VALUES ($1, $2, 'documento', $2, $3, $4::text::boolean, $5::text::text[]) RETURNING id)
			INSERT INTO drive_arquivos (tenant_id, arquivo_id, modificado_em, fonte_id) SELECT $1, $2, now(), id FROM f`,
			tenant, nome, u, marcas[0], marcas[1]); err != nil {
			t.Fatal(err)
		}
	}
	a := acervoDeQuem{acervo.New(nil, nil).ComDrive(drive.New(pool, nil, nil, nil, nil))}
	for _, c := range []struct {
		quem sessao.Identidade
		ve   string
	}{
		{sessao.Identidade{TenantID: tenant, Papel: sessao.Gestor}, "livre"},
		{sessao.Identidade{TenantID: tenant, Papel: sessao.Gestor, Areas: []string{"financeiro"}}, "livre daarea"},
		{sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}, "livre daarea sigiloso"},
	} {
		r, tratada := a.ExecutarLeitura(t.Context(), c.quem, acervo.BuscarArquivosDrive.Nome, []byte(`{}`))
		if !tratada || r.Erro {
			t.Fatalf("não respondeu: %+v", r)
		}
		for _, nome := range []string{"livre", "daarea", "sigiloso"} {
			if tem := strings.Contains(r.Conteudo, nome); tem != strings.Contains(c.ve, nome) {
				t.Errorf("%s %v: %s aparece = %v", c.quem.Papel, c.quem.Areas, nome, tem)
			}
		}
	}
}

// A validação do acervo inteiro nomeia fontes de toda área: sem a direção, só a recusa (nem chega à base, que é nula).
func TestValidarFragmentos_SoDaDirecao(t *testing.T) {
	r, err := validarFragmentos(nil, nil)(comVisao(t.Context(), sessao.Identidade{Papel: sessao.Gestor}), pgtype.UUID{}, "")
	if s, ok := r.(string); err != nil || !ok || !strings.HasPrefix(s, "Sem acesso") {
		t.Fatalf("gestor recebeu %v, %v", r, err)
	}
}
