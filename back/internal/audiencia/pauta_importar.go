package audiencia

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// EnvioPauta é o formulário do "Importar pauta" (033-D, item 25).
type EnvioPauta struct {
	Sistema, Mes, NomeArquivo string
	PDF                       []byte
}

// validar confere sistema, mês (AAAA-MM) e PDF pelo conteúdo, nunca pelo nome (item 26).
func (e EnvioPauta) validar() (pgtype.Date, error) {
	if len(e.PDF) > PautaMaxima {
		return pgtype.Date{}, ErrPautaGrande
	}
	s := strings.TrimSpace(e.Sistema)
	if s == "" || utf8.RuneCountInString(s) > 100 {
		return pgtype.Date{}, fmt.Errorf("%w: Selecione o sistema", ErrPautaInvalida)
	}
	mes, err := time.Parse("2006-01", e.Mes)
	if err != nil {
		return pgtype.Date{}, fmt.Errorf("%w: Mês de referência inválido", ErrPautaInvalida)
	}
	if !bytes.HasPrefix(e.PDF, []byte("%PDF-")) {
		return pgtype.Date{}, fmt.Errorf("%w: Anexe o PDF da pauta", ErrPautaInvalida)
	}
	return pgtype.Date{Time: mes, Valid: true}, nil
}

// Importar grava o PDF cifrado e depois a linha em aguardando_leitura; nada externo com transação aberta.
// Se o registro falha, o arquivo sai (cenário 34). A mesma Idempotency-Key devolve a pauta já criada.
func (p *Pautas) Importar(ctx context.Context, q sessao.Identidade, chave string, e EnvioPauta) (Pauta, error) {
	mes, err := e.validar()
	if err != nil {
		return Pauta{}, err
	}
	arquivo, err := novoArquivo()
	if err != nil {
		return Pauta{}, err
	}
	if err := p.gravar(q.TenantID, arquivo, e.PDF); err != nil {
		return Pauta{}, err
	}
	nome := e.NomeArquivo
	if nome == "" {
		nome = "pauta.pdf"
	}
	l, err := db.New(p.pool).CriarPauta(ctx, db.CriarPautaParams{
		TenantID: q.TenantID, Sistema: strings.TrimSpace(e.Sistema), MesReferencia: mes, ArquivoID: arquivo,
		NomeArquivo: nome, Tamanho: int64(len(e.PDF)), ChaveIdempotencia: textoOuNulo(chave), EnviadaPor: q.UsuarioID,
	})
	if err != nil || l.ArquivoID != arquivo {
		_ = p.raiz.Remove(caminhoPauta(q.TenantID, arquivo)) // registro falhou ou a chave já tem o seu arquivo
	}
	if err != nil {
		return Pauta{}, fmt.Errorf("criar pauta: %w", err)
	}
	v, err := db.New(p.pool).VerPauta(ctx, db.VerPautaParams{TenantID: q.TenantID, ID: l.ID})
	if err != nil {
		return Pauta{}, fmt.Errorf("ver pauta: %w", err)
	}
	return linhaPauta(v.ID, v.EnviadaPor, v.Sistema, v.MesReferencia, v.NomeArquivo, v.Tamanho, v.Status, v.CriadaEm, v.EnviadaPorNome), nil
}

// novoArquivo gera o nome do arquivo no disco (uuid v4).
func novoArquivo() (pgtype.UUID, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return pgtype.UUID{}, fmt.Errorf("gerar id: %w", err)
	}
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return pgtype.UUID{Bytes: b, Valid: true}, nil
}

// lerEnvio lê o multipart; o PDF passa de PautaMaxima vira ErrPautaGrande.
func lerEnvio(r *http.Request) (EnvioPauta, error) {
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		return EnvioPauta{}, err
	}
	defer r.MultipartForm.RemoveAll() //nolint:errcheck // limpeza do temporário
	f, h, err := r.FormFile("arquivo")
	if err != nil {
		return EnvioPauta{}, err
	}
	defer f.Close() //nolint:errcheck // só leitura
	pdf, err := io.ReadAll(io.LimitReader(f, PautaMaxima+1))
	if err != nil {
		return EnvioPauta{}, err
	}
	return EnvioPauta{Sistema: r.FormValue("sistema"), Mes: r.FormValue("mesReferencia"), NomeArquivo: h.Filename, PDF: pdf}, nil
}

func (p *Pautas) importarHTTP(w http.ResponseWriter, r *http.Request) {
	chave := r.Header.Get("Idempotency-Key")
	var k pgtype.UUID
	if chave != "" && k.Scan(chave) != nil {
		sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key inválida")
		return
	}
	e, err := lerEnvio(r)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "Envie sistema, mesReferencia e arquivo")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	pt, err := p.Importar(r.Context(), quem, chave, e)
	switch {
	case errors.Is(err, ErrPautaGrande):
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "O PDF passa de 20 MB")
	case errors.Is(err, ErrPautaInvalida):
		sessao.Problema(w, http.StatusUnprocessableEntity, strings.TrimPrefix(err.Error(), ErrPautaInvalida.Error()+": "))
	case err != nil:
		falhar(w, r, "importar pauta", err)
	default:
		responder(w, http.StatusCreated, pt)
	}
}
