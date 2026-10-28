package processo

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Situações do processo (spec 026, cenário 1).
const (
	Ativo     = "ativo"
	Suspenso  = "suspenso"
	Arquivado = "arquivado"
)

func situacaoValida(s string) bool { return s == Ativo || s == Suspenso || s == Arquivado }

// Processo é a linha da lista e o cabeçalho da ficha. DiasParado conta, no calendário de São Paulo, da última
// movimentação real ou, sem nenhuma, do cadastro (spec 026, cenário 4).
type Processo struct {
	ID                 pgtype.UUID
	NumeroCNJ          string
	Cliente            *Cliente
	LigadoPor          string
	Area               string
	ParteContraria     string
	Situacao           string
	SegredoJustica     bool
	UltimaMovimentacao time.Time // zero = nenhuma
	DiasParado         int
	ProximoPrazo       time.Time // zero = nenhum em aberto
}

// Ficha é o processo com a linha do tempo, a mais recente primeiro (spec 026, cenário 3).
type Ficha struct {
	Processo
	LinhaDoTempo []Movimentacao
}

type processoJSON struct {
	ID                 string       `json:"id"`
	NumeroCNJ          string       `json:"numeroCnj"`
	Tribunal           string       `json:"tribunal,omitempty"`
	Cliente            *clienteJSON `json:"cliente,omitempty"`
	LigadoPor          string       `json:"ligadoPor"`
	Area               string       `json:"area,omitempty"`
	ParteContraria     string       `json:"parteContraria,omitempty"`
	Situacao           string       `json:"situacao"`
	SegredoJustica     bool         `json:"segredoJustica"`
	UltimaMovimentacao string       `json:"ultimaMovimentacao,omitempty"`
	DiasParado         int          `json:"diasParado"`
	ProximoPrazo       string       `json:"proximoPrazo,omitempty"`
}

type fichaJSON struct {
	processoJSON
	LinhaDoTempo []movimentacaoJSON `json:"linhaDoTempo"`
}

func (p Processo) paraJSON() processoJSON {
	j := processoJSON{
		ID: p.ID.String(), NumeroCNJ: p.NumeroCNJ, Tribunal: Tribunal(p.NumeroCNJ), LigadoPor: p.LigadoPor,
		Area: p.Area, ParteContraria: p.ParteContraria, Situacao: p.Situacao, SegredoJustica: p.SegredoJustica,
		UltimaMovimentacao: dataOuVazio(p.UltimaMovimentacao), DiasParado: p.DiasParado,
		ProximoPrazo: dataOuVazio(p.ProximoPrazo),
	}
	if p.Cliente != nil {
		j.Cliente = &clienteJSON{ID: p.Cliente.ID.String(), Nome: p.Cliente.Nome}
	}
	return j
}

func (f Ficha) paraJSON() fichaJSON {
	j := fichaJSON{processoJSON: f.Processo.paraJSON(), LinhaDoTempo: make([]movimentacaoJSON, len(f.LinhaDoTempo))}
	for i, m := range f.LinhaDoTempo {
		j.LinhaDoTempo[i] = m.paraJSON()
	}
	return j
}

func dataOuVazio(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.DateOnly)
}
