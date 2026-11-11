package marketing

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/marketing/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Anotar grava o conteúdo como Ideia com o autor da sessão; a mesma chave devolve o já anotado (cenários 11 e 21).
func Anotar(ctx context.Context, b Banco, quem sessao.Identidade, c Campos, chave pgtype.UUID) (Conteudo, error) {
	c = c.aparar()
	if titulo := c.conferir(); titulo != "" {
		return Conteudo{}, &ErrRegra{titulo}
	}
	id, err := db.New(b).AnotarConteudo(ctx, db.AnotarConteudoParams{
		TenantID: quem.TenantID, Titulo: c.Titulo, Tema: textoOuNulo(c.Tema), Canal: c.Canal, Formato: c.Formato,
		Roteiro: textoOuNulo(c.Roteiro), Link: textoOuNulo(c.Link), FonteNome: textoOuNulo(c.FonteNome),
		ChaveIdempotencia: chave, CriadoPor: quem.UsuarioID,
	})
	if err != nil {
		return Conteudo{}, fmt.Errorf("anotar conteúdo: %w", err)
	}
	return Ver(ctx, b, quem.TenantID, id)
}

type corpoAnotar struct {
	Titulo    string  `json:"titulo"`
	Tema      string  `json:"tema"`
	Canal     *string `json:"canal"`
	Formato   *string `json:"formato"`
	Roteiro   string  `json:"roteiro"`
	Link      string  `json:"link"`
	FonteNome string  `json:"fonteNome"`
}

func (c corpoAnotar) campos() Campos {
	f := Campos{Titulo: c.Titulo, Tema: c.Tema, Canal: "instagram", Formato: "post", Roteiro: c.Roteiro, Link: c.Link, FonteNome: c.FonteNome}
	if c.Canal != nil {
		f.Canal = *c.Canal
	}
	if c.Formato != nil {
		f.Formato = *c.Formato
	}
	return f
}

func anotarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var chave pgtype.UUID
		if h := r.Header.Get("Idempotency-Key"); h != "" && chave.Scan(h) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key inválida")
			return
		}
		var c corpoAnotar
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		conteudo, err := Anotar(r.Context(), b, quem, c.campos(), chave)
		if err != nil {
			falhar(w, r, "anotar conteúdo", err)
			return
		}
		responder(w, http.StatusCreated, conteudo)
	}
}
