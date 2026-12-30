package dossie

import (
	"context"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/tarefa/docliente"
)

// ItemAberto é um item de checklist por fazer numa tarefa aberta do cliente (spec 116, item 12): no ClickUp, é nele que fica o
// documento que falta. DentroDe é o item de que ele faz parte.
type ItemAberto struct {
	Item        string `json:"item"`
	DentroDe    string `json:"dentroDe,omitempty"`
	Checklist   string `json:"checklist"`
	Tarefa      string `json:"tarefa"`
	Responsavel string `json:"responsavel,omitempty"`
	Link        string `json:"link"`
}

func (l *leitor) itensDeChecklist(ctx context.Context) error {
	is, total, err := docliente.ItensAbertos(ctx, l.pool, l.quem, l.cliente, l.h.pagina.teto(tetoDaLista))
	if err != nil {
		return err
	}
	itens := make([]ItemAberto, len(is))
	for i, a := range is {
		itens[i] = ItemAberto{Checklist: seguro("", a.Checklist), Tarefa: seguro("", a.Tarefa), Responsavel: a.Responsavel,
			Link: linkDaTarefa + a.TarefaID.String()}
		rotulo := itens[i].Checklist + ": "
		if a.DentroDe != "" {
			itens[i].DentroDe = semRotulo(rotulo, a.DentroDe)
			rotulo += itens[i].DentroDe + ": "
		}
		itens[i].Item = semRotulo(rotulo, a.Texto)
	}
	l.h.ItensDeChecklist = folha(l.h.pagina, itens, total, tetoDaLista)
	return nil
}

// semRotulo mascara o texto com o rótulo na frente, que pode ser o que diz que ele é credencial, e devolve só o texto.
func semRotulo(rotulo, texto string) string {
	return strings.TrimPrefix(seguro(rotulo, texto), rotulo)
}
