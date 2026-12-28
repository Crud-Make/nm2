package historico

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Decisões da revisão dos sanitizados (spec 094, Fase 2, item 4).
const (
	DecisaoLiberar        = "liberar"
	DecisaoManterRestrito = "manter_restrito"
	maxRevisao            = 200
)

// PedidoRevisao é o corpo do POST da revisão.
type PedidoRevisao struct {
	IDsExternos      []string `json:"idsExternos"`
	Decisao          string   `json:"decisao"`
	Motivo           string   `json:"motivo"`
	VersaoPermissoes int64    `json:"versaoPermissoes"`
}

// RevisaoGravada é a resposta do POST; ignorados (IDs que não estão na fotografia) só vão para a auditoria.
type RevisaoGravada struct {
	Revisados        int64 `json:"revisados"`
	VersaoPermissoes int64 `json:"versaoPermissoes"`
	ignorados        int
}

// validar confere o pedido como o contrato: 1 a 200 IDs sem repetir, decisão conhecida, motivo de 5 a 500 caracteres.
func (p PedidoRevisao) validar() error {
	if len(p.IDsExternos) == 0 || len(p.IDsExternos) > maxRevisao {
		return ErrPedidoInvalido{"de 1 a 200 IDs por revisão"}
	}
	vistos := make(map[string]bool, len(p.IDsExternos))
	for _, id := range p.IDsExternos {
		if id == "" || len(id) > 40 {
			return ErrPedidoInvalido{"ID do ClickUp vazio ou longo demais"}
		}
		if vistos[id] {
			return ErrPedidoInvalido{"ID repetido na revisão"}
		}
		vistos[id] = true
	}
	if p.Decisao != DecisaoLiberar && p.Decisao != DecisaoManterRestrito {
		return ErrPedidoInvalido{"decisão desconhecida"}
	}
	if n := utf8.RuneCountInString(p.Motivo); !utf8.ValidString(p.Motivo) || n < 5 || n > 500 {
		return ErrPedidoInvalido{"motivo deve ter de 5 a 500 caracteres"}
	}
	return nil
}

// Revisar grava a decisão de cada ID que existe na fotografia; liberar tira o a_revisar e manter_restrito o põe de
// volta (desfaz um liberar por engano). Tudo numa transação que começa subindo a versão das permissões (versão lida
// diferente = ErrPermissoesMudaram e nada muda). Só admin.
func (m *Modulo) Revisar(ctx context.Context, quem sessao.Identidade, foto pgtype.UUID, p PedidoRevisao) (RevisaoGravada, error) {
	if err := p.validar(); err != nil {
		return RevisaoGravada{}, err
	}
	var res RevisaoGravada
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := fotografiaDoAdmin(ctx, q, quem, foto); err != nil {
			return err
		}
		v, err := q.SubirVersaoPermissoes(ctx, db.SubirVersaoPermissoesParams{TenantID: quem.TenantID, Esperada: p.VersaoPermissoes})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPermissoesMudaram
		}
		if err != nil {
			return fmt.Errorf("subir versão das permissões: %w", err)
		}
		ids, err := idsNaFotografia(ctx, q, quem.TenantID, foto, p.IDsExternos)
		if err != nil {
			return err
		}
		if err := gravarDecisoes(ctx, q, quem, foto, ids, p, v); err != nil {
			return err
		}
		res = RevisaoGravada{Revisados: int64(len(ids)), VersaoPermissoes: v, ignorados: len(p.IDsExternos) - len(ids)}
		return nil
	})
	return res, err
}

// idsNaFotografia devolve, em ordem, os IDs pedidos que existem na fotografia (o resto é ignorado).
func idsNaFotografia(ctx context.Context, q *db.Queries, tenant, foto pgtype.UUID, pedidos []string) ([]string, error) {
	linhas, err := q.RegistrosDaFotografia(ctx, db.RegistrosDaFotografiaParams{TenantID: tenant, FotografiaID: foto})
	if err != nil {
		return nil, fmt.Errorf("registros da fotografia: %w", err)
	}
	ids := make([]string, 0, len(pedidos))
	for _, l := range linhas {
		if slices.Contains(pedidos, l.IDExterno) {
			ids = append(ids, l.IDExterno)
		}
	}
	return ids, nil
}

// gravarDecisoes grava a decisão e muda o a_revisar; o mesmo comando grava o evento de permissão de cada registro
// mudado (versão nova v), então falhou o evento, a transação desfaz tudo.
func gravarDecisoes(ctx context.Context, q *db.Queries, quem sessao.Identidade, foto pgtype.UUID, ids []string, p PedidoRevisao, v int64) error {
	if len(ids) == 0 {
		return nil
	}
	linhas := make([]db.GravarRevisaoParams, 0, len(ids))
	for _, id := range ids {
		linhas = append(linhas, db.GravarRevisaoParams{TenantID: quem.TenantID, FotografiaID: foto, IDExterno: id,
			Decisao: p.Decisao, Motivo: p.Motivo, UsuarioID: quem.UsuarioID})
	}
	if _, err := q.GravarRevisao(ctx, linhas); err != nil {
		return fmt.Errorf("gravar revisão: %w", err)
	}
	if p.Decisao == DecisaoLiberar {
		if _, err := q.LiberarRevisao(ctx, db.LiberarRevisaoParams{TenantID: quem.TenantID, FotografiaID: foto, Ids: ids,
			Versao: v, UsuarioID: quem.UsuarioID}); err != nil {
			return fmt.Errorf("liberar revisão: %w", err)
		}
		return nil
	}
	// manter_restrito volta o a_revisar: desfaz um liberar anterior (spec 094, Fase 2, revisão).
	if _, err := q.RestringirRevisao(ctx, db.RestringirRevisaoParams{TenantID: quem.TenantID, FotografiaID: foto, Ids: ids,
		Versao: v, UsuarioID: quem.UsuarioID}); err != nil {
		return fmt.Errorf("restringir revisão: %w", err)
	}
	return nil
}

// UltimaRevisao é a decisão mais recente sobre o registro.
type UltimaRevisao struct {
	Decisao string    `json:"decisao"`
	Motivo  string    `json:"motivo"`
	Por     string    `json:"por"`
	PorNome *string   `json:"porNome"`
	Em      time.Time `json:"em"`
}

// RegistroEmRevisao é um item do GET (contrato RegistroEmRevisao): só a cópia sanitizada e os caminhos.
type RegistroEmRevisao struct {
	IDExterno         string             `json:"idExterno"`
	Linha             int32              `json:"linha"`
	Titulo            *string            `json:"titulo"`
	CamposSanitizados []string           `json:"camposSanitizados"`
	Trechos           []trechoSanitizado `json:"trechos"`
	ARevisar          bool               `json:"aRevisar"`
	UltimaRevisao     *UltimaRevisao     `json:"ultimaRevisao"`
}

// PaginaRevisao é a resposta do GET da revisão.
type PaginaRevisao struct {
	Itens            []RegistroEmRevisao `json:"itens"`
	VersaoPermissoes int64               `json:"versaoPermissoes"`
	ProximoCursor    string              `json:"proximoCursor,omitempty"`
}
