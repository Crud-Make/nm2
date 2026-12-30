package painel

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/segredo"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/docliente"
)

const regraAtrasada = "tarefa não concluída nem arquivada com prazo antes de agora, contada uma vez mesmo com mais de um responsável"

const (
	linkDaTarefa = "/tarefas?aberto="
	maxSoltas    = 5
)

const diasDaTarefaParada = 15 // aberta sem movimento nela nem nas subtarefas há 15 dias ou mais (specs 115, item 14a, e 116, item 23)

// pesoDaPrioridade tem só as prioritárias; o número entre as duas é da urgente sem prazo.
var pesoDaPrioridade = map[string]int{"urgente": 0, "alta": 2}

func (l *leituraDaOperacao) verAtrasadas(ctx context.Context) {
	l.tentar(ctx, leituraTarefas, func(ctx context.Context) error {
		ts, err := l.tarefas(ctx)
		if err != nil {
			return err
		}
		l.juntar("tarefas atrasadas", regraAtrasada, tarefasAte(ts, l.agora, l.agora), maxItensOperacao)
		return nil
	})
}

func (l *leituraDaOperacao) verPrioritarias(ctx context.Context) {
	l.out.Vazio = "Nenhuma tarefa aberta com prioridade urgente ou alta."
	l.tentar(ctx, leituraTarefas, func(ctx context.Context) error {
		ts, err := l.tarefas(ctx)
		if err != nil {
			return err
		}
		l.juntar("tarefas prioritárias", "tarefa não concluída nem arquivada com prioridade urgente ou alta, a urgente primeiro e, entre iguais, "+
			"a de prazo mais perto; quando é o prazo, e a que vem sem ele não tem prazo", prioritarias(ts, l.agora), maxItensOperacao)
		return nil
	})
}

func (l *leituraDaOperacao) verParadas(ctx context.Context) {
	l.out.Vazio = fmt.Sprintf("Nenhuma tarefa aberta parada há %d dias ou mais.", diasDaTarefaParada)
	l.tentar(ctx, leituraTarefas, func(ctx context.Context) error {
		ts, err := l.tarefas(ctx)
		if err != nil {
			return err
		}
		l.juntar("tarefas paradas", fmt.Sprintf("tarefa não concluída nem arquivada, sem movimento há %d dias ou mais, a mais parada primeiro. "+
			"Movimento é comentário, mudança, anexo, item de checklist marcado ou subtarefa nova, nela ou nas subtarefas de qualquer "+
			"nível; o que a importação grava sozinha não conta", diasDaTarefaParada), paradas(ts, l.agora), maxItensOperacao)
		return nil
	})
	// com termo que nada achou, o total é do escritório e faria o nome que não existe contar como respondido
	if len(l.termo) == 0 || slices.ContainsFunc(l.out.Partes, func(p ParteDaOperacao) bool { return p.Total > 0 }) {
		dizerPendenciasFora(ctx, l)
	}
}

// tarefas lê as abertas pela leitura das pendências do painel (spec 096). Quem não é admin lê as próprias e as que não são de ninguém,
// que a tela /tarefas mostra a todo papel (spec 117): o recorte por pessoa é do juntar, que conta as sem dono.
func (l *leituraDaOperacao) tarefas(ctx context.Context) ([]tarefa.Aberta, error) {
	ts, err := tarefa.AbertasComResponsaveis(ctx, l.Banco, l.quem, pgtype.UUID{}, l.agora)
	for i := range ts {
		ts[i].Responsaveis = separarQuemSaiu(l, linkDaTarefa+ts[i].ID.String(), ts[i].Responsaveis)
	}
	if l.admin() {
		return ts, err
	}
	return slices.DeleteFunc(ts, func(t tarefa.Aberta) bool {
		if len(t.Responsaveis) == 0 {
			return t.Descricao == tarefa.TituloOculto
		}
		return !slices.Contains(t.Responsaveis, l.quem.UsuarioID)
	}), err
}

// tarefasAte são as com prazo antes de ate; vencida é a com prazo antes de agora, como no painel.
func tarefasAte(ts []tarefa.Aberta, agora, ate time.Time) []ItemOperacao {
	var out []ItemOperacao
	for _, t := range ts {
		if t.Prazo == nil || !t.Prazo.Before(ate) {
			continue
		}
		tipo := "vence hoje"
		if t.Prazo.Before(agora) {
			tipo = "prazo vencido"
		}
		out = append(out, itemDaTarefa(t, agora, tipo))
	}
	return out
}

