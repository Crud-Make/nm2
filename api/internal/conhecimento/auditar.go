package conhecimento

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// Auditoria é a conta do acervo do escritório (spec 091, item 8): nunca leva o valor de uma credencial.
type Auditoria struct {
	FontesPorEstado      map[string]int `json:"fontesPorEstado"`
	Trechos              int            `json:"trechos"`
	TrechosComTarefa     int            `json:"trechosComTarefa"`
	TarefasDistintas     int            `json:"tarefasDistintas"`
	TrechosComCredencial int            `json:"trechosComCredencial"`
	FontesComCredencial  []string       `json:"fontesComCredencial"`
	InternasEmAgente     int            `json:"fontesInternasLigadasAAgenteExterno"`
}

// maxFontesComCredencial limita a lista de nomes da auditoria.
const maxFontesComCredencial = 50

// Auditar conta, só lendo, as fontes por estado, os trechos ativos (com tarefa e tarefas distintas), os trechos que
// ainda têm valor de credencial (só a conta e o nome da fonte) e as fontes internas ligadas a agente externo.
func (s *Servico) Auditar(ctx context.Context, tenant pgtype.UUID) (Auditoria, error) {
	q := db.New(s.pool)
	a := Auditoria{FontesPorEstado: map[string]int{}, FontesComCredencial: []string{}}
	estados, err := q.ContarFontesPorEstado(ctx, tenant)
	if err != nil {
		return a, fmt.Errorf("contar fontes por estado: %w", err)
	}
	for _, e := range estados {
		a.FontesPorEstado[e.Estado] = int(e.Fontes)
	}
	t, err := q.ContarTrechosAtivos(ctx, tenant)
	if err != nil {
		return a, fmt.Errorf("contar trechos: %w", err)
	}
	a.Trechos, a.TrechosComTarefa, a.TarefasDistintas = int(t.Trechos), int(t.ComTarefa), int(t.Tarefas)
	suspeitos, err := q.ListarTrechosComPalavraDeCredencial(ctx, tenant)
	if err != nil {
		return a, fmt.Errorf("listar trechos com credencial: %w", err)
	}
	for _, r := range suspeitos {
		if !TemCredencial(r.Conteudo) {
			continue
		}
		a.TrechosComCredencial++
		if !slices.Contains(a.FontesComCredencial, r.FonteNome) && len(a.FontesComCredencial) < maxFontesComCredencial {
			a.FontesComCredencial = append(a.FontesComCredencial, r.FonteNome)
		}
	}
	n, err := q.ContarInternasEmAgente(ctx, tenant)
	if err != nil {
		return a, fmt.Errorf("contar internas em agente: %w", err)
	}
	a.InternasEmAgente = int(n)
	return a, nil
}
