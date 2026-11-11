package minutas

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// planoReferencia é o número de minutas por mês do plano pago do MinutaIA (spec 056, item 28).
const planoReferencia = 100

// ErrSoOProprio é o atendente pedindo o painel de outra pessoa: vira 403.
var ErrSoOProprio = errors.New("minutas: o atendente só vê o próprio uso")

// PedidoPainel é quem pede e o recorte; VeTodos é gestor ou admin.
type PedidoPainel struct {
	TenantID   pgtype.UUID
	UsuarioID  pgtype.UUID
	VeTodos    bool
	Mes        string
	AdvogadoID pgtype.UUID
}

// PainelUso são as contagens e o custo de um advogado, ou a soma deles, no mês.
type PainelUso struct {
	Minutas       int     `json:"minutas"`
	Chats         int     `json:"chats"`
	Analises      int     `json:"analises"`
	Exportadas    int     `json:"exportadas"`
	Descartadas   int     `json:"descartadas"`
	Revisoes      int     `json:"revisoes"`
	CustoCentavos float64 `json:"custoCentavos"`
	TempoMedioSeg *int    `json:"tempoMedioSeg,omitempty"`
}

// UsoDoAdvogado é a linha de uma pessoa no painel.
type UsoDoAdvogado struct {
	PainelUso
	AdvogadoID string `json:"advogadoId"`
	Nome       string `json:"nome"`
}

// PainelMinutas é o uso do MinutoNM no mês, como sai na API.
type PainelMinutas struct {
	Mes             string          `json:"mes"`
	PlanoReferencia int             `json:"planoReferencia"`
	Total           PainelUso       `json:"total"`
	Advogados       []UsoDoAdvogado `json:"advogados"`
}

// usoLido é a linha do banco: a soma e a contagem das prontas dão a média ponderada do total.
type usoLido struct {
	UsoDoAdvogado
	prontas int
	somaSeg float64
}

// Painel conta o uso do mês por quem criou; o atendente só vê a própria linha.
func (m *Modulo) Painel(ctx context.Context, p PedidoPainel, agora time.Time) (PainelMinutas, error) {
	mes, inicio, fim, err := intervaloDoMes(p.Mes, agora)
	if err != nil {
		return PainelMinutas{}, err
	}
	if !p.VeTodos {
		if p.AdvogadoID.Valid && p.AdvogadoID != p.UsuarioID {
			return PainelMinutas{}, ErrSoOProprio
		}
		p.AdvogadoID = p.UsuarioID
	}
	linhas, err := m.lerUso(ctx, p.TenantID, p.AdvogadoID, inicio, fim)
	if err != nil {
		return PainelMinutas{}, err
	}
	return montarPainel(mes, linhas), nil
}

func montarPainel(mes string, linhas []usoLido) PainelMinutas {
	sort.SliceStable(linhas, func(i, j int) bool { return linhas[i].CustoCentavos > linhas[j].CustoCentavos })
	out := PainelMinutas{Mes: mes, PlanoReferencia: planoReferencia, Advogados: make([]UsoDoAdvogado, 0, len(linhas))}
	prontas, soma := 0, 0.0
	for _, l := range linhas {
		l.TempoMedioSeg = media(l.somaSeg, l.prontas)
		out.Advogados = append(out.Advogados, l.UsoDoAdvogado)
		somarUso(&out.Total, l.PainelUso)
		prontas, soma = prontas+l.prontas, soma+l.somaSeg
	}
	out.Total.TempoMedioSeg = media(soma, prontas)
	return out
}

func somarUso(total *PainelUso, u PainelUso) {
	total.Minutas += u.Minutas
	total.Chats += u.Chats
	total.Analises += u.Analises
	total.Exportadas += u.Exportadas
	total.Descartadas += u.Descartadas
	total.Revisoes += u.Revisoes
	total.CustoCentavos += u.CustoCentavos
}

// media em segundos inteiros; sem minuta pronta, ausente.
func media(somaSeg float64, prontas int) *int {
	if prontas == 0 {
		return nil
	}
	s := int(somaSeg/float64(prontas) + 0.5)
	return &s
}
