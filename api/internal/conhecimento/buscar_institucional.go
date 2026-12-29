package conhecimento

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// TetoInstitucional é quantos caracteres os trechos institucionais somam por pergunta (spec 103, item 8).
const TetoInstitucional = 16000

// BuscarInstitucional é a busca do Caco só no material do escritório (spec 103, item 2), com o documento pequeno inteiro
// quando cabe no TetoInstitucional. O ID do ClickUp na pergunta não vale aqui, e a consulta não é gravada: ela roda em
// toda pergunta e pode ser descartada; o orquestrador registra a que foi usada.
func (s *Servico) BuscarInstitucional(ctx context.Context, tenant pgtype.UUID, pergunta string, limite int) (Resultado, error) {
	fontes, err := db.New(s.pool).FontesInstitucionais(ctx, tenant)
	if err != nil {
		return Resultado{}, fmt.Errorf("fontes institucionais: %w", err)
	}
	if len(fontes) == 0 { // lista vazia chegaria nula à busca, que aí valeria para todas as fontes
		return Resultado{Itens: []Trecho{}, Limiar: Limiar}, nil
	}
	b := busca{tenant: tenant, direcao: DaDirecao(ctx), areas: AreasDe(ctx), pergunta: pergunta, fontes: fontes,
		limite: max(1, min(limite, limiteMaximo)), fonteDe: map[string]pgtype.UUID{}}
	res, err := s.buscarHibrido(ctx, &b)
	if err != nil {
		return Resultado{}, err
	}
	_, inteiro := s.ampliarReformulada(ctx, &b, res, TetoInstitucional)
	return s.comSituacao(ctx, &b, inteiro)
}
