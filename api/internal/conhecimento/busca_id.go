package conhecimento

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
)

// limiteModoID: a pergunta com ID do ClickUp volta com as partes da tarefa em todas as fontes, até 30, e não com o
// limite da busca por significado (spec 091, 2ª rodada, item 1).
const limiteModoID = 30

// buscarPorID responde a pergunta com ID do ClickUp pelo filtro exato do tarefa_id, sem embedding nem busca por
// significado. Sem trecho da tarefa, volta só o que cita o ID no texto, marcado como menção; sem nenhum, vazio.
func (s *Servico) buscarPorID(ctx context.Context, b *busca, ids []string) (Resultado, error) {
	q := db.New(s.pool)
	linhas, err := q.BuscarTrechosPorTarefa(ctx, db.BuscarTrechosPorTarefaParams{TenantID: b.tenant,
		ModeloEmbedding: embedding.Modelo, Ids: ids, AgenteID: b.agente, ClienteID: b.cliente, K: limiteModoID})
	if err != nil {
		return Resultado{}, fmt.Errorf("buscar trechos da tarefa: %w", err)
	}
	ts := make([]Trecho, 0, len(linhas))
	for _, l := range linhas {
		ts = append(ts, b.achado(l.Conteudo, l.FonteNome, l.FonteID, false))
	}
	if len(ts) == 0 {
		if ts, err = b.mencoes(ctx, q, ids); err != nil {
			return Resultado{}, err
		}
	}
	r := Resultado{Itens: semRepetir(ts), Limiar: Limiar}
	if len(r.Itens) > 0 {
		um := 1.0
		r.MelhorNota = &um
	}
	return r, nil
}

// mencoes são os trechos de outra tarefa (ou sem tarefa) que citam o ID no texto.
func (b *busca) mencoes(ctx context.Context, q *db.Queries, ids []string) ([]Trecho, error) {
	ls, err := q.BuscarTrechosLiteral(ctx, db.BuscarTrechosLiteralParams{TenantID: b.tenant, ModeloEmbedding: embedding.Modelo,
		Padroes: padroesILIKE(ids), AgenteID: b.agente, ClienteID: b.cliente, K: limiteModoID})
	if err != nil {
		return nil, fmt.Errorf("buscar menções ao id: %w", err)
	}
	ts := make([]Trecho, 0, len(ls))
	for _, l := range ls {
		ts = append(ts, b.achado(l.Conteudo, l.FonteNome, l.FonteID, true))
	}
	return ts, nil
}

// achado guarda a fonte do trecho para gravar a consulta e o devolve com nota 1: filtro exato, sem limiar.
func (b *busca) achado(conteudo, fonte string, id pgtype.UUID, mencao bool) Trecho {
	b.fonteDe[fonte] = id
	return Trecho{Conteudo: conteudo, Nota: 1, Fonte: fonte, Mencao: mencao}
}
