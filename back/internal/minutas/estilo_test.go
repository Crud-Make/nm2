package minutas

import (
	"net/http"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// O estilo é do advogado: outro usuário do mesmo tenant não vê nem tira a peça.
func TestEstiloSoDoProprioAdvogado(t *testing.T) {
	bc := novaBancada(t)
	var colega sessao.Identidade
	colega.TenantID, colega.Papel = bc.a.tenant, sessao.Atendente
	err := bc.pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'c', 'atendente', 'h') RETURNING id`, bc.a.tenant).Scan(&colega.UsuarioID)
	if err != nil {
		t.Fatal(err)
	}
	fila, err := river.NewClient(riverpgxv5.New(bc.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	s := sessoesFalsas{
		"a":      {TenantID: bc.a.tenant, UsuarioID: bc.a.usuario, Papel: sessao.Atendente},
		"colega": colega,
	}
	bc.h = servidor.New(bc.pool, "teste", bc.arq.Rotas(s, fila)...)

	corpo, tipo := form(t, "antiga.docx", docxDeTeste(t, documentoXML), nil)
	st, peca := bc.pedir(t, "a", http.MethodPost, "/v1/estilo", corpo, tipo)
	if st != http.StatusCreated || peca["tipo"] != tipoEstilo {
		t.Fatalf("enviar peça = %d %v", st, peca)
	}
	if _, est := bc.pedir(t, "a", http.MethodGet, "/v1/estilo", nil, ""); len(est["pecas"].([]any)) != 1 || est["ativo"] != false {
		t.Errorf("estilo de A = %v", est)
	}
	if _, est := bc.pedir(t, "colega", http.MethodGet, "/v1/estilo", nil, ""); len(est["pecas"].([]any)) != 0 {
		t.Errorf("colega viu a peça de A: %v", est)
	}
	caminho := "/v1/estilo/" + peca["id"].(string)
	if st, _ := bc.pedir(t, "colega", http.MethodDelete, caminho, nil, ""); st != http.StatusNotFound {
		t.Errorf("colega tirando a peça de A = %d, quero 404", st)
	}
	if st, _ := bc.pedir(t, "a", http.MethodDelete, caminho, nil, ""); st != http.StatusNoContent {
		t.Errorf("A tirando a própria peça = %d, quero 204", st)
	}
	if _, est := bc.pedir(t, "a", http.MethodGet, "/v1/estilo", nil, ""); len(est["pecas"].([]any)) != 0 {
		t.Errorf("peça tirada continua: %v", est)
	}
	if st, _ := bc.pedir(t, "", http.MethodGet, "/v1/estilo", nil, ""); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d", st)
	}
}
