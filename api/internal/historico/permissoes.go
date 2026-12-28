package historico

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// PermissaoRegistro é a permissão de um registro por dimensão (contrato PermissaoRegistroHistorico).
type PermissaoRegistro struct {
	IDExterno       string            `json:"idExterno"`
	Espaco          DimensaoPermissao `json:"espaco"`
	Area            DimensaoPermissao `json:"area"`
	Cliente         DimensaoPermissao `json:"cliente"`
	Direcao         DimensaoPermissao `json:"direcao"`
	VisivelAEquipe  bool              `json:"visivelAEquipe"`
	ARevisar        bool              `json:"aRevisar"`
	ValidadaPor     *string           `json:"validadaPor"`
	ValidadaPorNome *string           `json:"validadaPorNome"`
	ValidadaEm      *time.Time        `json:"validadaEm"`
	EspacoNome      *string           `json:"espacoNome"`
	ClienteNome     *string           `json:"clienteNome"`
	ClienteTravado  bool              `json:"clienteTravado"`
}

// PaginaPermissoes é a resposta do GET de permissões.
type PaginaPermissoes struct {
	Itens            []PermissaoRegistro `json:"itens"`
	VersaoPermissoes int64               `json:"versaoPermissoes"`
	ProximoCursor    string              `json:"proximoCursor,omitempty"`
}

// fotografiaDoAdmin confere que quem pede é admin e que a fotografia é do tenant; senão, não encontrada.
func fotografiaDoAdmin(ctx context.Context, q *db.Queries, quem sessao.Identidade, foto pgtype.UUID) error {
	if quem.Papel != sessao.Admin {
		return ErrNaoEncontrado
	}
	_, err := q.LerFotografia(ctx, db.LerFotografiaParams{TenantID: quem.TenantID, ID: foto})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrado
	}
	if err != nil {
		return fmt.Errorf("ler fotografia: %w", err)
	}
	return nil
}

// ListarPermissoes lista a permissão de cada registro da fotografia, filtrada pela situação e paginada por ID.
func (m *Modulo) ListarPermissoes(ctx context.Context, quem sessao.Identidade, foto pgtype.UUID, situacao, cursor string, tamanho int) (PaginaPermissoes, error) {
	if !slices.Contains([]string{"", "restrito", "liberado", "a_revisar"}, situacao) {
		return PaginaPermissoes{}, ErrPedidoInvalido{"situação desconhecida"}
	}
	depois, err := lerCursorReconciliacao(cursor, foto, "permissoes|"+situacao)
	if err != nil {
		return PaginaPermissoes{}, err
	}
	q := db.New(m.pool)
	if err := fotografiaDoAdmin(ctx, q, quem, foto); err != nil {
		return PaginaPermissoes{}, err
	}
	travados, err := m.travadosDoAdmin(ctx, quem)
	if err != nil {
		return PaginaPermissoes{}, err
	}
	versao, err := q.LerVersaoPermissoes(ctx, quem.TenantID)
	if err != nil {
		return PaginaPermissoes{}, fmt.Errorf("ler versão das permissões: %w", err)
	}
	linhas, err := q.ListarPermissoesHistoricas(ctx, db.ListarPermissoesHistoricasParams{TenantID: quem.TenantID,
		FotografiaID: foto, Depois: depois, Situacao: situacao, Limite: int32(tamanho) + 1}) //nolint:gosec // até 101
	if err != nil {
		return PaginaPermissoes{}, fmt.Errorf("listar permissões: %w", err)
	}
	p := PaginaPermissoes{Itens: make([]PermissaoRegistro, 0, len(linhas)), VersaoPermissoes: versao}
	if len(linhas) > tamanho {
		p.ProximoCursor = escreverCursorReconciliacao(foto, "permissoes|"+situacao, linhas[tamanho-1].IDExterno)
		linhas = linhas[:tamanho]
	}
	n := m.nomesDasPermissoes(ctx, quem.TenantID, linhas)
	for _, l := range linhas {
		p.Itens = append(p.Itens, permissaoDaLinha(l, travados, n))
	}
	return p, nil
}

// travadosDoAdmin lê os clientes travados para o "visível à equipe" da tela; sem a fonte, a listagem falha.
func (m *Modulo) travadosDoAdmin(ctx context.Context, quem sessao.Identidade) ([]pgtype.UUID, error) {
	if m.fontes.ClientesTravados == nil {
		return nil, fmt.Errorf("clientes travados: fonte não ligada")
	}
	cctx, cancelar := context.WithTimeout(ctx, prazoFonte)
	defer cancelar()
	travados, err := m.fontes.ClientesTravados(cctx, quem.TenantID)
	if err != nil {
		return nil, fmt.Errorf("clientes travados: %w", err)
	}
	return travados, nil
}

func permissaoDaLinha(l db.ListarPermissoesHistoricasRow, travados []pgtype.UUID, n nomesDaPagina) PermissaoRegistro {
	p := PermissaoRegistro{IDExterno: l.IDExterno, ARevisar: l.ARevisar,
		Espaco:  dimensaoLida(l.EspacoEstado, DimensaoPermissao{EspacoID: l.EspacoID}),
		Area:    dimensaoLida(l.AreaEstado, DimensaoPermissao{Areas: l.Areas}),
		Cliente: dimensaoLida(l.ClienteEstado, DimensaoPermissao{ClienteID: l.ClienteID}),
		Direcao: dimensaoLida(l.DirecaoEstado, DimensaoPermissao{RestritaDirecao: &l.RestritaDirecao})}
	p.VisivelAEquipe = !l.ARevisar && !slices.Contains([]string{p.Espaco.Estado, p.Area.Estado, p.Cliente.Estado,
		p.Direcao.Estado}, NaoIdentificada) && (!l.ClienteID.Valid || !slices.Contains(travados, l.ClienteID))
	p.ClienteTravado = l.ClienteID.Valid && slices.Contains(travados, l.ClienteID)
	if l.ValidadaPor.Valid {
		s := l.ValidadaPor.String()
		p.ValidadaPor = &s
		p.ValidadaPorNome = nomeOuNil(n.usuarios, l.ValidadaPor)
	}
	if l.EspacoEstado == Identificada {
		p.EspacoNome = nomeOuNil(n.espacos, l.EspacoID)
	}
	if l.ClienteEstado == Identificada {
		p.ClienteNome = nomeOuNil(n.clientes, l.ClienteID)
	}
	if l.ValidadaEm.Valid {
		p.ValidadaEm = &l.ValidadaEm.Time
	}
	return p
}

// dimensaoLida só mostra o valor quando a dimensão está identificada.
func dimensaoLida(estado string, valor DimensaoPermissao) DimensaoPermissao {
	if estado != Identificada {
		return DimensaoPermissao{Estado: estado}
	}
	valor.Estado = estado
	return valor
}
