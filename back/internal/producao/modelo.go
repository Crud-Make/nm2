package producao

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/producao/internal/db"
)

// Títulos de 422 que dizem o campo (spec 034, cenário 33).
const (
	tituloTipoInvalido   = "Tipo inválido: use peticao ou documento"
	tituloCategoriaVazia = "Categoria é obrigatória"
	tituloNomeVazio      = "Nome é obrigatório"
)

// NovoModelo é o modelo já conferido, para criar ou editar.
type NovoModelo struct {
	Tipo, Area, Categoria, Nome, Descricao, PalavrasChave, Conteudo string
}

type corpoModelo struct {
	Tipo          string `json:"tipo"`
	Area          string `json:"area"`
	Categoria     string `json:"categoria"`
	Nome          string `json:"nome"`
	Descricao     string `json:"descricao"`
	PalavrasChave string `json:"palavrasChave"`
	Conteudo      string `json:"conteudo"`
}

// formatoValido confere os tamanhos do contrato (400).
func (c corpoModelo) formatoValido() bool {
	n := utf8.RuneCountInString
	return n(c.Area) <= 80 && n(c.Categoria) <= 80 && n(c.Nome) <= 160 && n(c.Descricao) <= 2000 &&
		n(c.PalavrasChave) <= 500 && n(c.Conteudo) <= 200000
}

// novo devolve o modelo conferido ou o título do 422.
func (c corpoModelo) novo() (NovoModelo, string) {
	m := NovoModelo{
		Tipo: c.Tipo, Area: strings.TrimSpace(c.Area), Categoria: strings.TrimSpace(c.Categoria),
		Nome: strings.TrimSpace(c.Nome), Descricao: strings.TrimSpace(c.Descricao),
		PalavrasChave: strings.TrimSpace(c.PalavrasChave), Conteudo: c.Conteudo,
	}
	switch {
	case !tipos[m.Tipo]:
		return m, tituloTipoInvalido
	case m.Categoria == "":
		return m, tituloCategoriaVazia
	case m.Nome == "":
		return m, tituloNomeVazio
	}
	return m, ""
}

// modeloComAutor monta a resposta de criar e editar, com o nome do autor.
func modeloComAutor(ctx context.Context, b Banco, nomes Nomes, usuarioID pgtype.UUID, m db.ModeloProducao) (Modelo, error) {
	quem, err := nomes(ctx, m.TenantID, []pgtype.UUID{m.AutorID})
	if err != nil {
		return Modelo{}, fmt.Errorf("nome do autor: %w", err)
	}
	favorito, err := db.New(b).EhFavorito(ctx, db.EhFavoritoParams{TenantID: m.TenantID, ModeloID: m.ID, UsuarioID: usuarioID})
	if err != nil {
		return Modelo{}, fmt.Errorf("favorito do modelo: %w", err)
	}
	r := Modelo{
		ID: m.ID.String(), Tipo: m.Tipo, Area: m.Area.String, Categoria: m.Categoria, Nome: m.Nome,
		Descricao: m.Descricao.String, PalavrasChave: m.PalavrasChave.String, Conteudo: m.Conteudo,
		Favorito: favorito, CriadoEm: m.CriadoEm.Time, AtualizadoEm: m.AtualizadoEm.Time,
	}
	if m.AutorID.Valid {
		r.Autor = &Pessoa{ID: m.AutorID.String(), Nome: quem[m.AutorID]}
	}
	return r, nil
}
