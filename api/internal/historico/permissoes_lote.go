package historico

import (
	"errors"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Estados de cada dimensão de permissão (spec 094, cenário 11).
const (
	Identificada    = "identificada"
	LiberadaAdmin   = "liberada_admin"
	NaoIdentificada = "nao_identificada"
	maxLote         = 600
)

// ErrPedidoInvalido é o pedido fora da regra; a mensagem vai para o Problema (sem dado do registro).
type ErrPedidoInvalido struct{ Motivo string }

func (e ErrPedidoInvalido) Error() string { return "historico: pedido inválido: " + e.Motivo }

// DimensaoPermissao é o estado de uma dimensão e o valor que a identifica (contrato DimensaoPermissao).
type DimensaoPermissao struct {
	Estado          string      `json:"estado"`
	EspacoID        pgtype.UUID `json:"espacoId,omitzero"`
	Areas           []string    `json:"areas,omitempty"`
	ClienteID       pgtype.UUID `json:"clienteId,omitzero"`
	RestritaDirecao *bool       `json:"restritaDirecao,omitempty"`
}

// LotePermissoes é o corpo do PUT: os IDs, a versão lida e as dimensões que mudam (ausente = fica como está).
type LotePermissoes struct {
	IDsExternos      []string           `json:"idsExternos"`
	VersaoPermissoes int64              `json:"versaoPermissoes"`
	Espaco           *DimensaoPermissao `json:"espaco,omitempty"`
	Area             *DimensaoPermissao `json:"area,omitempty"`
	Cliente          *DimensaoPermissao `json:"cliente,omitempty"`
	Direcao          *DimensaoPermissao `json:"direcao,omitempty"`
}

// normalizar confere o lote e devolve os IDs sem repetição, em ordem; cada dimensão só guarda o valor que o
// estado pede (identificada leva o valor; liberada e não identificada, nenhum).
func (l *LotePermissoes) normalizar() ([]string, error) {
	if len(l.IDsExternos) == 0 || len(l.IDsExternos) > maxLote {
		return nil, ErrPedidoInvalido{"de 1 a 600 IDs por lote"}
	}
	for _, id := range l.IDsExternos {
		if id == "" || len(id) > 40 {
			return nil, ErrPedidoInvalido{"ID do ClickUp vazio ou longo demais"}
		}
	}
	if l.Espaco == nil && l.Area == nil && l.Cliente == nil && l.Direcao == nil {
		return nil, ErrPedidoInvalido{"informe ao menos uma dimensão"}
	}
	err := errors.Join(validarDimensao(l.Espaco, func(d *DimensaoPermissao) bool { return d.EspacoID.Valid }),
		validarDimensao(l.Area, func(d *DimensaoPermissao) bool { return len(d.Areas) > 0 && sessao.AreasValidas(d.Areas) }),
		validarDimensao(l.Cliente, func(d *DimensaoPermissao) bool { return d.ClienteID.Valid }),
		validarDimensao(l.Direcao, func(d *DimensaoPermissao) bool { return d.RestritaDirecao != nil }))
	if err != nil {
		return nil, err
	}
	ids := slices.Clone(l.IDsExternos)
	slices.Sort(ids)
	return slices.Compact(ids), nil
}

func validarDimensao(d *DimensaoPermissao, temValor func(*DimensaoPermissao) bool) error {
	switch {
	case d == nil:
		return nil
	case d.Estado == Identificada && !temValor(d):
		return ErrPedidoInvalido{"dimensão identificada sem o valor que a identifica"}
	case d.Estado == Identificada:
		return nil
	case d.Estado == LiberadaAdmin || d.Estado == NaoIdentificada:
		*d = DimensaoPermissao{Estado: d.Estado}
		return nil
	}
	return ErrPedidoInvalido{"estado de dimensão desconhecido"}
}
