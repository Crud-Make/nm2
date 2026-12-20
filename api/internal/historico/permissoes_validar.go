package historico

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ResultadoLote é a resposta do PUT: quantos registros mudaram e a versão nova das permissões.
type ResultadoLote struct {
	Atualizados      int64 `json:"atualizados"`
	VersaoPermissoes int64 `json:"versaoPermissoes"`
	ids              []string
}

// ValidarPermissoes grava as dimensões do lote e sobe a versão das permissões na mesma transação; versão lida
// diferente da atual é ErrPermissoesMudaram (outra pessoa validou antes) e nada muda. Repetir o mesmo PUT cai aí.
func (m *Modulo) ValidarPermissoes(ctx context.Context, quem sessao.Identidade, foto pgtype.UUID, l LotePermissoes) (ResultadoLote, error) {
	ids, err := l.normalizar()
	if err != nil {
		return ResultadoLote{}, err
	}
	if err := m.referenciasDoTenant(ctx, quem, l); err != nil {
		return ResultadoLote{}, err
	}
	res := ResultadoLote{ids: ids}
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := fotografiaDoAdmin(ctx, q, quem, foto); err != nil {
			return err
		}
		v, err := q.SubirVersaoPermissoes(ctx, db.SubirVersaoPermissoesParams{TenantID: quem.TenantID, Esperada: l.VersaoPermissoes})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPermissoesMudaram
		}
		if err != nil {
			return fmt.Errorf("subir versão das permissões: %w", err)
		}
		params := parametrosDoLote(quem, foto, ids, l)
		params.Versao = v // o evento de cada registro mudado leva a versão nova (mesmo comando do upsert)
		n, err := q.ValidarPermissoesEmLote(ctx, params)
		if err != nil {
			return traduzirLote(err)
		}
		res.Atualizados, res.VersaoPermissoes = n, v
		return nil
	})
	return res, err
}

// errFonteAusente: o módulo foi montado sem a fonte que confere a referência; a conferência falha fechada (500).
var errFonteAusente = errors.New("historico: fonte de conferência não ligada")

// referenciasDoTenant recusa espaço ou cliente identificado que não existe no escritório (a 0232 não tem FK de espaço
// nem de cliente; spec 094, Fase 2, item 1). Fonte nil ou com erro recusa: a conferência nunca é pulada.
func (m *Modulo) referenciasDoTenant(ctx context.Context, quem sessao.Identidade, l LotePermissoes) error {
	if quem.Papel != sessao.Admin {
		return ErrNaoEncontrado
	}
	if d := l.Espaco; d != nil && d.Estado == Identificada {
		if m.fontes.EspacosVisiveis == nil {
			return fmt.Errorf("espaços do escritório: %w", errFonteAusente)
		}
		espacos, err := m.fontes.EspacosVisiveis(ctx, quem)
		if err != nil {
			return fmt.Errorf("espaços do escritório: %w", err)
		}
		if !slices.Contains(espacos, d.EspacoID) {
			return ErrPedidoInvalido{"espaço não encontrado"}
		}
	}
	if d := l.Cliente; d != nil && d.Estado == Identificada {
		if m.fontes.ClientesValidos == nil {
			return fmt.Errorf("clientes do escritório: %w", errFonteAusente)
		}
		clientes, err := m.fontes.ClientesValidos(ctx, quem.TenantID)
		if err != nil {
			return fmt.Errorf("clientes do escritório: %w", err)
		}
		if !slices.Contains(clientes, d.ClienteID) {
			return ErrPedidoInvalido{"cliente não encontrado"}
		}
	}
	return nil
}

// traduzirLote: o CHECK de estado ou outra recusa do banco vira erro embrulhado.
func traduzirLote(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23503" {
		return ErrPedidoInvalido{"referência não encontrada"}
	}
	return fmt.Errorf("validar permissões em lote: %w", err)
}

func parametrosDoLote(quem sessao.Identidade, foto pgtype.UUID, ids []string, l LotePermissoes) db.ValidarPermissoesEmLoteParams {
	p := db.ValidarPermissoesEmLoteParams{TenantID: quem.TenantID, FotografiaID: foto, Ids: ids, UsuarioID: quem.UsuarioID,
		Areas: []string{}}
	if d := l.Espaco; d != nil {
		p.MexeEspaco, p.EspacoEstado, p.EspacoID = true, d.Estado, d.EspacoID
	}
	if d := l.Area; d != nil {
		p.MexeArea, p.AreaEstado = true, d.Estado
		if d.Areas != nil {
			p.Areas = d.Areas
		}
	}
	if d := l.Cliente; d != nil {
		p.MexeCliente, p.ClienteEstado, p.ClienteID = true, d.Estado, d.ClienteID
	}
	if d := l.Direcao; d != nil {
		p.MexeDirecao, p.DirecaoEstado = true, d.Estado
		p.RestritaDirecao = d.RestritaDirecao != nil && *d.RestritaDirecao
	}
	return p
}
