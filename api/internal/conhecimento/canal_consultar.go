package conhecimento

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// TrechoCanal é um item do ResultadoConsultaCanal do contrato.
type TrechoCanal struct {
	Chave    string  `json:"chave"`
	Fonte    string  `json:"fonte"`
	Conteudo string  `json:"conteudo"`
	Nota     float64 `json:"nota"`
}

// ConsultarCanal roda a busca híbrida do CACO como um membro da equipe sem direção e sem áreas (agente nulo, sem
// cliente), só nas fontes do canal (spec 099, item 7). É conferência: não grava consulta nem emite evento.
func (s *Servico) ConsultarCanal(ctx context.Context, tenant pgtype.UUID, pergunta string) ([]TrechoCanal, error) {
	b := busca{tenant: tenant, areas: []string{}, pergunta: pergunta, limite: limitePadrao, soCanal: true, fonteDe: map[string]pgtype.UUID{}}
	var err error
	if b.travados, err = LerTravados(ctx, s.pool, tenant, false); err != nil {
		return nil, err
	}
	res, err := s.buscarHibrido(ctx, &b)
	if err != nil {
		return nil, err
	}
	chaves, err := db.New(s.pool).ChavesDasFontesCanal(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("chaves das bases do canal: %w", err)
	}
	chaveDe := make(map[string]string, len(chaves))
	for _, c := range chaves {
		chaveDe[c.Nome] = c.Chave
	}
	itens := make([]TrechoCanal, 0, len(res.Itens))
	for _, t := range res.Itens {
		itens = append(itens, TrechoCanal{Chave: chaveDe[t.Fonte], Fonte: t.Fonte, Conteudo: t.Conteudo, Nota: t.Nota})
	}
	return itens, nil
}
