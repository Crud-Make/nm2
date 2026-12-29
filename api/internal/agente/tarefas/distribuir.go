package tarefas

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Limites e textos da distribuição (spec 111, item 2).
const (
	AcaoDistribuir    = "tarefas.distribuir"
	maxPorCartao      = 20
	papelDaEscrita    = sessao.Atendente // x-papel de PATCH e POST /v1/tarefas
	semPermissao      = "Isso não dá para fazer por aqui com o acesso desta pessoa; sugira pedir a alguém da equipe."
	umaPorResposta    = "Já há uma proposta nesta resposta; a próxima vem depois da confirmação."
	minimoDoTitulo    = 12                                                                 // abaixo disso a pessoa não reconhece a tarefa no cartão
	noCartao          = "O cartão mostra cada item como vai ficar; a pessoa confirma ali." // sem o texto das tarefas: ele não volta ao modelo
	leiaAsTarefasAnte = "Use só ids que ver_tarefas_a_distribuir devolveu: a tarefa precisa estar atrasada ou sem responsável e a pessoa precisa ter acesso a ela."
)

// linhaDistribuir é uma troca proposta: a situação que a pessoa viu no cartão e quem assume.
type linhaDistribuir struct {
	tarefa.Situacao
	Titulo   string      `json:"titulo"`
	De       string      `json:"de"`
	Para     pgtype.UUID `json:"para"`
	ParaNome string      `json:"paraNome"`
	motivo   string
}

type dadosDistribuir struct {
	Linhas []linhaDistribuir `json:"linhas"`
}

type grupoPedido struct {
	Responsavel string   `json:"responsavel"`
	Tarefas     []string `json:"tarefas"`
}

// podePropor recusa quem não tem o papel da tela e o segundo cartão da mesma resposta.
func (v *vez) podePropor(ctx context.Context, ch ia.Chamada) (ia.Resultado, bool) {
	switch {
	case !v.p.Quem.Papel.Alcanca(papelDaEscrita):
		return equipe.Recusar(ctx, ch.Nome, v.p.Quem.TenantID, semPermissao), false
	case v.temCartao(ctx):
		return equipe.Recusar(ctx, ch.Nome, v.p.Quem.TenantID, umaPorResposta), false
	}
	return ia.Resultado{}, true
}

func (v *vez) temCartao(ctx context.Context) bool {
	return v.acao != nil || v.proposta != nil || v.criada.Valid || equipe.JaPropos(ctx)
}

// propor guarda a ação para o cartão; nada grava.
func (v *vez) propor(ctx context.Context, ch ia.Chamada, tipo, resumo string, dados any) ia.Resultado {
	b, err := json.Marshal(dados)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, v.p.Quem.TenantID, nil, err, "Não consegui montar a proposta agora.")
	}
	v.acao = &equipe.Acao{Tipo: tipo, Resumo: resumo, Dados: b}
	equipe.Propor(ctx, v.acao)
	return equipe.Devolver(ctx, ch.Nome, v.p.Quem.TenantID, map[string]string{"proposta": noCartao}, nil, "")
}

func (v *vez) proporDistribuicao(ctx context.Context, ch ia.Chamada) ia.Resultado {
	if r, pode := v.podePropor(ctx, ch); !pode {
		return r
	}
	t := v.p.Quem.TenantID
	var e struct {
		Pessoas []grupoPedido `json:"pessoas"`
	}
	if !ler(ch.Entrada, &e) {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: pessoas, cada uma com responsavel e tarefas.")
	}
	q, err := v.lerQuadro(ctx)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui ler as tarefas agora.")
	}
	linhas, recusa := q.montar(e.Pessoas)
	if recusa != "" {
		return equipe.Recusar(ctx, ch.Nome, t, recusa)
	}
	ids := make([]pgtype.UUID, len(linhas))
	for i, l := range linhas {
		ids[i] = l.TarefaID
	}
	atuais, err := tarefa.SituacaoDasTarefas(ctx, v.c.pool, v.p.Quem, ids)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui ler as tarefas agora.")
	}
	for i, l := range linhas {
		s, ok := atuais[l.TarefaID]
		if !ok || !slices.Equal(s.Responsaveis, l.Responsaveis) {
			return equipe.Recusar(ctx, ch.Nome, t, "Uma tarefa mudou agora mesmo; leia as tarefas de novo.")
		}
		linhas[i].Situacao = s
	}
	resumo := textoDaDistribuicao(linhas, q.carga)
	if resumo == "" {
		return equipe.Recusar(ctx, ch.Nome, t, "Não cabe tudo num cartão; proponha menos tarefas.")
	}
	return v.propor(ctx, ch, AcaoDistribuir, resumo, dadosDistribuir{Linhas: linhas})
}

