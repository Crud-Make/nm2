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

// Buscar responde pela base só no tenant, na versão ativa e no mesmo modelo; papel vazio busca em todas as fontes, o
// do Atendimento só nas do agente (cenários 14 a 17, 19). Pergunta com ID do ClickUp que tem trecho próprio vai só pelo
// filtro exato do tarefa_id (buscarPorID); as demais, pela busca híbrida até limite trechos, com as menções ao termo
// no topo. Toda busca volta sem conteúdo repetido.
// O ensaio (Testar da tela Agente) não grava a consulta nem emite o evento (spec 027, cenário 9).
func (s *Servico) Buscar(ctx context.Context, tenant pgtype.UUID, papel, pergunta string, limite int, ensaio bool) (Resultado, error) {
	return s.BuscarDoCliente(ctx, tenant, pgtype.UUID{}, papel, pergunta, limite, ensaio)
}

type chaveDirecao struct{}

// ComDirecao marca a busca como feita pela direção (admin): só o Caco do acervo chama; sem a marca, toda busca
// exclui a fonte restrita à direção.
func ComDirecao(ctx context.Context) context.Context {
	return context.WithValue(ctx, chaveDirecao{}, true)
}

// DaDirecao diz se a busca leva a marca ComDirecao.
func DaDirecao(ctx context.Context) bool { v, _ := ctx.Value(chaveDirecao{}).(bool); return v }

type chaveAreas struct{}

// ComAreas marca a busca com as áreas de quem pergunta: só o Caco do acervo chama; sem a marca, toda busca exclui
// a fonte com áreas.
func ComAreas(ctx context.Context, areas []string) context.Context {
	return context.WithValue(ctx, chaveAreas{}, areas)
}

// AreasDe devolve as áreas da marca ComAreas; sem marca, nenhuma (vazio, não nulo: o SQL compara com &&).
func AreasDe(ctx context.Context) []string {
	if v, _ := ctx.Value(chaveAreas{}).([]string); v != nil {
		return v
	}
	return []string{}
}

// BuscarDoCliente é o Buscar só nas fontes do cliente (spec 077, item 2); cliente zero, todas.
func (s *Servico) BuscarDoCliente(ctx context.Context, tenant, cliente pgtype.UUID, papel, pergunta string, limite int, ensaio bool) (Resultado, error) {
	res, b, err := s.buscar(ctx, tenant, cliente, papel, pergunta, limite, ensaio)
	if err != nil {
		return res, err
	}
	return s.comSituacao(ctx, b, res)
}

// buscar roda a consulta e devolve também a entrada dela, para a BuscarComDocumentos repetir o mesmo filtro.
func (s *Servico) buscar(ctx context.Context, tenant, cliente pgtype.UUID, papel, pergunta string, limite int, ensaio bool) (Resultado, *busca, error) {
	agenteID, err := s.agenteDoPapel(ctx, tenant, papel)
	if err != nil {
		return Resultado{}, nil, err
	}
	b := busca{tenant: tenant, agente: agenteID, cliente: cliente, direcao: DaDirecao(ctx), areas: AreasDe(ctx), pergunta: pergunta, ids: IDsDoClickUp(pergunta),
		limite: max(1, min(limite, limiteMaximo)), fonteDe: map[string]pgtype.UUID{}}
	if agenteID.Valid { // o atendimento externo nunca recebe fonte com área, mesmo com a marca
		b.areas = []string{}
	}
	if b.travados, err = LerTravados(ctx, s.pool, tenant, b.direcao); err != nil {
		return Resultado{}, nil, err
	}
	res, err := s.buscarPorID(ctx, &b)
	if err == nil && len(res.Itens) == 0 { // sem ID, ou o termo não é ID de tarefa ("covid19"): busca híbrida
		res, err = s.buscarHibrido(ctx, &b)
	}
	if err != nil {
		return Resultado{}, nil, err
	}
	if !ensaio {
		s.registrar(ctx, tenant, agenteID, res, b.fonteDe)
	}
	return res, &b, nil
}

// buscarHibrido embeda a pergunta e junta a busca por significado (nota ≥ 0,40) e a por palavra pelo RRF; os trechos
// que citam o termo com formato de ID entram no topo, marcados como menção. Provedor sem chave ou fora do ar: só por
// palavra (buscarSoPorPalavra).
func (s *Servico) buscarHibrido(ctx context.Context, b *busca) (Resultado, error) {
	r, err := s.embedder.Embedar(ctx, []string{b.pergunta})
	if err != nil {
		return s.buscarSoPorPalavra(ctx, b, traduzir(err))
	}
	s.gastarEmbedding(ctx, b.tenant, r.Tokens)
	b.vetor = vetorTexto(r.Vetores[0])
	return s.juntarBuscas(ctx, b)
}

// juntarBuscas roda a busca híbrida de um texto já embedado.
func (s *Servico) juntarBuscas(ctx context.Context, b *busca) (Resultado, error) {
	if err := s.consultar(ctx, b); err != nil {
		return Resultado{}, err
	}
	return comMencoes(b.mencoes, hibrido(b.porSentido, b.porPalavra, b.limite), b.limite), nil
}

