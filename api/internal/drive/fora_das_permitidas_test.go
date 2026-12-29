package drive

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"
	"time"

	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// novoComPastaFora é o escritório que liberou só a pasta P: um arquivo novo numa subpasta dela, um fora e um só
// compartilhado com a conta, sem pasta-mãe.
func novoComPastaFora(t *testing.T) *driveDeTeste {
	t.Helper()
	d := novoDriveDeTeste(t)
	const tipoPasta = "application/vnd.google-apps.folder"
	d.google.itens["raiz"] = gdrive.Arquivo{ID: "raiz", Nome: "Meu Drive", Mime: tipoPasta}
	d.google.itens["subpasta0001"] = gdrive.Arquivo{ID: "subpasta0001", Nome: "Sub", Mime: tipoPasta, Pais: []string{pastaP}}
	d.google.itens["pastaDeFora1"] = gdrive.Arquivo{ID: "pastaDeFora1", Nome: "Fora", Mime: tipoPasta, Pais: []string{"raiz"}}
	d.google.itens["arquivoNaSub1"] = arquivoFalso("arquivoNaSub1", "sub.txt", "subpasta0001")
	d.google.itens["arquivoDeFora"] = arquivoFalso("arquivoDeFora", "fora.txt", "pastaDeFora1")
	d.google.itens["compartilhado"] = gdrive.Arquivo{ID: "compartilhado", Nome: "c.txt", Mime: "text/plain", ModificadoEm: versao1}
	if err := d.m.gravarPastas(t.Context(), d.quem.TenantID, []PastaPermitida{{ID: pastaP, Nome: "ClickUp"}}); err != nil {
		t.Fatal(err)
	}
	return d
}

// Spec 089, item 4: o link de arquivo fora das pastas permitidas não importa nem baixa nada, para nenhum papel.
func TestLerDocumentoSoImportaDasPastasPermitidas(t *testing.T) {
	d := novoComPastaFora(t)
	for _, papel := range []sessao.Papel{sessao.Admin, sessao.Gestor, sessao.Atendente} {
		d.quem.Papel = papel
		for _, id := range []string{"arquivoDeFora", "compartilhado"} {
			for _, ref := range []string{id, "https://drive.google.com/file/d/" + id + "/view"} {
				if doc, err := d.m.LerDocumento(t.Context(), d.quem, ref, 1); !errors.Is(err, ErrForaDasPermitidas) || doc.Nome != "" {
					t.Errorf("%s, %s: %+v %v", papel, ref, doc, err)
				}
			}
			var n int
			if err := d.pool.QueryRow(t.Context(), `SELECT count(*) FROM drive_arquivos WHERE tenant_id = $1 AND arquivo_id = $2`, d.quem.TenantID, id).Scan(&n); err != nil || n != 0 {
				t.Errorf("%s: ficou registro do arquivo: %d %v", id, n, err)
			}
		}
	}
	if _, err := d.m.LerDocumento(t.Context(), d.quem, some, 1); err != nil {
		t.Errorf("o que já está na base deixou de ser lido: %v", err)
	}
	d.importa(t, "arquivoNaSub1")
	if err := d.m.gravarPastas(t.Context(), d.quem.TenantID, []PastaPermitida{}); err != nil {
		t.Fatal(err)
	}
	d.importa(t, "arquivoDeFora") // sem pasta escolhida, o link segue importando
}

// importa confere que o link traz o arquivo para a base; o prazo curto corta a espera da indexação, que não roda aqui.
func (d *driveDeTeste) importa(t *testing.T, id string) {
	t.Helper()
	ctx, cancelar := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancelar()
	if _, err := d.m.fonteDoArquivo(ctx, d.quem.TenantID, id); err != nil {
		t.Fatalf("%s: %v", id, err)
	}
	if got := d.estado(t, id); got != "indexando" {
		t.Errorf("%s não entrou na base: %q", id, got)
	}
}

// Listar e auditar mostram nome de arquivo: fora das pastas permitidas também são recusados.
func TestListarEAuditarSoNasPastasPermitidas(t *testing.T) {
	d := novoComPastaFora(t)
	ctx, tenant := t.Context(), d.quem.TenantID
	if l, err := d.m.ListarPasta(ctx, tenant, "pastaDeFora1", ""); !errors.Is(err, ErrForaDasPermitidas) || len(l.Itens) != 0 || l.Pasta != "" {
		t.Errorf("listou fora: %+v %v", l, err)
	}
	if a, err := d.m.AuditarPermitida(ctx, tenant, "pastaDeFora1"); !errors.Is(err, ErrForaDasPermitidas) || a.Pasta.Nome != "" {
		t.Errorf("auditou fora: %+v %v", a, err)
	}
	if l, err := d.m.ListarPasta(ctx, tenant, "subpasta0001", ""); err != nil || len(l.Itens) != 1 {
		t.Errorf("subpasta da permitida: %+v %v", l, err)
	}
	if a, err := d.m.AuditarPermitida(ctx, tenant, "subpasta0001"); err != nil || a.NoDrive != 1 {
		t.Errorf("auditoria da subpasta: %+v %v", a, err)
	}
}

// O cursor passa pelo modelo: o montado fora daqui não vale, e o nosso é conferido de novo a cada bloco.
func TestCursorDaListagemNaoAbreOutraPasta(t *testing.T) {
	d := novoComPastaFora(t)
	ctx, tenant := t.Context(), d.quem.TenantID
	fila := func(id string) estadoLista { return estadoLista{Raiz: pastaP, Nome: "x", Fila: []noFila{{ID: id}}} }
	b, err := json.Marshal(fila("pastaDeFora1"))
	if err != nil {
		t.Fatal(err)
	}
	if l, err := d.m.ListarPasta(ctx, tenant, pastaP, base64.RawURLEncoding.EncodeToString(b)); !errors.Is(err, ErrCursor) {
		t.Errorf("cursor de fora aceito: %+v %v", l, err)
	}
	nosso, err := d.m.fecharCursor(tenant, fila("subpasta0001"))
	if err != nil {
		t.Fatal(err)
	}
	if l, err := d.m.ListarPasta(ctx, tenant, pastaP, nosso); err != nil || len(l.Itens) != 1 {
		t.Errorf("o nosso cursor não continuou: %+v %v", l, err)
	}
	if err := d.m.gravarPastas(ctx, tenant, []PastaPermitida{{ID: pastaQ, Nome: "Modelos"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.m.ListarPasta(ctx, tenant, pastaP, nosso); !errors.Is(err, ErrForaDasPermitidas) {
		t.Errorf("a pasta saiu das permitidas e a listagem continuou: %v", err)
	}
}
