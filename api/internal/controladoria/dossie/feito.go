package dossie

import (
	"context"
	"slices"
	"time"

	"github.com/Crud-Make/nm2/api/internal/processo/andamentos"
	"github.com/Crud-Make/nm2/api/internal/tarefa/docliente"
)

// Fato é uma coisa feita para o cliente. IDClickUp só na tarefa importada, para abrir o histórico completo dela.
type Fato struct {
	Quando    string `json:"quando"`
	Tipo      string `json:"tipo"`
	Quem      string `json:"quem,omitempty"`
	OQue      string `json:"oQue"`
	Link      string `json:"link"`
	IDClickUp string `json:"idClickUp,omitempty"`
}

// fato é o Fato com a hora da ordem e se alguém o fez: o que a importação e o sistema gravam sozinhos não é providência.
type fato struct {
	Fato
	em          time.Time
	providencia bool
}

type fonte struct {
	fatos []fato
	total int
}

const (
	daPasta = iota
	dasTarefas
	dosProcessos
	dasAudiencias
)

// juntarFatos ordena os fatos das fontes; no empate de hora vale a ordem delas e a de cada leitura, que é sempre a mesma. Com alguma sem
// leitura, a última providência não pode ser afirmada, nem o que vem depois do que já foi dito.
func (l *leitor) juntarFatos(completo bool) {
	var fatos []fato
	total := 0
	for _, f := range l.fontes {
		fatos, total = append(fatos, f.fatos...), total+f.total
	}
	slices.SortStableFunc(fatos, func(a, b fato) int { return b.em.Compare(a.em) })
	if !completo && l.h.pagina.parte == "" {
		l.h.NaoLido = append(l.h.NaoLido, "ultimaProvidencia")
	} else if i := slices.IndexFunc(fatos, func(f fato) bool { return f.providencia }); i >= 0 && l.h.pagina.parte == "" {
		l.h.UltimaProvidencia = &fatos[i].Fato
	}
	if !completo && (total == 0 || l.h.pagina.antes > 0) {
		return
	}
	itens := make([]Fato, len(fatos))
	for i := range itens {
		itens[i] = fatos[i].Fato
	}
	feito := folha(l.h.pagina, itens, total, tetoDeFatos)
	feito.incompleta = !completo
	l.h.Feito = feito.cortar(tetoDeFatos)
}

func (l *leitor) fatosDasTarefas(ctx context.Context) error {
	fs, total, err := docliente.Feitos(ctx, l.pool, l.quem, l.cliente, l.h.pagina.teto(tetoDeFatos))
	if err != nil {
		return err
	}
	fatos := make([]fato, len(fs))
	for i, f := range fs {
		tipo, oQue, titulo := "tarefa concluída", seguro("", f.Titulo), "“"+curto(f.Titulo)+"”"
		switch f.Tipo {
		case docliente.Comentario:
			tipo, oQue = "comentário", seguro("Na tarefa "+titulo+": ", f.Texto)
		case docliente.MudancaDeStatus:
			tipo, oQue = "mudança de status", seguro("Tarefa "+titulo+": passou para ", legivel(f.Texto))
		case docliente.ItemMarcado:
			tipo, oQue = "item de checklist", seguro("Na tarefa "+titulo+", item marcado como feito: ", f.Texto)
		case docliente.Anexo:
			tipo, oQue = "anexo", seguro("Na tarefa "+titulo+", anexo: ", f.Texto)
		}
		if f.DaImportacao {
			oQue += " (a data é a da importação, não a do fato)"
		} else if f.NoClickUp {
			oQue += " (no ClickUp, que não diz por quem)"
		}
		fatos[i] = fato{Fato{hora(f.Em), tipo, f.Quem, oQue, linkDaTarefa + f.TarefaID.String(), f.IDClickUp}, f.Em, f.Providencia}
	}
	l.fontes[dasTarefas] = fonte{fatos, total}
	return nil
}

func (l *leitor) fatosDosProcessos(ctx context.Context) error {
	as, total, err := andamentos.DoCliente(ctx, l.pool, l.quem.TenantID, l.cliente, l.h.pagina.teto(tetoDeFatos))
	if err != nil {
		return err
	}
	fatos := make([]fato, len(as))
	for i, a := range as {
		// a hora do lançamento, sem sair do dia do andamento: é a ordem em que a leitura os traz, e fora dela a página pularia algum
		comeco := time.Date(a.Dia.Year(), a.Dia.Month(), a.Dia.Day(), 0, 0, 0, 0, fusoSP)
		fim, em := comeco.AddDate(0, 0, 1).Add(-time.Microsecond), a.RecebidoEm
		if em.Before(comeco) {
			em = comeco
		} else if em.After(fim) {
			em = fim
		}
		fatos[i] = fato{Fato{Quando: a.Dia.Format(formatoDia), Tipo: "andamento", Quem: a.Quem, OQue: seguro("Processo "+a.Numero+": ", a.Resumo),
			Link: linkDoProcesso + a.ProcessoID.String()}, em, a.Quem != ""}
	}
	l.fontes[dosProcessos] = fonte{fatos, total}
	return nil
}
