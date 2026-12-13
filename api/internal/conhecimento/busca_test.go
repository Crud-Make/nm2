package conhecimento

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// embedderFalso dá um vetor por assunto: honorários, documentos ou o resto, ortogonais entre si.
type embedderFalso struct {
	err      error
	chamadas atomic.Int32
}

func (e *embedderFalso) Embedar(_ context.Context, textos []string) (embedding.Resultado, error) {
	e.chamadas.Add(1)
	if e.err != nil {
		return embedding.Resultado{}, e.err
	}
	r := embedding.Resultado{Tokens: len(textos)}
	for _, t := range textos {
		v := make([]float32, embedding.Dimensoes)
		switch t = strings.ToLower(t); {
		case strings.Contains(t, "honor"):
			v[0] = 1
		case strings.Contains(t, "document"):
			v[1] = 1
		default:
			v[2] = 1
		}
		r.Vetores = append(r.Vetores, v)
	}
	return r, nil
}

func TestAcimaDoLimiar_CortaNoCodigoEGuardaAMelhor(t *testing.T) {
	r := acimaDoLimiar([]Trecho{{Nota: 0.39}, {Nota: 0.2}}, 5)
	if len(r.Itens) != 0 || r.MelhorNota == nil || *r.MelhorNota != 0.39 || r.Limiar != Limiar {
		t.Fatalf("resultado = %+v", r)
	}
	r = acimaDoLimiar([]Trecho{{Nota: 0.9}, {Nota: 0.5}, {Nota: 0.4}, {Nota: 0.1}}, 2)
	if len(r.Itens) != 2 || r.Itens[1].Nota != 0.5 {
		t.Fatalf("itens = %+v", r.Itens)
	}
	if r = acimaDoLimiar(nil, 5); r.MelhorNota != nil || r.Itens == nil {
		t.Fatalf("sem candidato = %+v", r)
	}
}

func TestBuscar_SemChaveNaoVaiAoBanco(t *testing.T) {
	s := &Servico{embedder: &embedderFalso{err: embedding.ErrSemChave}}
	if _, err := s.Buscar(context.Background(), pgtype.UUID{}, "", "honorários?", 5, false); !errors.Is(err, ErrSemChave) {
		t.Fatalf("erro = %v, quero ErrSemChave", err)
	}
}

func TestTipoDoArquivo(t *testing.T) {
	casos := map[string]struct {
		dados  []byte
		tipo   string
		recusa string
	}{
		"pdf":   {[]byte("%PDF-1.7 ..."), tipoPDF, ""},
		"md":    {[]byte("# Áreas\n\nTrabalhista."), tipoTexto, ""},
		"docx":  {zipCom(t, "word/document.xml"), "", "PDF ou TXT"},
		"xlsx":  {zipCom(t, "xl/workbook.xml"), "", "PDF ou TXT"},
		"png":   {[]byte("\x89PNG\r\n\x1a\n\x00\x00"), tipoImagem, ""},
		"jpeg":  {[]byte("\xFF\xD8\xFF\xE0\x00\x10JFIF\x00"), tipoImagem, ""},
		"mp3":   {[]byte("ID3\x04\x00\x00\x00\x00"), tipoAudio, ""},
		"ogg":   {[]byte("OggS\x00\x02\x00\x00"), tipoAudio, ""},
		"m4a":   {[]byte("\x00\x00\x00\x20ftypM4A \x00"), tipoAudio, ""},
		"wav":   {[]byte("RIFF\x24\x00\x00\x00WAVEfmt "), tipoAudio, ""},
		"vazio": {[]byte("  \n"), "", "foto ou áudio"},
	}
	for nome, c := range casos {
		tipo, err := tipoDoArquivo(c.dados)
		rec, _ := errors.AsType[*recusaArquivo](err)
		if tipo != c.tipo || c.recusa != "" && (rec == nil || !strings.Contains(rec.detalhe, c.recusa)) {
			t.Errorf("%s: tipo %q, erro %v", nome, tipo, err)
		}
	}
}

func zipCom(t *testing.T, parte string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	if _, err := z.Create(parte); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

func TestEnviar_DocxRecusaEnsinandoAConverter(t *testing.T) {
	s := &Servico{}
	h := servidor.New(nil, "dev", s.Rotas(sessoesFalsas{"adm": {Papel: sessao.Admin}})...)
	var corpo bytes.Buffer
	mp := multipart.NewWriter(&corpo)
	_ = mp.WriteField("nome", "Tabela")
	w, _ := mp.CreateFormFile("arquivo", "tabela.docx")
	_, _ = w.Write(zipCom(t, "word/document.xml"))
	_ = mp.Close()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/conhecimento/fontes/arquivo", &corpo)
	req.Header.Set("Content-Type", mp.FormDataContentType())
	req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "adm", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	if resp.Code != http.StatusUnprocessableEntity || !strings.Contains(resp.Body.String(), "PDF ou TXT") {
		t.Fatalf("resposta = %d %s", resp.Code, resp.Body)
	}
}

// Spec 027, cenário 9: a busca do Testar acha os trechos, mas não grava a consulta nem emite o evento.
func TestBuscar_EnsaioNaoGravaNemEmite(t *testing.T) {
	b := novaBase(t)
	b.indexada(t, b.a, "FAQ do A", tipoFAQ, faqHonorarios)
	var log bytes.Buffer
	antigo := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(antigo) })
	r, err := b.s.Buscar(t.Context(), b.a.TenantID, "", "e os honorários?", 5, true)
	if err != nil || len(r.Itens) != 1 {
		t.Fatalf("itens = %+v (%v)", r.Itens, err)
	}
	var consultas int
	if err := b.pool.QueryRow(t.Context(), "SELECT count(*) FROM consultas_conhecimento WHERE tenant_id = $1",
		b.a.TenantID).Scan(&consultas); err != nil || consultas != 0 {
		t.Fatalf("consultas gravadas no ensaio = %d (%v)", consultas, err)
	}
	if strings.Contains(log.String(), EventoConsultado) {
		t.Errorf("o ensaio emitiu %s", EventoConsultado)
	}
}
