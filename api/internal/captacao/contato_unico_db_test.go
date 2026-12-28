package captacao

import (
	"crypto/rand"
	"net/http"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/captacao/internal/db"
)

// Spec 011, item 4a: quem já escreveu (a Meta informou o número sem o 9) continua um contato só ao preencher o
// formulário e o link rastreado, e o número guardado segue o da Meta.
func TestLeadDeQuemJaEscreveuEOMesmoContato(t *testing.T) {
	a := novoAmbiente(t)
	_, err := a.pool.Exec(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
		VALUES ($1, 'whatsapp', '557187654321', 'Ana')`, a.tenantA)
	if err != nil {
		t.Fatal(err)
	}
	_, token := a.criarFonte(t, `{"nome":"Site"}`)
	corpo := []byte(`{"nome":"Ana Souza","telefone":"(71) 98765-4321","consentimento":true}`)
	if r := a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", corpo); r.Code != http.StatusOK {
		t.Fatalf("entrada = %d %s", r.Code, r.Body)
	}
	link, err := db.New(a.pool).CriarLinkUtm(t.Context(), db.CriarLinkUtmParams{
		TenantID: a.tenantA, Codigo: rand.Text(), UtmSource: "instagram", WhatsappE164: "+5571999998888", CriadoPor: "ia"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(a.pool, nil, "", nil).EnviarTrack(t.Context(), link.Codigo, "Ana Souza", "71 98765-4321"); err != nil {
		t.Fatal(err)
	}
	var n int
	var numero, nome string
	err = a.pool.QueryRow(t.Context(), `SELECT count(*), max(id_externo), max(nome) FROM contatos WHERE tenant_id = $1`, a.tenantA).Scan(&n, &numero, &nome)
	if err != nil || n != 1 || numero != "557187654321" || nome != "Ana Souza" {
		t.Errorf("contatos = %d, %s, %s (%v); quero 1 com o número da Meta e o nome do formulário", n, numero, nome, err)
	}
}
