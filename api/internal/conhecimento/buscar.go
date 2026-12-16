package conhecimento

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// Buscar embeda a pergunta, busca por significado e por palavra (híbrido, RRF) e devolve até limite trechos com nota ≥ 0,40, só no tenant, na versão ativa e no mesmo
// modelo; papel vazio busca em todas as fontes, o do Atendimento só nas do agente (cenários 14 a 17, 19).
// O ensaio (Testar da tela Agente) não grava a consulta nem emite o evento (spec 027, cenário 9).
func (s *Servico) Buscar(ctx context.Context, tenant pgtype.UUID, papel, pergunta string, limite int, ensaio bool) (Resultado, error) {
	return s.BuscarDoCliente(ctx, tenant, pgtype.UUID{}, papel, pergunta, limite, ensaio)
}

// BuscarDoCliente é o Buscar só nas fontes do cliente (spec 077, item 2); cliente zero, todas.
func (s *Servico) BuscarDoCliente(ctx context.Context, tenant, cliente pgtype.UUID, papel, pergunta string, limite int, ensaio bool) (Resultado, error) {
	limite = max(1, min(limite, limiteMaximo))
	agenteID, err := s.agenteDoPapel(ctx, tenant, papel)
	if err != nil {
		return Resultado{}, err
	}
	r, err := s.embedder.Embedar(ctx, []string{pergunta})
	if err != nil {
		return Resultado{}, traduzir(err)
	}
	s.gastarEmbedding(ctx, tenant, r.Tokens)
	var linhas []db.BuscarTrechosRow
	var palavras []db.BuscarTrechosPorPalavraRow
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.LigarBuscaIterativa(ctx); err != nil {
			return fmt.Errorf("ligar busca iterativa: %w", err)
		}
		linhas, err = q.BuscarTrechos(ctx, db.BuscarTrechosParams{TenantID: tenant, Embedding: vetorTexto(r.Vetores[0]),
			ModeloEmbedding: embedding.Modelo, AgenteID: agenteID, ClienteID: cliente, K: int32(limite)}) //nolint:gosec // limite cortado em 10
		if err != nil {
			return fmt.Errorf("buscar trechos: %w", err)
		}
		palavras, err = q.BuscarTrechosPorPalavra(ctx, db.BuscarTrechosPorPalavraParams{TenantID: tenant, Embedding: vetorTexto(r.Vetores[0]),
			ModeloEmbedding: embedding.Modelo, AgenteID: agenteID, K: int32(limite), Pergunta: pergunta, ClienteID: cliente}) //nolint:gosec // limite cortado em 10
		if err != nil {
			return fmt.Errorf("buscar trechos por palavra: %w", err)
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
	porPalavra := make([]Trecho, 0, len(palavras))
	for _, l := range palavras {
		porPalavra = append(porPalavra, Trecho{Conteudo: l.Conteudo, Nota: float64(l.Nota), Fonte: l.FonteNome})
	}
	res := hibrido(candidatos, porPalavra, limite)
	if !ensaio {
		s.registrar(ctx, tenant, agenteID, res, linhas)
	}
	return res, nil
}

// registrar grava a consulta e publica o evento na mesma transação, com a consulta gravada como chave; falha aqui
// não tira a resposta de quem perguntou.
func (s *Servico) registrar(ctx context.Context, tenant, agenteID pgtype.UUID, res Resultado, linhas []db.BuscarTrechosRow) {
	c := db.GravarConsultaParams{TenantID: tenant, AgenteID: agenteID, Acertos: int32(len(res.Itens)), Limiar: Limiar, FonteIds: []pgtype.UUID{}} //nolint:gosec // até 10
	if res.MelhorNota != nil {
		c.MelhorNota = pgtype.Float4{Float32: float32(*res.MelhorNota), Valid: true}
	}
	for _, l := range linhas[:len(res.Itens)] {
		c.FonteIds = append(c.FonteIds, l.FonteID)
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		id, err := db.New(tx).GravarConsulta(ctx, c)
		if err != nil {
			return err
		}
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{
			Nome: eventoConsultado, Chave: id.String(), Dados: eventos.Dados{"consultaId": id.String()}.ComID("agenteId", agenteID),
		})
	})
	if err != nil {
		slog.WarnContext(ctx, "conhecimento: gravar consulta", "erro", err)
	}
	slog.InfoContext(ctx, EventoConsultado, "tenant_id", tenant.String(), "agente_id", agenteID.String(), "acertos", len(res.Itens), "melhor_nota", c.MelhorNota.Float32)
}

// TemFontes diz se o agente do papel tem algum material com versão no ar; sem material, o turno não oferece a ferramenta.
func (s *Servico) TemFontes(ctx context.Context, tenant pgtype.UUID, papel string) (bool, error) {
	agenteID, err := s.agenteDoPapel(ctx, tenant, papel)
	if err != nil {
		return false, err
	}
	tem, err := db.New(s.pool).TemFontes(ctx, db.TemFontesParams{TenantID: tenant, AgenteID: agenteID})
	if err != nil {
		return false, fmt.Errorf("conferir fontes do agente: %w", err)
	}
	return tem, nil
}

// agenteDoPapel resolve o id pelo módulo agente (decisão 003); papel vazio é nulo, isto é, todas as fontes.
func (s *Servico) agenteDoPapel(ctx context.Context, tenant pgtype.UUID, papel string) (pgtype.UUID, error) {
	if papel == "" {
		return pgtype.UUID{}, nil
	}
	c, err := s.chaveDoAgente(ctx, tenant, papel)
	return c.ID, err
}

// chaveDoAgente aceita o Atendimento ou o id de um agente criado (spec 029); criado de outro escritório é 404.
func (s *Servico) chaveDoAgente(ctx context.Context, tenant pgtype.UUID, papel string) (agente.Chave, error) {
	c, err := agente.DaChave(ctx, s.pool, tenant, papel)
	switch {
	case errors.Is(err, agente.ErrPapelInvalido):
		return c, errPapel
	case errors.Is(err, agente.ErrAgenteNaoExiste):
		return c, ErrNaoEncontrada
	case err != nil:
		return c, err
	case c.Papel != agente.PapelAtendimento && !c.Criado():
		return agente.Chave{}, errPapel
	}
	return c, nil
}
