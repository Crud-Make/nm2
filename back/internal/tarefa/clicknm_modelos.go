package tarefa

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

const tituloModeloRepetido = "Já há template com esse nome"

// ModeloStatus é um template de status (contrato ModeloStatus).
type ModeloStatus struct {
	ID        string        `json:"id"`
	Nome      string        `json:"nome"`
	DeFabrica bool          `json:"deFabrica"`
	Itens     []StatusLista `json:"itens"`
}

// ListarModelos devolve os templates do escritório; sem nenhum, nascem os 4 de fábrica (a semente é idempotente).
func ListarModelos(ctx context.Context, b Transacional, tenant pgtype.UUID) ([]ModeloStatus, error) {
	var rows []db.ListarModelosStatusRow
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		if rows, err = q.ListarModelosStatus(ctx, tenant); err != nil || len(rows) > 0 {
			return err
		}
		// só o tenant sem nenhum template paga a semeadura
		if err := q.SemearModelosStatus(ctx, tenant); err != nil {
			return fmt.Errorf("semear modelos: %w", err)
		}
		rows, err = q.ListarModelosStatus(ctx, tenant)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("listar modelos: %w", err)
	}
	modelos := []ModeloStatus{}
	for _, r := range rows {
		if n := len(modelos); n == 0 || modelos[n-1].ID != r.ModeloID.String() {
			modelos = append(modelos, ModeloStatus{ID: r.ModeloID.String(), Nome: r.ModeloNome, DeFabrica: r.DeFabrica})
		}
		m := &modelos[len(modelos)-1]
		m.Itens = append(m.Itens, StatusLista{ID: r.ID.String(), Nome: r.Nome, Cor: r.Cor, Grupo: r.Grupo, Ordem: r.Ordem})
	}
	return modelos, nil
}

// SalvarModelo grava os status em vigor no nó como template novo; nome repetido é 422 e a mesma chave (nula = sem
// repetição protegida) devolve o template já salvo.
func SalvarModelo(ctx context.Context, b Transacional, quem sessao.Identidade, nome, tipo string, donoID, chave pgtype.UUID) (ModeloStatus, error) {
	nome = strings.TrimSpace(nome)
	if nome == "" || utf8.RuneCountInString(nome) > 60 {
		return ModeloStatus{}, ErrPedidoInvalido
	}
	m := ModeloStatus{Nome: nome}
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := carregarNo(ctx, q, quem, tipo, donoID)
		if err != nil {
			return err
		}
		vigor, err := q.StatusDoDono(ctx, db.StatusDoDonoParams{TenantID: quem.TenantID, Dono: n.donoID})
		if err != nil {
			return fmt.Errorf("status do dono: %w", err)
		}
		id, err := q.CriarModeloStatus(ctx, db.CriarModeloStatusParams{TenantID: quem.TenantID, Nome: nome, Chave: chave})
		if errors.Is(err, pgx.ErrNoRows) {
			return modeloRepetido(ctx, q, quem.TenantID, chave, &m)
		}
		if err != nil {
			return fmt.Errorf("criar modelo: %w", err)
		}
		m.ID = id.String()
		m.Itens, err = copiarParaModelo(ctx, q, quem.TenantID, id, vigor)
		return err
	})
	return m, err
}

// modeloRepetido devolve em m o template que a chave já salvou; sem ele, o conflito foi o nome (422).
func modeloRepetido(ctx context.Context, q *db.Queries, tenant, chave pgtype.UUID, m *ModeloStatus) error {
	if !chave.Valid {
		return regra422(tituloModeloRepetido)
	}
	r, err := q.ModeloPorChave(ctx, db.ModeloPorChaveParams{TenantID: tenant, Chave: chave})
	if errors.Is(err, pgx.ErrNoRows) {
		return regra422(tituloModeloRepetido)
	}
	if err != nil {
		return fmt.Errorf("modelo por chave: %w", err)
	}
	rows, err := q.StatusDoDono(ctx, db.StatusDoDonoParams{TenantID: tenant, Dono: r.ID})
	if err != nil {
		return fmt.Errorf("status do modelo: %w", err)
	}
	m.ID, m.Nome, m.Itens = r.ID.String(), r.Nome, statusDe(rows)
	return nil
}

func copiarParaModelo(ctx context.Context, q *db.Queries, tenant, modelo pgtype.UUID, vigor []db.StatusDoDonoRow) ([]StatusLista, error) {
	p := db.GravarStatusDoDonoParams{TenantID: tenant, ModeloID: modelo}
	for _, s := range vigor {
		p.Ids = append(p.Ids, pgtype.UUID{})
		p.Nomes, p.Cores = append(p.Nomes, s.Nome), append(p.Cores, s.Cor)
		p.Grupos, p.Ordens = append(p.Grupos, s.Grupo), append(p.Ordens, s.Ordem)
	}
	if _, err := q.GravarStatusDoDono(ctx, p); err != nil {
		return nil, fmt.Errorf("gravar status do modelo: %w", err)
	}
	rows, err := q.StatusDoDono(ctx, db.StatusDoDonoParams{TenantID: tenant, Dono: modelo})
	if err != nil {
		return nil, fmt.Errorf("status do modelo: %w", err)
	}
	return statusDe(rows), nil
}
