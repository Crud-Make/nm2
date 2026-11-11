package minutas

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// envioTimbrado: imagem do cabeçalho, PNG ou JPEG até 2 MB (spec 019).
var envioTimbrado = envioArquivo{maximo: 2 << 20, aceitos: []string{mimePNG, mimeJPEG}, rotulo: "PNG ou JPEG"}

// timbradoJSON é o schema Timbrado do contrato.
type timbradoJSON struct {
	ID       string    `json:"id"`
	Mime     string    `json:"mime"`
	Tamanho  int64     `json:"tamanho"`
	CriadoEm time.Time `json:"criadoEm"`
}

// verTimbrado é o GET /v1/timbrado: a própria imagem, 404 quando o escritório ainda não subiu.
func (a *Arquivos) verTimbrado(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	t, err := db.New(a.pool).AcharTimbrado(r.Context(), tenant)
	if errors.Is(err, pgx.ErrNoRows) {
		sessao.Problema(w, http.StatusNotFound, "sem timbrado")
		return
	}
	if err != nil {
		erroInternoArquivo(w, r, "buscar timbrado", err)
		return
	}
	f, err := a.disco.abrir(tenant.String(), t.ID.String())
	if err != nil {
		erroInternoArquivo(w, r, "abrir timbrado", err)
		return
	}
	defer f.Close() //nolint:errcheck // só leitura
	w.Header().Set("Content-Type", t.Mime)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-cache")
	http.ServeContent(w, r, "", t.CriadoEm.Time, f)
}

// trocarTimbrado é o PUT /v1/timbrado (admin): a imagem nova ocupa o lugar da antiga.
func (a *Arquivos) trocarTimbrado(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	rec, ok := a.receberArquivo(w, r, quem.TenantID.String(), envioTimbrado)
	if !ok {
		return
	}
	t, err := a.guardarTimbrado(r.Context(), db.TrocarTimbradoParams{
		TenantID: quem.TenantID, NomeArquivo: rec.nome, Mime: rec.mime, Tamanho: rec.temp.tamanho,
		Sha256: rec.temp.soma, CriadoPor: quem.UsuarioID,
	}, rec.temp)
	if err != nil {
		erroInternoArquivo(w, r, "trocar timbrado", err)
		return
	}
	escreverJSONArquivos(w, http.StatusOK, timbradoJSON{ID: t.ID.String(), Mime: t.Mime, Tamanho: t.Tamanho, CriadoEm: t.CriadoEm.Time})
}
