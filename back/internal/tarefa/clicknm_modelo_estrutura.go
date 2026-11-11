package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Títulos do 422 dos templates de estrutura.
const (
	tituloNomeModeloEstrutura   = "Nome do template deve ter de 1 a 60 caracteres"
	tituloModeloEstruturaRepete = "Já existe um template com esse nome"
	tituloModeloEstruturaFalta  = "Template de estrutura não encontrado"
)

// ModeloEstrutura é o schema ModeloEstrutura.
type ModeloEstrutura struct {
	ID       string    `json:"id"`
	Nome     string    `json:"nome"`
	Tipo     string    `json:"tipo"`
	CriadoEm time.Time `json:"criadoEm"`
}

// SalvarComoTemplate grava a estrutura do nó (pastas, listas, status, campos e funções, nunca tarefas) num template
// novo (spec 055-A2, item 9). Nome repetido no escritório é 422; a mesma chave devolve o já salvo.
func SalvarComoTemplate(ctx context.Context, b Transacional, quem sessao.Identidade, tipo string, id pgtype.UUID, nome string, chave pgtype.UUID) (ModeloEstrutura, error) {
	nome = strings.TrimSpace(nome)
	if n := utf8.RuneCountInString(nome); n < 1 || n > 60 || temNUL(nome) {
		return ModeloEstrutura{}, regra422(tituloNomeModeloEstrutura)
	}
	var m db.CriarModeloEstruturaRow
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := carregarNoA2(ctx, q, quem, tipo, id, false)
		if err != nil {
			return err
		}
		e, err := capturarEstrutura(ctx, q, quem.TenantID, n, true)
		if err != nil {
			return err
		}
		bruto, err := json.Marshal(e)
		if err != nil {
			return fmt.Errorf("estrutura do template: %w", err)
		}
		m, err = q.CriarModeloEstrutura(ctx, db.CriarModeloEstruturaParams{TenantID: quem.TenantID, Nome: nome, Tipo: tipo,
			Estrutura: bruto, CriadoPor: quem.UsuarioID, Chave: chave})
		return modeloGravado(ctx, q, quem.TenantID, chave, &m, err)
	})
	return ModeloEstrutura{ID: m.ID.String(), Nome: m.Nome, Tipo: m.Tipo, CriadoEm: m.CriadoEm.Time}, err
}

// modeloGravado trata a chave repetida (devolve o já salvo) e o nome repetido (422).
func modeloGravado(ctx context.Context, q *db.Queries, tenant, chave pgtype.UUID, m *db.CriarModeloEstruturaRow, err error) error {
	if semLinha(err) && chave.Valid {
		r, err := q.ModeloEstruturaPorChave(ctx, db.ModeloEstruturaPorChaveParams{TenantID: tenant, Chave: chave})
		*m = db.CriarModeloEstruturaRow(r)
		return embrulhar("template por chave", err)
	}
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok && pe.Code == "23505" {
		return regra422(tituloModeloEstruturaRepete)
	}
	return embrulhar("criar template", err)
}

// ListarModelosEstrutura devolve os templates do escritório (tipo vazio = todos).
func ListarModelosEstrutura(ctx context.Context, b Banco, tenant pgtype.UUID, tipo string) ([]ModeloEstrutura, error) {
	rows, err := db.New(b).ListarModelosEstrutura(ctx, db.ListarModelosEstruturaParams{TenantID: tenant, Tipo: textoOuNulo(tipo)})
	if err != nil {
		return nil, fmt.Errorf("listar templates de estrutura: %w", err)
	}
	ms := make([]ModeloEstrutura, 0, len(rows))
	for _, r := range rows {
		ms = append(ms, ModeloEstrutura{ID: r.ID.String(), Nome: r.Nome, Tipo: r.Tipo, CriadoEm: r.CriadoEm.Time})
	}
	return ms, nil
}

// estruturaDoModelo lê o template pelo id do corpo; inválido, inexistente, de outro tenant ou de outro tipo é 422.
func estruturaDoModelo(ctx context.Context, q *db.Queries, tenant pgtype.UUID, idCorpo, tipo string) (estruturaNo, error) {
	var id pgtype.UUID
	var e estruturaNo
	if id.Scan(idCorpo) != nil {
		return e, regra422(tituloModeloEstruturaFalta)
	}
	m, err := q.BuscarModeloEstrutura(ctx, db.BuscarModeloEstruturaParams{TenantID: tenant, ID: id})
	if semLinha(err) || (err == nil && m.Tipo != tipo) {
		return e, regra422(tituloModeloEstruturaFalta)
	}
	if err != nil {
		return e, fmt.Errorf("buscar template: %w", err)
	}
	if err := json.Unmarshal(m.Estrutura, &e); err != nil {
		return e, fmt.Errorf("ler template: %w", err)
	}
	return e, nil
}