// montar confere cada id e cada pessoa contra o quadro; recusa não vazia vai ao modelo como está.
func (q quadro) montar(grupos []grupoPedido) (linhas []linhaDistribuir, recusa string) {
	vistas := map[pgtype.UUID]bool{}
	for _, g := range grupos {
		p, ok := pessoaDaEquipe(q.equipe, q.quem, g.Responsavel)
		if !ok {
			return nil, "Não achei uma só pessoa da equipe com o nome " + g.Responsavel + "; pergunte qual."
		}
		for _, s := range g.Tarefas {
			var id pgtype.UUID
			if id.Scan(s) != nil {
				return nil, leiaAsTarefasAnte
			}
			a, existe := q.porID[id]
			switch {
			case !existe:
				return nil, leiaAsTarefasAnte
			case vistas[id]:
				return nil, "A mesma tarefa veio duas vezes; mande cada uma para uma pessoa só."
			case len(a.Responsaveis) > 1: // shortcut: o Desfazer guarda um responsável só, aceitar várias pessoas quando ele guardar a lista
				return nil, "A tarefa " + s + " tem mais de um responsável; deixe essa fora e diga à pessoa que troque na tela."
			case slices.Contains(a.Responsaveis, p.ID):
				return nil, "A tarefa " + s + " já é de " + p.Nome + "; deixe essa fora."
			}
			vistas[id] = true
			linhas = append(linhas, q.linha(a, p))
		}
	}
	if len(linhas) == 0 || len(linhas) > maxPorCartao {
		return nil, fmt.Sprintf("Mande de 1 a %d tarefas por cartão; o resto vem depois da confirmação.", maxPorCartao)
	}
	return linhas, ""
}

func (q quadro) linha(a tarefa.Aberta, p usuario.Pessoa) linhaDistribuir {
	l := linhaDistribuir{Titulo: strings.Join(strings.Fields(a.Descricao), " "), Para: p.ID, ParaNome: p.Nome}
	l.TarefaID, l.Prazo, l.Responsaveis = a.ID, a.Prazo, a.Responsaveis
	if len(a.Responsaveis) > 0 {
		l.De = q.nomes[a.Responsaveis[0]]
	}
	switch {
	case !a.ClienteID.Valid:
	case slices.Contains(q.daPasta[a.ClienteID], p.ID):
		l.motivo = "já cuida do cliente"
	case slices.Contains(q.doCliente[a.ClienteID], p.ID):
		l.motivo = "já tem tarefa do cliente"
	}
	return l
}

// textoDaDistribuicao é o cartão: por quem assume, com a carga antes e depois, e cada tarefa com o responsável de
// hoje. Não cabendo, encurta só os títulos; vazio quando nem assim cabe.
func textoDaDistribuicao(linhas []linhaDistribuir, carga map[pgtype.UUID]int) string {
	const folga = 2 // o "…" de cada título e a sobra da divisão
	maior := 0
	for _, l := range linhas {
		maior = max(maior, utf8.RuneCountInString(l.Titulo))
	}
	texto := montarTexto(linhas, carga, maior)
	if utf8.RuneCountInString(texto) <= equipe.MaxResumo {
		return texto
	}
	titulo := (equipe.MaxResumo-utf8.RuneCountInString(montarTexto(linhas, carga, 0)))/len(linhas) - folga
	if titulo < minimoDoTitulo {
		return ""
	}
	return montarTexto(linhas, carga, titulo)
}

func montarTexto(linhas []linhaDistribuir, carga map[pgtype.UUID]int, titulo int) string {
	grupos := map[pgtype.UUID][]linhaDistribuir{}
	var ordem []pgtype.UUID
	for _, l := range linhas {
		if grupos[l.Para] == nil {
			ordem = append(ordem, l.Para)
		}
		grupos[l.Para] = append(grupos[l.Para], l)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Trocar o responsável de %d tarefa(s).", len(linhas))
	for _, para := range ordem {
		g := grupos[para]
		fmt.Fprintf(&b, "\n\nPara %s (tem %d abertas, recebe %d):", g[0].ParaNome, carga[para], len(g))
		for _, l := range g {
			b.WriteString("\n- " + cortar(l.Titulo, titulo))
			if l.Prazo != nil {
				b.WriteString(" · prazo " + diaDe(l.Prazo))
			}
			b.WriteString(" · hoje " + deQuem(l.De))
			if l.motivo != "" {
				b.WriteString(" · " + l.motivo)
			}
		}
	}
	return b.String()
}

func deQuem(nome string) string {
	if nome == "" {
		return "sem responsável"
	}
	return "com " + nome
}

func cortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
