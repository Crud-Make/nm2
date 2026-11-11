package marketing

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/marketing/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// transicoes é a tabela do cenário 12 pelo PATCH; publicado só pela conferência (cenário 14).
var transicoes = map[string][]string{
	Ideia:             {EmProducao, Arquivado},
	EmProducao:        {Ideia, AguardandoRevisao, Arquivado},
	AguardandoRevisao: {EmProducao, Arquivado},
	Publicado:         {Arquivado},
	Arquivado:         {Ideia},
}

// ErrMudouAntes é o conteúdo que outra pessoa moveu entre a leitura e a gravação; vira 409.
var ErrMudouAntes = errors.New("conteúdo mudou antes da gravação")

// podeMover diz se o PATCH leva de uma situação a outra; ficar onde está sempre pode.
func podeMover(de, para string) bool {
	return de == para || slices.Contains(transicoes[de], para)
}

// Mudanca é o PATCH: nil = não mexe; texto opcional vazio limpa.
type Mudanca struct {
	Titulo, Tema, Canal, Formato, Roteiro, Link, FonteNome, Situacao *string
}

// Editar muda os campos e a situação pela tabela de transições (cenários 12 e 14).
func Editar(ctx context.Context, b Banco, tenant, id pgtype.UUID, m Mudanca) (Conteudo, error) {
	atual, err := buscar(ctx, b, tenant, id)
	if err != nil {
		return Conteudo{}, err
	}
	c := m.sobre(atual).aparar()
	if titulo := c.conferir(); titulo != "" {
		return Conteudo{}, &ErrRegra{titulo}
	}
	situacao := valor(m.Situacao, atual.Situacao)
	if !podeMover(atual.Situacao, situacao) {
		return Conteudo{}, &ErrRegra{"Não dá para mover o conteúdo para esta situação"}
	}
	n, err := db.New(b).EditarConteudo(ctx, db.EditarConteudoParams{
		TenantID: tenant, ID: id, SituacaoLida: atual.Situacao, Situacao: situacao, Titulo: c.Titulo,
		Tema: textoOuNulo(c.Tema), Canal: c.Canal, Formato: c.Formato, Roteiro: textoOuNulo(c.Roteiro),
		Link: textoOuNulo(c.Link), FonteNome: textoOuNulo(c.FonteNome),
	})
	if err != nil {
		return Conteudo{}, fmt.Errorf("editar conteúdo: %w", err)
	}
	if n == 0 {
		return Conteudo{}, ErrMudouAntes
	}
	return Ver(ctx, b, tenant, id)
}

// sobre aplica a mudança aos campos atuais.
func (m Mudanca) sobre(l db.ConteudosMarketing) Campos {
	return Campos{
		Titulo: valor(m.Titulo, l.Titulo), Tema: valor(m.Tema, l.Tema.String), Canal: valor(m.Canal, l.Canal),
		Formato: valor(m.Formato, l.Formato), Roteiro: valor(m.Roteiro, l.Roteiro.String),
		Link: valor(m.Link, l.Link.String), FonteNome: valor(m.FonteNome, l.FonteNome.String),
	}
}

func valor(novo *string, atual string) string {
	if novo == nil {
		return atual
	}
	return *novo
}

func editarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := conteudoDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c struct {
			Titulo    *string `json:"titulo"`
			Tema      *string `json:"tema"`
			Canal     *string `json:"canal"`
			Formato   *string `json:"formato"`
			Roteiro   *string `json:"roteiro"`
			Link      *string `json:"link"`
			FonteNome *string `json:"fonteNome"`
			Situacao  *string `json:"situacao"`
		}
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		if c.Situacao != nil && !situacoes[*c.Situacao] {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Situação inválida")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		conteudo, err := Editar(r.Context(), b, tenant, id, Mudanca(c))
		if err != nil {
			falhar(w, r, "editar conteúdo", err)
			return
		}
		responder(w, http.StatusOK, conteudo)
	}
}
