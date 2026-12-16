package conhecimento

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// iaFalsa transcreve o PDF com um texto fixo e conta as chamadas.
type iaFalsa struct{ pdfs int }

func (f *iaFalsa) LerImagem(context.Context, pgtype.UUID, string, []byte) (string, error) {
	return "", nil
}
func (f *iaFalsa) Transcrever(context.Context, pgtype.UUID, string, []byte) (string, error) {
	return "", nil
}
func (f *iaFalsa) LerPDF(context.Context, pgtype.UUID, []byte) (string, error) {
	f.pdfs++
	return "Contrato de honorários assinado em 2026.", nil
}

func TestTrechosDe_PDFSemTextoVaiAoOCRETextoViraTrecho(t *testing.T) {
	s := servicoComDisco(t)
	falsa := &iaFalsa{}
	s.LigarMidia(falsa)
	trechos, estado, motivo, err := s.trechosDe(t.Context(), arquivoGuardado(t, s, pdfVazio()))
	if err != nil || estado != "" || motivo != "" {
		t.Fatalf("estado %q motivo %q err %v", estado, motivo, err)
	}
	if falsa.pdfs != 1 || len(trechos) != 1 || !strings.Contains(trechos[0], "Contrato de honorários") {
		t.Fatalf("chamadas %d trechos %q", falsa.pdfs, trechos)
	}
}
