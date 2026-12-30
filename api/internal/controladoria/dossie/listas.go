package dossie

import (
	"context"
	"fmt"
	"slices"

	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa/docliente"
)

const (
	linkDaTarefa    = "/tarefas?aberto="
	linkDoProcesso  = "/processos?aberto="
	linkDaAudiencia = "/audiencias/"
)

// Tarefa é uma tarefa aberta; DiasParada conta desde a última coisa feita nela ou nas subtarefas (tarefa.Aberta.MovidaEm).
type Tarefa struct {
	Titulo       string   `json:"titulo"`
	Responsaveis []string `json:"responsaveis,omitempty"`
	Prazo        string   `json:"prazo,omitempty"`
	Prioridade   string   `json:"prioridade"`
	DiasParada   int      `json:"diasParada"`
	Link         string   `json:"link"`
	IDClickUp    string   `json:"idClickUp,omitempty"`
}

// Pendencia é uma pendência em aberto na pasta.
type Pendencia struct {
	Tipo  string `json:"tipo"`
	Texto string `json:"texto"`
	Desde string `json:"desde"`
	Quem  string `json:"quem,omitempty"`
	Link  string `json:"link"`
}

// Documento é um item do barema que o cliente ainda não entregou.
type Documento struct {
	Documento string `json:"documento"`
	Barema    string `json:"barema"`
	Desde     string `json:"desde"`
	Link      string `json:"link"`
}

// Prazo é um prazo de processo em aberto; FaltamDias negativo é prazo vencido.
type Prazo struct {
	Processo   string `json:"processo"`
	DataLimite string `json:"dataLimite"`
	FaltamDias int    `json:"faltamDias"`
	Link       string `json:"link"`
}

// Audiencia é uma audiência marcada que ainda não aconteceu.
type Audiencia struct {
	Quando   string `json:"quando"`
	Tipo     string `json:"tipo"`
	Titulo   string `json:"titulo,omitempty"`
	Processo string `json:"processo,omitempty"`
	Local    string `json:"local,omitempty"`
	Advogado string `json:"advogado,omitempty"`
	Link     string `json:"link"`
}

// Processo é um processo ligado à pasta, como a lista da tela mostra.
type Processo struct {
	Numero          string `json:"numero"`
	Situacao        string `json:"situacao"`
	Area            string `json:"area,omitempty"`
	ParteContraria  string `json:"parteContraria,omitempty"`
	UltimoAndamento string `json:"ultimoAndamento,omitempty"`
	DiasParado      int    `json:"diasParado"`
	Link            string `json:"link"`
}

func (l *leitor) tarefasAbertas(ctx context.Context) error {
	ts, total, err := docliente.Abertas(ctx, l.pool, l.quem, l.cliente, int(l.h.pagina.teto(tetoDaLista)), l.agora)
	if err != nil {
		return err
	}
	itens := make([]Tarefa, len(ts))
	for i, t := range ts {
		itens[i] = Tarefa{Titulo: seguro("", t.Descricao), Responsaveis: t.Nomes, Prioridade: t.Prioridade,
			DiasParada: int(l.agora.Sub(t.MovidaEm).Hours() / 24), Link: linkDaTarefa + t.ID.String(), IDClickUp: t.IDClickUp}
		if t.Prazo != nil {
			itens[i].Prazo = hora(*t.Prazo)
		}
	}
	l.h.TarefasAbertas = folha(l.h.pagina, itens, total, tetoDaLista)
	return nil
}

func (l *leitor) pendencias(ctx context.Context) error {
	linhas, err := db.New(l.pool).PendenciasAbertasDaPasta(ctx, db.PendenciasAbertasDaPastaParams{TenantID: l.quem.TenantID,
		ClienteID: l.cliente, Teto: l.h.pagina.teto(tetoDaLista)})
	if err != nil {
		return fmt.Errorf("pendências da pasta: %w", err)
	}
	total, itens := 0, make([]Pendencia, len(linhas))
	for i, p := range linhas {
		total = int(p.Total)
		itens[i] = Pendencia{Tipo: legivel(p.Tipo), Texto: seguro("", p.Descricao), Desde: dia(p.CriadoEm.Time), Quem: p.Quem,
			Link: linkDaPasta + l.cliente.String()}
	}
	l.h.Pendencias = folha(l.h.pagina, itens, total, tetoDaLista)
	return nil
}

