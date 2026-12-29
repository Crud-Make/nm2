package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// EdicaoVisualizacao é o corpo do PATCH; ausente = não muda.
type EdicaoVisualizacao struct {
	Nome          *string             `json:"nome"`
	Config        *ConfigVisualizacao `json:"config"`
	Privada       *bool               `json:"privada"`
	Protegida     *bool               `json:"protegida"`
	Fixada        *bool               `json:"fixada"`
	Padrao        *bool               `json:"padrao"`
	SalvarSozinho *bool               `json:"salvarSozinho"`
}

func (e EdicaoVisualizacao) vazia() bool {
	return e.Nome == nil && e.Config == nil && e.Privada == nil && e.Protegida == nil && e.Fixada == nil &&
		e.Padrao == nil && e.SalvarSozinho == nil
}

// soDoCriador: privada, protegida e salvar sozinho só quem criou muda.
func (e EdicaoVisualizacao) soDoCriador() bool {
	return e.Privada != nil || e.Protegida != nil || e.SalvarSozinho != nil
}

func valorOu(novo *bool, atual bool) bool {
	if novo != nil {
		return *novo
	}
	return atual
}

// EditarVisualizacao muda a visualização; a privada de outra pessoa é 404, sem permissão é 403, privada não é padrão
// e a padrão só sai marcando outra.
func EditarVisualizacao(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, id pgtype.UUID, e EdicaoVisualizacao) (Visualizacao, error) {
	if e.vazia() {
		return Visualizacao{}, ErrPedidoInvalido
	}
	var v db.Visualizaco
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		v, err = editarVisualizacao(ctx, db.New(tx), quem, id, e)
		return err
	})
	if err != nil {
		return Visualizacao{}, err
	}
	return umaVisualizacao(ctx, d, quem, v)
}

func editarVisualizacao(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID, e EdicaoVisualizacao) (db.Visualizaco, error) {
	if e.Padrao != nil {
		if err := travarArvore(ctx, q, quem.TenantID); err != nil {
			return db.Visualizaco{}, err
		}
	}
	v, err := buscarVisualizacao(ctx, q, quem, id)
	if err != nil {
		return v, err
	}
	if err := conferirEdicaoVisualizacao(v, quem, e); err != nil {
		return v, err
	}
	p, err := paramsDaEdicao(ctx, q, quem, v, e)
	if err != nil {
		return v, err
	}
	eraPrivada := v.Privada
	if v, err = q.EditarVisualizacao(ctx, p); semLinha(err) {
		return v, proibido()
	} else if err != nil {
		return v, fmt.Errorf("editar visualização: %w", err)
	}
	if eraPrivada && !v.Privada {
		if err := q.ApagarResumoPainel(ctx, db.ApagarResumoPainelParams{TenantID: quem.TenantID, VisualizacaoID: v.ID}); err != nil {
			return v, fmt.Errorf("apagar resumo do painel aberto: %w", err)
		}
	}
	if e.Padrao != nil && *e.Padrao != v.Padrao {
		return trocarPadrao(ctx, q, quem, v.ID, *e.Padrao)
	}
	return v, nil
}

func conferirEdicaoVisualizacao(v db.Visualizaco, quem sessao.Identidade, e EdicaoVisualizacao) error {
	if !podeEditar(v, quem) || (e.soDoCriador() && !criador(v, quem)) {
		return proibido()
	}
	if valorOu(e.Privada, v.Privada) && valorOu(e.Padrao, v.Padrao) {
		return regra422(tituloPrivadaPadrao)
	}
	if v.Padrao && e.Padrao != nil && !*e.Padrao {
		return regra422(tituloPadraoSemOutra)
	}
	return nil
}

func paramsDaEdicao(ctx context.Context, q *db.Queries, quem sessao.Identidade, v db.Visualizaco, e EdicaoVisualizacao) (db.EditarVisualizacaoParams, error) {
	p := db.EditarVisualizacaoParams{TenantID: quem.TenantID, ID: v.ID, UsuarioID: quem.UsuarioID,
		VeTodos: PodeVerPrivado(quem.Papel), Privada: BoolDe(e.Privada), Protegida: BoolDe(e.Protegida),
		Fixada: BoolDe(e.Fixada), SalvarSozinho: BoolDe(e.SalvarSozinho)}
	if e.Nome != nil {
		nome, ok := nomeVisualizacao(*e.Nome)
		if !ok {
			return p, ErrPedidoInvalido
		}
		p.Nome = pgtype.Text{String: nome, Valid: true}
	}
	if e.Config != nil {
		config, err := configGravavel(ctx, q, quem, donoDaLinha(v), *e.Config)
		if err != nil {
			return p, err
		}
		p.Config = config
	}
	return p, nil
}

// BoolDe é o bool do corpo como boolean; nil é nulo.
func BoolDe(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *b, Valid: true}
}
