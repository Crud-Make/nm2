package formulario

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// EntradaFormulario é o corpo do POST e do PATCH do formulário; nil é ausente (no PATCH, "não muda").
type EntradaFormulario struct {
	Nome      *string               `json:"nome"`
	Descricao *string               `json:"descricao"`
	Perguntas *[]PerguntaFormulario `json:"perguntas"`
	Config    *ConfigFormulario     `json:"config"`
}

func (e EntradaFormulario) vazia() bool {
	return e.Nome == nil && e.Descricao == nil && e.Perguntas == nil && e.Config == nil
}

// formularioConferido é a entrada conferida e já em JSON; nil é "não muda".
type formularioConferido struct {
	perguntas, config []byte
}

// conferirEntrada confere textos, perguntas e config, sem banco e depois no banco, contra a lista do formulário.
func conferirEntrada(ctx context.Context, q *db.Queries, quem sessao.Identidade, lista pgtype.UUID, e EntradaFormulario) (formularioConferido, error) {
	var saida formularioConferido
	if err := textosDoFormulario(e.Nome, e.Descricao); err != nil {
		return saida, err
	}
	var ps []PerguntaFormulario
	var ids idsDaConfig
	var err error
	if e.Perguntas != nil {
		if ps, err = conferirPerguntas(*e.Perguntas); err != nil {
			return saida, err
		}
		saida.perguntas, _ = json.Marshal(ps) // struct só com texto, bool e slice: não falha
	}
	if e.Config != nil {
		var c ConfigFormulario
		if c, ids, err = conferirConfigFormulario(*e.Config); err != nil {
			return saida, err
		}
		saida.config, _ = json.Marshal(c) // idem
	}
	return saida, conferirNoBanco(ctx, q, quem, lista, ps, ids)
}

// novoToken são 32 bytes aleatórios em base64url, o formato que o CHECK da 0142 exige.
func novoToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // crypto/rand nunca devolve erro: falhando, derruba o processo
	return base64.RawURLEncoding.EncodeToString(b)
}

// CriarFormulario cria o formulário na lista, despublicado; a mesma Idempotency-Key devolve o já criado.
func CriarFormulario(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, lista pgtype.UUID, e EntradaFormulario, chave pgtype.UUID) (Formulario, error) {
	q := db.New(b)
	if _, err := tarefa.ListaVisivel(ctx, q, quem, lista); err != nil {
		return Formulario{}, err
	}
	if e.Nome == nil {
		return Formulario{}, tarefa.ErrPedidoInvalido
	}
	if e.Perguntas == nil {
		e.Perguntas = &[]PerguntaFormulario{}
	}
	if e.Config == nil {
		c := configPadrao()
		e.Config = &c
	}
	if e.Descricao == nil {
		e.Descricao = new(string)
	}
	c, err := conferirEntrada(ctx, q, quem, lista, e)
	if err != nil {
		return Formulario{}, err
	}
	f, err := q.CriarFormulario(ctx, db.CriarFormularioParams{TenantID: quem.TenantID, ListaID: lista, Nome: *e.Nome,
		Descricao: *e.Descricao, Perguntas: c.perguntas, Config: c.config, Token: novoToken(), CriadoPor: quem.UsuarioID, Chave: chave})
	if errors.Is(err, pgx.ErrNoRows) {
		f, err = q.FormularioPorChave(ctx, db.FormularioPorChaveParams{TenantID: quem.TenantID, Chave: chave})
	}
	if err != nil {
		return Formulario{}, fmt.Errorf("criar formulário: %w", err)
	}
	return VerFormulario(ctx, b, quem, f.ID)
}

// EditarFormulario muda o que veio; o publicado continua publicado com o mesmo link.
func EditarFormulario(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, id pgtype.UUID, e EntradaFormulario) (Formulario, error) {
	q := db.New(b)
	atual, err := buscarFormulario(ctx, q, quem, id)
	if err != nil {
		return Formulario{}, err
	}
	if e.vazia() {
		return Formulario{}, tarefa.ErrPedidoInvalido
	}
	c, err := conferirEntrada(ctx, q, quem, atual.ListaID, e)
	if err != nil {
		return Formulario{}, err
	}
	_, err = q.EditarFormulario(ctx, db.EditarFormularioParams{TenantID: quem.TenantID, ID: id, Nome: tarefa.TextoDe(e.Nome),
		Descricao: tarefa.TextoDe(e.Descricao), Perguntas: c.perguntas, Config: c.config})
	if errors.Is(err, pgx.ErrNoRows) {
		return Formulario{}, ErrFormularioNaoEncontrado
	}
	if err != nil {
		return Formulario{}, fmt.Errorf("editar formulário: %w", err)
	}
	return VerFormulario(ctx, b, quem, id)
}