func prioritarias(ts []tarefa.Aberta, agora time.Time) []ItemOperacao {
	var out []ItemOperacao
	for _, t := range ts {
		peso, ok := pesoDaPrioridade[t.Prioridade]
		if !ok {
			continue
		}
		it := itemDaTarefa(t, agora, "prioridade "+t.Prioridade)
		it.peso = peso
		switch {
		case t.Prazo == nil:
			it.peso++
		case t.Prazo.Before(agora):
			it.Motivos, it.tipos = append(it.Motivos, motivoPrazoVencido), append(it.tipos, motivoPrazoVencido)
		}
		out = append(out, it)
	}
	return out
}

// paradas conta dias de calendário em São Paulo, como o processo parado.
func paradas(ts []tarefa.Aberta, agora time.Time) []ItemOperacao {
	var out []ItemOperacao
	for _, t := range ts {
		movida := t.MovidaEm.In(fusoSP)
		dias := diasEntre(movida, agora.In(fusoSP))
		if dias < diasDaTarefaParada {
			continue
		}
		it := itemDaTarefa(t, agora, "sem movimento nela nem nas subtarefas")
		it.tipos, it.ordem = nil, t.MovidaEm
		it.Quando, it.Tempo = "desde "+movida.Format(formatoDia), fmt.Sprintf("há %d dias", dias)
		out = append(out, it)
	}
	return out
}

func itemDaTarefa(t tarefa.Aberta, agora time.Time, tipo string) ItemOperacao {
	it := ItemOperacao{Nome: t.Descricao, Cliente: t.ClienteNome, Motivos: []string{tipo}, tipos: []string{tipo},
		Link: linkDaTarefa + t.ID.String(), donos: t.Responsaveis, cliente: t.ClienteID}
	if t.Prazo != nil {
		it.ordem, it.Quando = *t.Prazo, t.Prazo.In(fusoSP).Format(formatoHora)
		if t.Prazo.Before(agora) {
			it.Tempo = atraso(agora, *t.Prazo)
		}
	}
	return it
}

// atraso conta os dias civis de São Paulo desde o vencimento.
func atraso(agora, venceu time.Time) string {
	switch n := diasEntre(venceu.In(fusoSP), agora.In(fusoSP)); n {
	case 0:
		return "venceu hoje"
	case 1:
		return "1 dia de atraso"
	default:
		return fmt.Sprintf("%d dias de atraso", n)
	}
}

// TarefaSolta é uma tarefa que cita o nome procurado e que ninguém ligou a cliente: pode ser de outra pessoa com o mesmo nome.
type TarefaSolta struct {
	Titulo       string   `json:"titulo"`
	Status       string   `json:"status"`
	Responsaveis []string `json:"responsaveis"`
	Link         string   `json:"link"`
}

// dizerSoltas procura, quando o assunto não achou nada com o nome, a tarefa que só o cita, aberta ou concluída (spec 117). Do cliente
// travado, só a direção sabe, como no histórico.
func dizerSoltas(ctx context.Context, l *leituraDaOperacao, termo string) {
	l.tentar(ctx, "tarefas sem pasta", func(ctx context.Context) error {
		if travado, err := travadoComONome(ctx, l, termo); err != nil || travado {
			return err
		}
		ts, _, err := docliente.QueCitam(ctx, l.Banco, l.quem, termo, maxSoltas)
		for _, t := range ts {
			l.out.TarefasSoltas = append(l.out.TarefasSoltas, TarefaSolta{Titulo: cortarNome(segredo.Trocar(t.Titulo)), Status: t.Status,
				Responsaveis: t.Responsaveis, Link: linkDaTarefa + t.TarefaID.String()})
		}
		return err
	})
}

func travadoComONome(ctx context.Context, l *leituraDaOperacao, termo string) (bool, error) {
	if l.admin() {
		return false, nil
	}
	travados, err := controladoria.ClientesTravados(ctx, l.Banco, l.quem.TenantID)
	if err != nil {
		return false, err
	}
	nomes, err := controladoria.NomesDeClientes(ctx, l.Banco, l.quem.TenantID, travados)
	for _, n := range nomes {
		if casa(palavrasDoTermo(termo), n) {
			return true, err
		}
	}
	return false, err
}

// dizerPendenciasFora diz que a pendência de pasta não é tarefa e não está entre as paradas: calada, a lista de tarefas passa por tudo o
// que está parado nas pastas (spec 117).
func dizerPendenciasFora(ctx context.Context, l *leituraDaOperacao) {
	l.tentar(ctx, "pendências das pastas", func(ctx context.Context) error {
		ps, err := controladoria.PendenciasDasPastas(ctx, l.Banco, l.quem.TenantID, pgtype.UUID{})
		if err == nil && len(ps) > 0 {
			l.out.ForaDaqui = fmt.Sprintf("Aqui só há tarefas. As pastas dos clientes têm %d pendências abertas, de todo o escritório, a mais antiga desde %s: "+
				"estão no assunto pendencias.", len(ps), ps[0].CriadoEm.In(fusoSP).Format(formatoDia))
		}
		return err
	})
}
