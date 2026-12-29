package tarefas

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/ligacao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

const naoAchou = "Não achei, ou a pessoa não tem acesso."

func (v *vez) listarListas(ctx context.Context) ia.Resultado {
	es, err := tarefa.Arvore(ctx, v.c.pool, v.p.Quem, false)
	return equipe.Devolver(ctx, ListarListas.Nome, v.p.Quem.TenantID, map[string]any{"espacos": es}, err, "Não consegui ler o ClickNM agora.")
}

func (v *vez) listarTarefas(ctx context.Context, ch ia.Chamada) ia.Resultado {
	var e struct {
		ListaID         string `json:"listaId"`
		IncluirFechadas bool   `json:"incluirFechadas"`
		Pagina          int    `json:"pagina"`
	}
	var id pgtype.UUID
	if !ler(ch.Entrada, &e) || id.Scan(e.ListaID) != nil || e.Pagina < 0 {
		return equipe.Recusar(ctx, ch.Nome, v.p.Quem.TenantID, "Entrada inválida: listaId é o id de uma lista.")
	}
	pg, err := tarefa.TarefasDaListaClickNM(ctx, v.c.pool, v.p.Quem, id, e.IncluirFechadas, max(e.Pagina, 1))
	return equipe.DevolverConteudo(ctx, ch.Nome, v.p.Quem.TenantID, "lista "+id.String(), pg, err, naoAchou)
}

func (v *vez) verStatus(ctx context.Context, ch ia.Chamada) ia.Resultado {
	var e struct {
		DonoTipo string `json:"donoTipo"`
		ID       string `json:"id"`
	}
	var id pgtype.UUID
	if !ler(ch.Entrada, &e) || id.Scan(e.ID) != nil {
		return equipe.Recusar(ctx, ch.Nome, v.p.Quem.TenantID, "Entrada inválida: donoTipo (espaco, pasta ou lista) e id.")
	}
	st, err := tarefa.VerStatus(ctx, v.c.pool, v.p.Quem, e.DonoTipo, id)
	return equipe.Devolver(ctx, ch.Nome, v.p.Quem.TenantID, st, err, naoAchou)
}

// verLigacao devolve só o parecer: a transcrição e o áudio não vão ao modelo.
func (v *vez) verLigacao(ctx context.Context, ch ia.Chamada) ia.Resultado {
	var e struct {
		ID string `json:"id"`
	}
	var id pgtype.UUID
	if !ler(ch.Entrada, &e) || id.Scan(e.ID) != nil {
		return equipe.Recusar(ctx, ch.Nome, v.p.Quem.TenantID, "Entrada inválida: id da ligação.")
	}
	d, err := v.c.ligacoes.Ver(ctx, v.p.Quem.TenantID, id)
	var parecer *ligacao.Parecer
	if err == nil {
		parecer = d.Parecer
	}
	return equipe.DevolverConteudo(ctx, ch.Nome, v.p.Quem.TenantID, "ligação "+id.String(), map[string]any{"parecer": parecer}, err, naoAchou)
}
