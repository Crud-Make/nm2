package bi

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/bi/internal/db"
)

// JanelasPosVenda são as janelas da tela (spec 039, item 14); 30 é o padrão.
var JanelasPosVenda = map[int]bool{7: true, 30: true, 60: true, 90: true}

// Aniversario é uma ocasião de aniversário dentro da janela (item 15).
type Aniversario struct {
	ClienteID string  `json:"clienteId"`
	Nome      string  `json:"nome"`
	ContatoID *string `json:"contatoId"`
	Data      string  `json:"data"`
	Dias      int     `json:"dias"`
	Idade     int     `json:"idade"`
	Ocasiao   string  `json:"ocasiao"`
}

// ClienteSemNascimento vai para a lista de preencher ali mesmo (item 18).
type ClienteSemNascimento struct {
	ClienteID string `json:"clienteId"`
	Nome      string `json:"nome"`
}

// ContatoFeito é um registro do "Já falamos" (item 21).
type ContatoFeito struct {
	ClienteID     string    `json:"clienteId"`
	Nome          string    `json:"nome"`
	Motivo        string    `json:"motivo"`
	Ocasiao       string    `json:"ocasiao"`
	Canal         string    `json:"canal"`
	Observacao    *string   `json:"observacao"`
	RegistradoPor string    `json:"registradoPor"`
	RegistradoEm  time.Time `json:"registradoEm"`
}

// PainelPosVenda é a aba "Pós-venda". Benefício e marco dependem dos recebimentos (038) e vêm null até a parte deles.
type PainelPosVenda struct {
	Janela         int                    `json:"janela"`
	Aniversarios   []Aniversario          `json:"aniversarios"`
	Beneficio      []struct{}             `json:"beneficio"`
	Marcos         []struct{}             `json:"marcos"`
	SemNascimento  []ClienteSemNascimento `json:"semNascimento"`
	JaFalamos      []ContatoFeito         `json:"jaFalamos"`
	Contatos30d    int64                  `json:"contatos30Dias"`
	ClientesNaBase int                    `json:"clientesNaBase"`
}

// PosVenda monta o painel da janela; só lê, não envia nada (item 20).
func (m *Modulo) PosVenda(ctx context.Context, tenant pgtype.UUID, janela int) (PainelPosVenda, error) {
	q := db.New(m.pool)
	clientes, err := q.ClientesDoPosVenda(ctx, tenant)
	if err != nil {
		return PainelPosVenda{}, fmt.Errorf("clientes do pós-venda: %w", err)
	}
	hoje := diaEmSaoPaulo(m.agora())
	p := PainelPosVenda{Janela: janela, Aniversarios: []Aniversario{}, SemNascimento: []ClienteSemNascimento{}, ClientesNaBase: len(clientes)}
	for _, c := range clientes {
		if !c.Nascimento.Valid {
			p.SemNascimento = append(p.SemNascimento, ClienteSemNascimento{ClienteID: c.ID.String(), Nome: c.Nome})
			continue
		}
		if a, ok := aniversarioNaJanela(c, hoje, janela); ok {
			p.Aniversarios = append(p.Aniversarios, a)
		}
	}
	if p.Aniversarios, err = m.semRegistrados(ctx, q, tenant, p.Aniversarios); err != nil {
		return PainelPosVenda{}, err
	}
	if p.JaFalamos, err = ultimosContatos(ctx, q, tenant); err != nil {
		return PainelPosVenda{}, err
	}
	desde := pgtype.Timestamptz{Time: m.agora().AddDate(0, 0, -30), Valid: true}
	if p.Contatos30d, err = q.ContarContatosPosVenda(ctx, db.ContarContatosPosVendaParams{TenantID: tenant, Desde: desde}); err != nil {
		return PainelPosVenda{}, fmt.Errorf("contatos em 30 dias: %w", err)
	}
	return p, nil
}

func diaEmSaoPaulo(t time.Time) time.Time {
	l := t.In(fuso)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, fuso)
}

// aniversarioNaJanela acha o próximo aniversário a partir de hoje; 29/02 vira 28/02 em ano comum (item 15).
func aniversarioNaJanela(c db.ClientesDoPosVendaRow, hoje time.Time, janela int) (Aniversario, bool) {
	nasc := c.Nascimento.Time
	data := naData(nasc, hoje.Year())
	if data.Before(hoje) {
		data = naData(nasc, hoje.Year()+1)
	}
	dias := int(data.Sub(hoje).Hours()/24 + 0.5)
	if dias > janela {
		return Aniversario{}, false
	}
	a := Aniversario{
		ClienteID: c.ID.String(), Nome: c.Nome, Data: data.Format(time.DateOnly), Dias: dias,
		Idade: data.Year() - nasc.Year(), Ocasiao: "aniversario:" + strconv.Itoa(data.Year()),
	}
	if c.ContatoID.Valid {
		id := c.ContatoID.String()
		a.ContatoID = &id
	}
	return a, true
}

func naData(nasc time.Time, ano int) time.Time {
	dia := nasc.Day()
	if nasc.Month() == time.February && dia == 29 && time.Date(ano, time.March, 0, 0, 0, 0, 0, fuso).Day() == 28 {
		dia = 28
	}
	return time.Date(ano, nasc.Month(), dia, 0, 0, 0, 0, fuso)
}

// semRegistrados tira as ocasiões que alguém já registrou (item 19).
func (m *Modulo) semRegistrados(ctx context.Context, q *db.Queries, tenant pgtype.UUID, as []Aniversario) ([]Aniversario, error) {
	if len(as) == 0 {
		return as, nil
	}
	ocasioes := make([]string, 0, len(as))
	for _, a := range as {
		ocasioes = append(ocasioes, a.Ocasiao)
	}
	feitas, err := q.OcasioesRegistradas(ctx, db.OcasioesRegistradasParams{TenantID: tenant, Ocasioes: ocasioes})
	if err != nil {
		return nil, fmt.Errorf("ocasiões registradas: %w", err)
	}
	ja := make(map[string]bool, len(feitas))
	for _, f := range feitas {
		ja[f.ClienteID.String()+"|"+f.Ocasiao] = true
	}
	out := as[:0]
	for _, a := range as {
		if !ja[a.ClienteID+"|"+a.Ocasiao] {
			out = append(out, a)
		}
	}
	return out, nil
}

func ultimosContatos(ctx context.Context, q *db.Queries, tenant pgtype.UUID) ([]ContatoFeito, error) {
	linhas, err := q.UltimosContatosPosVenda(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("últimos contatos do pós-venda: %w", err)
	}
	out := make([]ContatoFeito, 0, len(linhas))
	for _, l := range linhas {
		f := ContatoFeito{
			ClienteID: l.ClienteID.String(), Nome: l.Nome, Motivo: l.Motivo, Ocasiao: l.Ocasiao, Canal: l.Canal,
			RegistradoPor: l.RegistradoPor, RegistradoEm: l.RegistradoEm.Time,
		}
		if l.Observacao.Valid {
			f.Observacao = &l.Observacao.String
		}
		out = append(out, f)
	}
	return out, nil
}
