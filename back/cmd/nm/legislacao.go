package main

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente"
	"github.com/Crud-Make/nm2/back/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/back/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/back/internal/producao"
)

// embedderDaPlataforma é o embedding com a chave da OpenAI da Central (spec 025): a carga do acervo (spec 054, Q5) e
// a busca do agente e da Fundamentação. Sem Client.Timeout: o prazo é por chamada, pelo contexto.
func embedderDaPlataforma(f *chaves.Fonte) *embedding.OpenAI {
	return embedding.NovoOpenAI(f.De(chaves.OpenAI), &http.Client{})
}

// leiDoAgente entrega o acervo de legislação ao turno do agente no formato dele (agente.Legislacao).
type leiDoAgente struct{ a *producao.Acervo }

func (l leiDoAgente) Buscar(ctx context.Context, tenant pgtype.UUID, pergunta, norma string, limite int, ensaio bool) ([]agente.ArtigoLei, error) {
	achados, err := l.a.Consultar(ctx, tenant, pergunta, norma, limite, ensaio)
	if err != nil {
		return nil, err
	}
	artigos := make([]agente.ArtigoLei, 0, len(achados))
	for _, a := range achados {
		artigos = append(artigos, agente.ArtigoLei{Norma: a.Norma, Artigo: a.Numero, Texto: a.Texto, URLFonte: a.URLFonte})
	}
	return artigos, nil
}
