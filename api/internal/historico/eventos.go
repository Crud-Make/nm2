package historico

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// EventoPermissao é uma mudança de permissão de um registro (contrato EventoPermissaoHistorica). Antes e depois vêm
// do banco já no formato RetratoPermissaoHistorica (função retrato_permissao_historica da 0237); antes nulo = não
// havia linha de permissão.
type EventoPermissao struct {
	ID               string          `json:"id"`
	IDExterno        string          `json:"idExterno"`
	Origem           string          `json:"origem"`
	Antes            json.RawMessage `json:"antes"`
	Depois           json.RawMessage `json:"depois"`
	VersaoPermissoes int64           `json:"versaoPermissoes"`
	Por              string          `json:"por"`
	PorNome          *string         `json:"porNome"`
	Em               time.Time       `json:"em"`
	usuario          pgtype.UUID
}

// PaginaEventos é a resposta do GET dos eventos de permissão.
type PaginaEventos struct {
	Itens         []EventoPermissao `json:"itens"`
	ProximoCursor string            `json:"proximoCursor,omitempty"`
}

// ListarEventos lista os eventos de permissão da fotografia do mais novo ao mais antigo, opcionalmente de um só
// registro (idExterno), paginados por cursor. Só admin; fotografia de outro escritório é ErrNaoEncontrado, conferida
// antes de ler os eventos.
func (m *Modulo) ListarEventos(ctx context.Context, quem sessao.Identidade, foto pgtype.UUID, idExterno, cursor string, tamanho int) (PaginaEventos, error) {
	if len(idExterno) > 40 {
		return PaginaEventos{}, ErrPedidoInvalido{"ID do ClickUp longo demais"}
	}
	categoria := "eventos|" + idExterno
	antesDe, err := lerCursorEventos(cursor, foto, categoria)
	if err != nil {
		return PaginaEventos{}, err
	}
	q := db.New(m.pool)
	if err := fotografiaDoAdmin(ctx, q, quem, foto); err != nil {
		return PaginaEventos{}, err
	}
	linhas, err := q.ListarEventosPermissoesHistoricas(ctx, db.ListarEventosPermissoesHistoricasParams{TenantID: quem.TenantID,
		FotografiaID: foto, IDExterno: idExterno, AntesDe: antesDe, Limite: int32(tamanho) + 1}) //nolint:gosec // até 101
	if err != nil {
		return PaginaEventos{}, fmt.Errorf("listar eventos de permissão: %w", err)
	}
	p := PaginaEventos{Itens: make([]EventoPermissao, 0, len(linhas))}
	for i, l := range linhas {
		if i == tamanho {
			p.ProximoCursor = escreverCursorReconciliacao(foto, categoria, linhas[i-1].ID.String())
			break
		}
		p.Itens = append(p.Itens, eventoDaLinha(l))
	}
	if err := m.nomesDosEventos(ctx, quem.TenantID, p.Itens); err != nil {
		return PaginaEventos{}, err
	}
	return p, nil
}

// lerCursorEventos usa o cursor das listagens de admin do módulo, com o id do último evento como posição.
func lerCursorEventos(cursor string, foto pgtype.UUID, categoria string) (pgtype.UUID, error) {
	var antesDe pgtype.UUID
	ultimo, err := lerCursorReconciliacao(cursor, foto, categoria)
	if err != nil || ultimo == "" {
		return antesDe, err
	}
	if antesDe.Scan(ultimo) != nil {
		return antesDe, ErrCursorInvalido
	}
	return antesDe, nil
}

func eventoDaLinha(l db.ListarEventosPermissoesHistoricasRow) EventoPermissao {
	return EventoPermissao{ID: l.ID.String(), IDExterno: l.IDExterno, Origem: l.Origem, Antes: l.Antes,
		Depois: l.Depois, VersaoPermissoes: l.VersaoPermissoes, Por: l.UsuarioID.String(), Em: l.CriadoEm.Time,
		usuario: l.UsuarioID}
}

// nomesDosEventos é o ponto único onde o nome de quem mudou entra no evento (porNome). Enquanto a fonte de nomes de
// usuários não está ligada ao módulo, porNome sai nulo, como o contrato prevê para usuário sem nome.
func (m *Modulo) nomesDosEventos(_ context.Context, _ pgtype.UUID, _ []EventoPermissao) error {
	return nil
}
