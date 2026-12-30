package dossie

import (
	"context"

	"github.com/Crud-Make/nm2/api/internal/tarefa/docliente"
)

// TarefaSemPasta é uma tarefa que cita o nome completo do cliente e que ninguém ligou à pasta dele (spec 116, item 25).
type TarefaSemPasta struct {
	Titulo       string   `json:"titulo"`
	Status       string   `json:"status"`
	Responsaveis []string `json:"responsaveis,omitempty"`
	Link         string   `json:"link"`
}

// tarefasSemPasta só preenche a parte quando acha ou quando a pediram: sem nenhuma, o histórico sai como sempre saiu.
func (l *leitor) tarefasSemPasta(ctx context.Context) error {
	ts, total, err := docliente.QueCitam(ctx, l.pool, l.quem, l.h.Pasta.Nome, l.h.pagina.teto(tetoDaLista))
	if err != nil || (total == 0 && l.h.pagina.parte == "") {
		return err
	}
	itens := make([]TarefaSemPasta, len(ts))
	for i, t := range ts {
		itens[i] = TarefaSemPasta{Titulo: seguro("", t.Titulo), Status: legivel(t.Status), Responsaveis: t.Responsaveis,
			Link: linkDaTarefa + t.TarefaID.String()}
	}
	l.h.TarefasSemPasta = folha(l.h.pagina, itens, total, tetoDaLista)
	return nil
}
