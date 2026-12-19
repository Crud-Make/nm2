package producao

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Exportador monta o .docx com o timbrado do escritório e o converte em PDF (porta das minutas, spec 090 item 5).
type Exportador interface {
	DocxDeTexto(ctx context.Context, tenant pgtype.UUID, texto string) ([]byte, error)
	PDFDeDocx(ctx context.Context, tenant pgtype.UUID, docx []byte) ([]byte, error)
}

// ErrPDFIndisponivel é a conversão que falhou, passou do tempo ou não tem soffice: vira 503.
var ErrPDFIndisponivel = errors.New("não foi possível gerar o PDF")

const (
	mimeDocx = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	mimePDF  = "application/pdf"
)

// Arquivo é o documento exportado com o nome de download.
type Arquivo struct {
	Nome  string
	Bytes []byte
}

// ExportarDocx devolve o .docx do documento do tenant; de outro tenant ou inexistente, ErrNaoEncontrado.
func ExportarDocx(ctx context.Context, b Banco, e Exportador, tenant, id pgtype.UUID) (Arquivo, error) {
	d, err := VerDocumento(ctx, b, tenant, id)
	if err != nil {
		return Arquivo{}, err
	}
	docx, err := e.DocxDeTexto(ctx, tenant, d.Conteudo)
	if err != nil {
		return Arquivo{}, fmt.Errorf("gerar docx: %w", err)
	}
	return Arquivo{Nome: nomeDoArquivo(d.Nome) + ".docx", Bytes: docx}, nil
}

// ExportarPDF converte o mesmo .docx do download; qualquer falha da conversão é ErrPDFIndisponivel.
func ExportarPDF(ctx context.Context, b Banco, e Exportador, tenant, id pgtype.UUID) (Arquivo, error) {
	a, err := ExportarDocx(ctx, b, e, tenant, id)
	if err != nil {
		return Arquivo{}, err
	}
	pdf, err := e.PDFDeDocx(ctx, tenant, a.Bytes)
	if err != nil {
		return Arquivo{}, fmt.Errorf("%w: %w", ErrPDFIndisponivel, err)
	}
	return Arquivo{Nome: strings.TrimSuffix(a.Nome, ".docx") + ".pdf", Bytes: pdf}, nil
}

// nomeDoArquivo deixa letras, números, hífen e sublinhado; espaço e o resto viram hífen, até 80 runas.
func nomeDoArquivo(nome string) string {
	var s strings.Builder
	hifen := false
	for _, r := range strings.TrimSpace(nome) {
		ok := unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
		switch {
		case ok:
			s.WriteRune(r)
			hifen = false
		case !hifen && s.Len() > 0:
			s.WriteRune('-')
			hifen = true
		}
	}
	limpo := []rune(strings.TrimRight(s.String(), "-"))
	if len(limpo) > 80 {
		limpo = []rune(strings.TrimRight(string(limpo[:80]), "-"))
	}
	if len(limpo) == 0 {
		return "documento"
	}
	return string(limpo)
}

// RotasExportar entrega o Word e o PDF dos documentos (spec 090); sem exportador, as duas respondem 503.
func RotasExportar(v sessao.Validador, b Banco, e Exportador) []rota.Rota {
	proteger := func(h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/documentos-producao/{id}/docx", Handler: proteger(exportarHTTP(b, e, mimeDocx, ExportarDocx))},
		{Metodo: http.MethodGet, Caminho: "/v1/documentos-producao/{id}/pdf", Handler: proteger(exportarHTTP(b, e, mimePDF, ExportarPDF))},
	}
}

type exportar func(context.Context, Banco, Exportador, pgtype.UUID, pgtype.UUID) (Arquivo, error)

func exportarHTTP(b Banco, e Exportador, tipo string, f exportar) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		if e == nil {
			// dono antes da dependência: de outro tenant é 404 mesmo sem exportador
			if _, err := VerDocumento(r.Context(), b, tenant, id); errors.Is(err, ErrNaoEncontrado) {
				sessao.Problema(w, http.StatusNotFound, "Documento não encontrado")
				return
			} else if err != nil {
				falhar(w, r, "exportar documento", err)
				return
			}
			sessao.Problema(w, http.StatusServiceUnavailable, "exportação indisponível no servidor")
			return
		}
		a, err := f(r.Context(), b, e, tenant, id)
		switch {
		case errors.Is(err, ErrNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, "Documento não encontrado")
			return
		case errors.Is(err, ErrPDFIndisponivel):
			slog.ErrorContext(r.Context(), "producao: exportar pdf", "documento_id", id.String(), "erro", err)
			sessao.Problema(w, http.StatusServiceUnavailable, "não foi possível gerar o PDF agora, tente de novo; o Word continua disponível")
			return
		case err != nil:
			falhar(w, r, "exportar documento", err)
			return
		}
		w.Header().Set("Content-Type", tipo)
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": a.Nome}))
		if _, err := w.Write(a.Bytes); err != nil {
			slog.WarnContext(r.Context(), "producao: escrever arquivo", "erro", err)
		}
	}
}
