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

// Buscar embeda a pergunta, busca por significado e por palavra (híbrido, RRF), põe no topo o trecho que cita o ID do
// ClickUp da pergunta e devolve até limite trechos (por significado, só nota ≥ 0,40), só no tenant, na versão ativa e no mesmo modelo; papel vazio busca em todas as fontes, o do Atendimento só nas do agente (cenários 14 a 17, 19).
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
	b := busca{tenant: tenant, agente: agenteID, cliente: cliente, vetor: vetorTexto(r.Vetores[0]), pergunta: pergunta, limite: limite}
	if err := s.consultar(ctx, &b); err != nil {
		return Resultado{}, err
	}
	res := comLiterais(b.literais, hibrido(b.porSentido, b.porPalavra, limite), limite)
	if !ensaio {
		s.registrar(ctx, tenant, agenteID, res, b.fonteDe)
	}
	return res, nil
}

// busca guarda a entrada e os três resultados de uma consulta: por significado, por palavra e pelo ID literal.
type busca struct {
	tenant, agente, cliente          pgtype.UUID
	vetor, pergunta                  string
	limite                           int
	porSentido, porPalavra, literais []Trecho
	fonteDe                          map[string]pgtype.UUID // conteúdo → fonte, para gravar a consulta
}

// consultar roda as buscas numa transação só (o scan iterativo do HNSW vale para ela); o ID literal só quando a
// pergunta traz um (spec 091, item 1).
func (s *Servico) consultar(ctx context.Context, b *busca) error {
	k := int32(b.limite) //nolint:gosec // limite cortado em 10
	b.fonteDe = map[string]pgtype.UUID{}
	guardar := func(conteudo, fonte string, nota float32, id pgtype.UUID) Trecho {
		b.fonteDe[conteudo] = id
		return Trecho{Conteudo: conteudo, Nota: float64(nota), Fonte: fonte}
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.LigarBuscaIterativa(ctx); err != nil {
			return fmt.Errorf("ligar busca iterativa: %w", err)
		}
		linhas, err := q.BuscarTrechos(ctx, db.BuscarTrechosParams{TenantID: b.tenant, Embedding: b.vetor,
			ModeloEmbedding: embedding.Modelo, AgenteID: b.agente, ClienteID: b.cliente, K: k})
		if err != nil {
			return fmt.Errorf("buscar trechos: %w", err)
		}
		for _, l := range linhas {
			b.porSentido = append(b.porSentido, guardar(l.Conteudo, l.FonteNome, l.Nota, l.FonteID))
		}
		palavras, err := q.BuscarTrechosPorPalavra(ctx, db.BuscarTrechosPorPalavraParams{TenantID: b.tenant, Embedding: b.vetor,
			ModeloEmbedding: embedding.Modelo, AgenteID: b.agente, K: k, Pergunta: b.pergunta, ClienteID: b.cliente})
		if err != nil {
			return fmt.Errorf("buscar trechos por palavra: %w", err)
		}
		for _, l := range palavras {
			b.porPalavra = append(b.porPalavra, guardar(l.Conteudo, l.FonteNome, l.Nota, l.FonteID))
		}
		return buscarLiterais(ctx, q, b, k, guardar)
	})
}

// buscarLiterais busca o ID do ClickUp como texto; nota 1, sem limiar.
func buscarLiterais(ctx context.Context, q *db.Queries, b *busca, k int32, guardar func(string, string, float32, pgtype.UUID) Trecho) error {
	ids := IDsDoClickUp(b.pergunta)
	if len(ids) == 0 {
		return nil
	}
	ls, err := q.BuscarTrechosLiteral(ctx, db.BuscarTrechosLiteralParams{TenantID: b.tenant, ModeloEmbedding: embedding.Modelo,
		Padroes: padroesILIKE(ids), AgenteID: b.agente, ClienteID: b.cliente, K: k})
	if err != nil {
		return fmt.Errorf("buscar trechos pelo id: %w", err)
	}
	for _, l := range ls {
		b.literais = append(b.literais, guardar(l.Conteudo, l.FonteNome, 1, l.FonteID))
	}
	return nil
}

// registrar grava a consulta e publica o evento na mesma transação, com a consulta gravada como chave; falha aqui
// não tira a resposta de quem perguntou.
func (s *Servico) registrar(ctx context.Context, tenant, agenteID pgtype.UUID, res Resultado, fonteDe map[string]pgtype.UUID) {
	c := db.GravarConsultaParams{TenantID: tenant, AgenteID: agenteID, Acertos: int32(len(res.Itens)), Limiar: Limiar, FonteIds: []pgtype.UUID{}} //nolint:gosec // até 10
	if res.MelhorNota != nil {
		c.MelhorNota = pgtype.Float4{Float32: float32(*res.MelhorNota), Valid: true}
	}
	for _, t := range res.Itens { // as fontes do que voltou, não as da lista por significado
		c.FonteIds = append(c.FonteIds, fonteDe[t.Conteudo])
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
