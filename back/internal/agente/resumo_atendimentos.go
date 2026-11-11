package agente

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// diasDoResumo é a janela do resumo (spec 024, cenário 1).
const diasDoResumo = 30

// ResumoAtendimentos são os números dos últimos 30 dias, sem dinheiro nem tokens.
type ResumoAtendimentos struct {
	Dias, Total                         int
	Respondeu, Passou, Filtrado, Falhou int
	Vetos                               []Contagem
	Ferramentas                         []UsoDeFerramenta
	// Spec 052: nil = sem base de cálculo no período (cenário 4), nunca 0.
	PrimeiraRespostaMedia, PrimeiraRespostaMediana *float64
	ConhecimentoPctBom                             *float64
}

// Contagem é quantas vezes um veto barrou.
type Contagem struct {
	Codigo string `json:"codigo"`
	Vezes  int    `json:"vezes"`
}

// UsoDeFerramenta é quantas vezes a ferramenta foi chamada e quantas devolveu erro ao modelo.
type UsoDeFerramenta struct {
	Nome   string `json:"nome"`
	Vezes  int    `json:"vezes"`
	Falhas int    `json:"falhas"`
}

// ResumirAtendimentos agrega os turnos do escritório dos últimos 30 dias, só os do agente quando ele vem (spec 029);
// vazio, as contagens zero e as medidas da spec 052 ausentes (cenário 13). O relógio é o do consumo, o mesmo que o teste troca.
func (m *Modulo) ResumirAtendimentos(ctx context.Context, tenant, agente pgtype.UUID) (ResumoAtendimentos, error) {
	desde := pgtype.Timestamptz{Time: m.consumo.agora().AddDate(0, 0, -diasDoResumo), Valid: true}
	q := db.New(m.pool)
	l, err := q.ResumoAtendimentos(ctx, db.ResumoAtendimentosParams{TenantID: tenant, Desde: desde, Agente: agente})
	if err != nil {
		return ResumoAtendimentos{}, fmt.Errorf("resumo dos atendimentos: %w", err)
	}
	r := ResumoAtendimentos{Dias: diasDoResumo, Total: int(l.Total), Respondeu: int(l.Respondeu), Passou: int(l.Passou),
		Filtrado: int(l.Filtrado), Falhou: int(l.Falhou)}
	vetos, err := q.VetosDoResumo(ctx, db.VetosDoResumoParams{TenantID: tenant, Desde: desde, Agente: agente})
	if err != nil {
		return ResumoAtendimentos{}, fmt.Errorf("vetos do resumo: %w", err)
	}
	r.Vetos = make([]Contagem, 0, len(vetos))
	for _, v := range vetos {
		r.Vetos = append(r.Vetos, Contagem{Codigo: v.Codigo, Vezes: int(v.Vezes)})
	}
	ferramentas, err := q.FerramentasDoResumo(ctx, db.FerramentasDoResumoParams{TenantID: tenant, Desde: desde, Agente: agente})
	if err != nil {
		return ResumoAtendimentos{}, fmt.Errorf("ferramentas do resumo: %w", err)
	}
	r.Ferramentas = make([]UsoDeFerramenta, 0, len(ferramentas))
	for _, f := range ferramentas {
		r.Ferramentas = append(r.Ferramentas, UsoDeFerramenta{Nome: f.Nome, Vezes: int(f.Vezes), Falhas: int(f.Falhas)})
	}
	return r, m.medirResumo(ctx, q, &r, tenant, agente, desde)
}

// medirResumo põe a 1ª resposta e o acerto do material (spec 052, cenários 1, 2 e 4); sem base, o campo fica nil.
func (m *Modulo) medirResumo(ctx context.Context, q *db.Queries, r *ResumoAtendimentos, tenant, agente pgtype.UUID, desde pgtype.Timestamptz) error {
	p, err := q.PrimeiraRespostaDoResumo(ctx, db.PrimeiraRespostaDoResumoParams{TenantID: tenant, Desde: desde, Agente: agente})
	if err != nil {
		return fmt.Errorf("primeira resposta do resumo: %w", err)
	}
	if p.Respondidos > 0 {
		r.PrimeiraRespostaMedia, r.PrimeiraRespostaMediana = &p.Media, &p.Mediana
	}
	if m.acerto == nil {
		return nil
	}
	total, boas, err := m.acerto(ctx, tenant, agente, desde.Time)
	if err != nil {
		return err
	}
	if total > 0 {
		pct := 100 * float64(boas) / float64(total)
		r.ConhecimentoPctBom = &pct
	}
	return nil
}
