package minutas

import (
	"bytes"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Texto colado e link marcam sigilo e passam pela tarja como o PDF (spec 019, item 15; 056-C1).
func TestDocumentos_TextoELinkSigilososTarjam(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	arq, err := NovoArquivos(e.pool, e.dir)
	if err != nil {
		t.Fatal(err)
	}
	quem := sessao.Identidade{TenantID: e.a.tenant, UsuarioID: e.a.usuario}
	var ids []pgtype.UUID
	for _, d := range []documentoPronto{
		{contato: e.a.contato, origem: origemTexto, titulo: "Contestação", texto: "O réu " + terceiro + " contesta."},
		{contato: e.a.contato, origem: origemLink, titulo: "Notícia", url: "https://exemplo.com.br/n", texto: "Fala de " + terceiro + "."},
	} {
		doc, err := arq.guardarTextoPronto(t.Context(), quem, d)
		if err != nil {
			t.Fatal(err)
		}
		if doc, err = arq.MarcarSigilo(t.Context(), Quem{TenantID: e.a.tenant, UsuarioID: e.a.usuario}, doc.ID, true); err != nil || !doc.Sigiloso {
			t.Fatalf("marcar sigilo de %s: %v", d.origem, err)
		}
		ids = append(ids, doc.ID)
	}
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c61", ids...)
	if !m.Sigilosa {
		t.Fatal("minuta com documento sigiloso não nasceu sigilosa")
	}
	e.gerar(t, m.ID)
	for i, p := range e.falso.Pedidos() {
		if strings.Contains(p.Volatil+p.Estavel+p.Mensagens[0].Texto, terceiro) {
			t.Errorf("pedido %d à IA com o nome do terceiro", i)
		}
	}
}

func TestDocumentos_SigiloPelaRota(t *testing.T) {
	bc := novaBancada(t)
	_, doc := bc.colar(t, "Petição", "Texto sigiloso")
	st, m := bc.pedir(t, "a", http.MethodPatch, "/v1/documentos-minuta/"+doc["id"].(string), bytes.NewBufferString(`{"sigiloso":true}`), "application/json")
	if st != http.StatusOK || m["sigiloso"] != true || m["origem"] != origemTexto {
		t.Errorf("marcar sigilo do texto colado: %d %v", st, m)
	}
}

// Transação que falha depois do arquivo fixado não deixa arquivo sem linha no disco.
func TestGuardarArquivo_FalhaDepoisDoFixarApaga(t *testing.T) {
	bc := novaBancada(t)
	fila, err := river.NewClient(riverpgxv5.New(bc.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	tmp, err := bc.arq.disco.gravar(bc.a.tenant.String(), bytes.NewReader(pdfComTexto("X")))
	if err != nil {
		t.Fatal(err)
	}
	falha := errors.New("falha depois do fixar")
	_, err = bc.arq.guardarArquivo(t.Context(), fila, db.CriarArquivoParams{
		TenantID: bc.a.tenant, ContatoID: bc.a.contato, Tipo: tipoProcesso, NomeArquivo: "p.pdf", Mime: mimePDF,
		Tamanho: tmp.tamanho, Sha256: tmp.soma, CriadoPor: bc.a.usuario, Origem: pgtype.Text{String: origemPDF, Valid: true},
	}, tmp, func(*db.Queries, db.ArquivoMinuta) error { return falha })
	if !errors.Is(err, falha) {
		t.Fatalf("erro: %v", err)
	}
	if sobras, _ := os.ReadDir(filepath.Join(bc.arq.disco.raiz.Name(), bc.a.tenant.String(), "minutas")); len(sobras) != 0 {
		t.Errorf("arquivo ficou no disco: %d", len(sobras))
	}
	bc.nadaGravado(t)
}
