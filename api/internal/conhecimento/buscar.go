package conhecimento

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
)

// EventoConsultado sai a cada busca, sem o texto da pergunta (spec 022, cenário 17).
const EventoConsultado = "conhecimento.consultado.v1"

// Buscar embeda a pergunta e devolve até limite trechos com nota ≥ 0,40, só no tenant, na versão ativa e no mesmo
// modelo; papel vazio busca em todas as fontes, PapelAtendimento só nas do agente (cenários 14 a 17, 19).
func (s *Servico) Buscar(ctx context.Context, tenant pgtype.UUID, papel, pergunta string, limite int) (Resultado, error) {
	limite = max(1, min(limite, limiteMaximo))
	r, err := s.embedder.Embedar(ctx, []string{pergunta})
	if err != nil {
		return Resultado{}, traduzir(err)
	}
	p := pgtype.Text{String: papel, Valid: papel != ""}
	var linhas []db.BuscarTrechosRow
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.LigarBuscaIterativa(ctx); err != nil {
			return fmt.Errorf("ligar busca iterativa: %w", err)
		}
		linhas, err = q.BuscarTrechos(ctx, db.BuscarTrechosParams{TenantID: tenant, Embedding: vetorTexto(r.Vetores[0]),
			ModeloEmbedding: embedding.Modelo, Papel: p, K: int32(limite)}) //nolint:gosec // limite cortado em 10
		if err != nil {
			return fmt.Errorf("buscar trechos: %w", err)
		}
		return nil
	})
	if err != nil {
		return Resultado{}, err
	}
	candidatos := make([]Trecho, 0, len(linhas))
	for _, l := range linhas {
		candidatos = append(candidatos, Trecho{Conteudo: l.Conteudo, Nota: float64(l.Nota), Fonte: l.FonteNome})
	}
	res := acimaDoLimiar(candidatos, limite)
	s.registrar(ctx, tenant, p, res, linhas)
	return res, nil
}

// registrar grava a consulta e o evento; falha aqui não tira a resposta de quem perguntou.
func (s *Servico) registrar(ctx context.Context, tenant pgtype.UUID, papel pgtype.Text, res Resultado, linhas []db.BuscarTrechosRow) {
	c := db.GravarConsultaParams{TenantID: tenant, Papel: papel, Acertos: int32(len(res.Itens)), Limiar: Limiar} //nolint:gosec // até 10
	if res.MelhorNota != nil {
		c.MelhorNota = pgtype.Float4{Float32: float32(*res.MelhorNota), Valid: true}
	}
	for _, l := range linhas[:len(res.Itens)] {
		c.FonteIds = append(c.FonteIds, l.FonteID)
	}
	if c.FonteIds == nil {
		c.FonteIds = []pgtype.UUID{}
	}
	if err := db.New(s.pool).GravarConsulta(ctx, c); err != nil {
		slog.WarnContext(ctx, "conhecimento: gravar consulta", "erro", err)
	}
	slog.InfoContext(ctx, EventoConsultado, "tenant_id", tenant.String(), "papel", papel.String, "acertos", len(res.Itens), "melhor_nota", c.MelhorNota.Float32)
}

// TemFontes diz se o agente do papel tem algum material com versão no ar; sem material, o turno não oferece a ferramenta.
func (s *Servico) TemFontes(ctx context.Context, tenant pgtype.UUID, papel string) (bool, error) {
	tem, err := db.New(s.pool).TemFontes(ctx, db.TemFontesParams{TenantID: tenant, Papel: pgtype.Text{String: papel, Valid: papel != ""}})
	if err != nil {
		return false, fmt.Errorf("conferir fontes do agente: %w", err)
	}
	return tem, nil
}