// busca guarda a entrada e os resultados de uma consulta.
type busca struct {
	tenant, agente, cliente pgtype.UUID
	vetor, pergunta         string
	ids                     []string // termos com formato de ID do ClickUp (IDsDoClickUp)
	limite                  int
	direcao                 bool          // inclui fonte restrita à direção e de qualquer área (ComDirecao)
	areas                   []string      // inclui fonte dessas áreas (ComAreas)
	travados                Travados      // tira o cliente com processamento travado (LerTravados)
	soCanal                 bool          // só as fontes do canal do Claude (spec 099)
	fontes                  []pgtype.UUID // só essas fontes (spec 103); nil, todas
	porSentido, porPalavra  []Trecho
	mencoes                 []Trecho // trechos que citam um dos ids, no caminho híbrido
	// fonteDe: nome da fonte → id, para gravar a consulta. O nome é único entre as não arquivadas (0055), e não o
	// conteúdo: o mesmo texto em duas fontes gravaria a fonte errada.
	fonteDe map[string]pgtype.UUID
}

// consultar roda as buscas numa transação só (o scan iterativo do HNSW vale para ela); as menções só com ids. A por
// significado é a última: ela troca o plano da transação, que não serve às outras.
func (s *Servico) consultar(ctx context.Context, b *busca) error {
	k := int32(b.limite) //nolint:gosec // limite cortado em 10
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.LigarBuscaIterativa(ctx); err != nil {
			return fmt.Errorf("ligar busca iterativa: %w", err)
		}
		if err := b.buscarPalavras(ctx, q, k); err != nil {
			return err
		}
		if err := b.buscarMencoes(ctx, q, k); err != nil {
			return err
		}
		return b.buscarSentido(ctx, q, k)
	})
}

// buscarSentido acha os k trechos mais próximos da pergunta. A busca na base inteira vai pelo HNSW; com filtro, ou se
// ele devolver menos de k (muita fonte que a pessoa não vê, versão velha), pelo plano exato, que não perde trecho.
func (b *busca) buscarSentido(ctx context.Context, q *db.Queries, k int32) error {
	ampla := !b.agente.Valid && !b.cliente.Valid && !b.soCanal && b.fontes == nil
	linhas, err := b.trechosPorSentido(ctx, q, k, ampla)
	if err == nil && ampla && len(linhas) < int(k) {
		linhas, err = b.trechosPorSentido(ctx, q, k, false)
	}
	if err != nil {
		return err
	}
	for _, l := range linhas {
		b.porSentido = append(b.porSentido, b.guardar(l.Conteudo, l.FonteNome, l.Nota, l.FonteID))
	}
	return nil
}

func (b *busca) trechosPorSentido(ctx context.Context, q *db.Queries, k int32, peloIndice bool) ([]db.BuscarTrechosRow, error) {
	if err := q.EscolherPlanoDaBusca(ctx, peloIndice); err != nil {
		return nil, fmt.Errorf("escolher plano da busca: %w", err)
	}
	linhas, err := q.BuscarTrechos(ctx, db.BuscarTrechosParams{TenantID: b.tenant, Embedding: b.vetor,
		ModeloEmbedding: embedding.Modelo, AgenteID: b.agente, ClienteID: b.cliente, Direcao: b.direcao, Areas: b.areas, K: k, SoCanal: b.soCanal, Fontes: b.fontes,
		ClientesTravados: b.travados.Clientes, TarefasTravadas: b.travados.Tarefas})
	if err != nil {
		return nil, fmt.Errorf("buscar trechos: %w", err)
	}
	return linhas, nil
}

// buscarPalavras acha os trechos com algum termo da pergunta; sem vetor (provedor fora), a nota vem 0.
func (b *busca) buscarPalavras(ctx context.Context, q *db.Queries, k int32) error {
	ls, err := q.BuscarTrechosPorPalavra(ctx, db.BuscarTrechosPorPalavraParams{TenantID: b.tenant, Embedding: pgtype.Text{String: b.vetor, Valid: b.vetor != ""},
		ModeloEmbedding: embedding.Modelo, AgenteID: b.agente, K: k, Pergunta: b.pergunta, ClienteID: b.cliente, Direcao: b.direcao, Areas: b.areas, SoCanal: b.soCanal, Fontes: b.fontes,
		ClientesTravados: b.travados.Clientes, TarefasTravadas: b.travados.Tarefas})
	if err != nil {
		return fmt.Errorf("buscar trechos por palavra: %w", err)
	}
	for _, l := range ls {
		b.porPalavra = append(b.porPalavra, b.guardar(l.Conteudo, l.FonteNome, l.Nota, l.FonteID))
	}
	return nil
}

// guardar anota a fonte do trecho, para gravar a consulta, e o devolve com a nota do cosseno.
func (b *busca) guardar(conteudo, fonte string, nota float32, id pgtype.UUID) Trecho {
	b.fonteDe[fonte] = id
	return Trecho{Conteudo: conteudo, Nota: float64(nota), Fonte: fonte}
}

// registrar grava a consulta e publica o evento na mesma transação, com a consulta gravada como chave; falha aqui
// não tira a resposta de quem perguntou.
func (s *Servico) registrar(ctx context.Context, tenant, agenteID pgtype.UUID, res Resultado, fonteDe map[string]pgtype.UUID) {
	c := db.GravarConsultaParams{TenantID: tenant, AgenteID: agenteID, Acertos: int32(len(res.Itens)), Limiar: Limiar, FonteIds: []pgtype.UUID{}} //nolint:gosec // até 30 (modo ID)
	if res.MelhorNota != nil {
		c.MelhorNota = pgtype.Float4{Float32: float32(*res.MelhorNota), Valid: true}
	}
	for _, t := range res.Itens { // as fontes do que voltou, não as da lista por significado
		c.FonteIds = append(c.FonteIds, fonteDe[t.Fonte])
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
