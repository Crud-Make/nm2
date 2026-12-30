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

// buscarPorID: pergunta com ID do ClickUp que tem trecho próprio (tarefa_id igual a um dos IDs) volta só com os
// trechos dessas tarefas, pelo filtro exato, sem embedding nem busca por significado (spec 091, 2ª rodada, item 1).
// Sem ID, ou sem trecho de nenhum deles (o termo pode não ser ID de tarefa: "covid19"), volta vazio e quem chama segue
// pela busca híbrida, com as menções no topo (buscarMencoes).
func (s *Servico) buscarPorID(ctx context.Context, b *busca) (Resultado, error) {
	r := Resultado{Itens: []Trecho{}, Limiar: Limiar}
	if len(b.ids) == 0 {
		return r, nil
	}
	linhas, err := db.New(s.pool).BuscarTrechosPorTarefa(ctx, db.BuscarTrechosPorTarefaParams{TenantID: b.tenant,
		ModeloEmbedding: embedding.Modelo, Ids: b.ids, AgenteID: b.agente, ClienteID: b.cliente, Direcao: b.direcao, Areas: b.areas, K: limiteModoID,
		ClientesTravados: b.travados.Clientes, TarefasTravadas: b.travados.Tarefas})
	if err != nil {
		return Resultado{}, fmt.Errorf("buscar trechos da tarefa: %w", err)
	}
	ts := make([]Trecho, 0, len(linhas))
	for _, l := range linhas {
		ts = append(ts, b.achado(l.Conteudo, l.FonteNome, l.FonteID, false))
	}
	if r.Itens = semRepetir(ts); len(r.Itens) > 0 {
		um := 1.0
		r.MelhorNota = &um
	}
	return r, nil
}

// buscarMencoes acha, na transação da busca híbrida, os trechos que citam no texto um termo com formato de ID sem
// tarefa própria; marcados como menção, entram no topo (comMencoes).
func (b *busca) buscarMencoes(ctx context.Context, q *db.Queries, k int32) error {
	if len(b.ids) == 0 {
		return nil
	}
	ls, err := q.BuscarTrechosLiteral(ctx, db.BuscarTrechosLiteralParams{TenantID: b.tenant, ModeloEmbedding: embedding.Modelo,
		Padroes: padroesILIKE(b.ids), AgenteID: b.agente, ClienteID: b.cliente, Direcao: b.direcao, Areas: b.areas, K: k,
		ClientesTravados: b.travados.Clientes, TarefasTravadas: b.travados.Tarefas})
	if err != nil {
		return fmt.Errorf("buscar menções ao id: %w", err)
	}
	for _, l := range ls {
		b.mencoes = append(b.mencoes, b.achado(l.Conteudo, l.FonteNome, l.FonteID, true))
	}
	return nil
}

// achado guarda a fonte do trecho para gravar a consulta e o devolve com nota 1: filtro exato, sem limiar.
func (b *busca) achado(conteudo, fonte string, id pgtype.UUID, mencao bool) Trecho {
	b.fonteDe[fonte] = id
	return Trecho{Conteudo: conteudo, Nota: 1, Fonte: fonte, Mencao: mencao}
}