func (l *leitor) documentosFaltando(ctx context.Context) error {
	linhas, err := db.New(l.pool).DocumentosPendentesDaPasta(ctx, db.DocumentosPendentesDaPastaParams{TenantID: l.quem.TenantID,
		ClienteID: l.cliente, Teto: l.h.pagina.teto(tetoDaLista)})
	if err != nil {
		return fmt.Errorf("documentos que faltam: %w", err)
	}
	total, itens := 0, make([]Documento, len(linhas))
	for i, d := range linhas {
		total = int(d.Total)
		itens[i] = Documento{Documento: seguro("", d.Rotulo), Barema: seguro("", d.ModeloNome), Desde: dia(d.CriadoEm.Time),
			Link: linkDaPasta + l.cliente.String()}
	}
	l.h.DocumentosFaltando = folha(l.h.pagina, itens, total, tetoDaLista)
	return nil
}

func (l *leitor) prazos(ctx context.Context) error {
	ps, err := processo.PrazosEmAbertoDoCliente(ctx, l.pool, l.quem.TenantID, l.cliente)
	if err != nil {
		return err
	}
	hoje := processo.HojeSP(l.agora)
	itens := make([]Prazo, len(ps))
	for i, p := range ps {
		itens[i] = Prazo{Processo: p.NumeroCNJ, DataLimite: p.DataLimite.Format(formatoDia),
			FaltamDias: int(p.DataLimite.Sub(hoje).Hours() / 24), Link: linkDoProcesso + p.ProcessoID.String()}
	}
	l.h.Prazos = folha(l.h.pagina, itens, len(itens), tetoDaLista)
	return nil
}

func (l *leitor) processos(ctx context.Context) error {
	ps, err := processo.ListarTodos(ctx, l.pool, l.quem.TenantID, processo.Filtro{ClienteID: l.cliente})
	if err != nil {
		return err
	}
	itens := make([]Processo, len(ps))
	for i, p := range ps {
		itens[i] = Processo{Numero: processo.FormatarCNJ(p.NumeroCNJ), Situacao: legivel(p.Situacao), Area: p.Area,
			ParteContraria: seguro("", p.ParteContraria), DiasParado: p.DiasParado, Link: linkDoProcesso + p.ID.String()}
		if !p.UltimaMovimentacao.IsZero() {
			itens[i].UltimoAndamento = p.UltimaMovimentacao.Format(formatoDia)
		}
	}
	l.h.Processos = folha(l.h.pagina, itens, len(itens), tetoDaLista)
	return nil
}

func (l *leitor) advogadosQueSairam(ctx context.Context, as []audiencia.Audiencia) ([]string, error) {
	var ids []string
	for _, a := range as {
		if a.Advogado != nil {
			ids = append(ids, a.Advogado.ID)
		}
	}
	sairam, err := db.New(l.pool).QuemSaiu(ctx, db.QuemSaiuParams{TenantID: l.quem.TenantID, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("advogados que saíram do escritório: %w", err)
	}
	return sairam, nil
}

func daAudiencia(a audiencia.Audiencia) Audiencia {
	item := Audiencia{Quando: hora(a.DataHora), Tipo: audiencia.RotuloDoTipo(a.Tipo), Titulo: seguro("", a.Titulo),
		Processo: a.NumeroProcesso, Local: seguro("", a.Local), Link: linkDaAudiencia + a.ID}
	if a.Advogado != nil {
		item.Advogado = a.Advogado.Nome
	}
	return item
}

// audiencias separa a mesma leitura: a que vem vai para a lista e a que passou, para o feito. A cancelada e a
// redesignada ficam fora das duas.
func (l *leitor) audiencias(ctx context.Context) error {
	as, err := audiencia.DoCliente(ctx, l.pool, l.quem.TenantID, l.cliente)
	if err != nil {
		return err
	}
	sairam, err := l.advogadosQueSairam(ctx, as)
	if err != nil {
		return err
	}
	var proximas []Audiencia
	var passadas []fato
	for _, a := range as {
		realizada := a.Status == "realizada"
		if !realizada && a.Status != "agendada" {
			continue
		}
		item := daAudiencia(a)
		if !realizada && !a.DataHora.Before(l.agora) {
			if a.Advogado != nil && slices.Contains(sairam, a.Advogado.ID) {
				item.Advogado += " (saiu do escritório)" // a marca de PastaDoDossie
			}
			proximas = append(proximas, item)
			continue
		}
		oQue := "Audiência realizada: "
		if !realizada {
			oQue = "Audiência já passou e está sem resultado lançado: "
		}
		passadas = append(passadas, fato{Fato{Quando: item.Quando, Tipo: "audiência", Quem: item.Advogado,
			OQue: seguro(oQue+item.Tipo+" ", a.Titulo), Link: item.Link}, a.DataHora, realizada})
	}
	if l.h.pagina.quer("proximasAudiencias") {
		l.h.ProximasAudiencias = folha(l.h.pagina, proximas, len(proximas), tetoDaLista)
	}
	l.fontes[dasAudiencias] = fonte{passadas, len(passadas)}
	return nil
}
