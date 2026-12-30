package painel

import (
	"context"
	"math"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// nadaComOTermo diz como procurar de novo: "processo da Maria" não acha a Maria, porque "processo" não está no nome.
const nadaComOTermo = "Nada encontrado: toda palavra do termo precisa estar no nome. Se foi outra junto, procure de novo só com o nome ou o número."

// nadaDoTermoNoAssunto não deixa concluir que o escritório está sem pendência: só o que tem o termo foi olhado.
const nadaDoTermoNoAssunto = "Nada encontrado com esse termo neste assunto, o que não quer dizer que o escritório esteja sem pendência. Toda palavra " +
	"do termo precisa estar no cliente, no processo ou no título; se foi outra junto, procure de novo só com o nome ou o número."

const semTermo = RecusaDaOperacao("Diga o nome do cliente, o número do processo ou o assunto da tarefa.")

// filtrarPeloTermo vale para todo assunto menos o responsavel, em que cada leitura procura nos campos dela; sem termo, nada muda.
func filtrarPeloTermo(l *leituraDaOperacao, p PedidoDaOperacao) error {
	termo := strings.TrimSpace(p.Termo)
	if termo == "" || p.Assunto == OperacaoResponsavel {
		return nil
	}
	if l.termo = palavrasDoTermo(processo.FormatarCNJ(termo)); len(l.termo) == 0 {
		return semTermo
	}
	return nil
}

// doTermo diz se o item tem o termo; sem termo, todos têm. O título oculto da tarefa de espaço privado não conta como título.
func doTermo(l *leituraDaOperacao, it ItemOperacao) bool {
	return len(l.termo) == 0 || (it.Nome != tarefa.TituloOculto && casa(l.termo, it.Nome, it.Cliente, it.achar, l.pastas[it.Link]))
}

// lerPastas dá a doTermo o nome da pasta, por onde a tela também acha o processo; sem termo não há o que ler.
func lerPastas(ctx context.Context, l *leituraDaOperacao) {
	if len(l.termo) == 0 {
		return
	}
	l.tentar(ctx, "pastas dos processos", func(ctx context.Context) error {
		ps, err := processo.Pastas(ctx, l.Banco, l.quem.TenantID)
		l.pastas = make(map[string]string, len(ps))
		for id, nomes := range ps {
			l.pastas[linkDoProcesso(id.String())] = nomes
		}
		return err
	})
}

// verResponsavel procura o termo na pasta, no processo e na tarefa, aberta ou já concluída, e diz quem responde por cada um.
func (l *leituraDaOperacao) verResponsavel(ctx context.Context, termo string) error {
	ps := palavrasDoTermo(termo)
	if len(ps) == 0 {
		return semTermo
	}
	l.out.Vazio = nadaComOTermo
	procurar := func(nome, regra string, ler func(context.Context, []string) ([]ItemOperacao, error)) {
		l.tentar(ctx, nome, func(ctx context.Context) error {
			itens, err := ler(ctx, ps)
			if err == nil {
				l.juntar(nome, regra, itens, maxItensPorParte)
			}
			return err
		})
	}
	procurar("pastas", "advogado e estagiário da pasta não arquivada", l.pastasCom)
	procurar("processos", "responsável da caixa da última movimentação, advogado e estagiário da pasta do cliente", l.processosCom)
	procurar("tarefas abertas", "todos os responsáveis da tarefa não concluída", l.tarefasCom)
	procurar("tarefas concluídas", "tarefa marcada como concluída, a mais nova primeiro; o motivo diz quem concluiu ou, sem esse registro, quem respondia por ela",
		func(ctx context.Context, ps []string) ([]ItemOperacao, error) { return concluidasCom(ctx, l, ps) })
	return nil
}

func (l *leituraDaOperacao) pastasCom(ctx context.Context, ps []string) (itens []ItemOperacao, err error) {
	pg, err := controladoria.Listar(ctx, l.Banco, l.quem.TenantID, controladoria.Filtros{Pagina: 1, PorPagina: math.MaxInt32})
	for _, c := range pg.Itens {
		if casa(ps, c.Nome) {
			itens = append(itens, ItemOperacao{Nome: "Pasta de " + c.Nome, Motivos: []string{"responde pela pasta"},
				Link: "/controladoria/" + c.ID, donos: donosDaPasta(c)})
		}
	}
	return itens, err
}

func (l *leituraDaOperacao) processosCom(ctx context.Context, ps []string) (itens []ItemOperacao, err error) {
	todos, err := processo.ListarTodos(ctx, l.Banco, l.quem.TenantID, processo.Filtro{})
	if err != nil {
		return nil, err
	}
	donos, err := processo.Responsaveis(ctx, l.Banco, l.quem.TenantID)
	for _, p := range todos {
		it := itemDoProcesso(p, donos[p.ID], "", "responde pelo processo")
		if it.tipos = nil; casa(ps, it.Nome, p.NumeroCNJ, it.Cliente, p.ParteContraria) {
			itens = append(itens, it)
		}
	}
	return itens, err
}

// tarefasCom procura também nas de colega: a tela /tarefas mostra a todo papel a que está fora de espaço privado.
func (l *leituraDaOperacao) tarefasCom(ctx context.Context, ps []string) (itens []ItemOperacao, err error) {
	ts, err := tarefa.AbertasComResponsaveis(ctx, l.Banco, l.quem, pgtype.UUID{}, l.agora)
	for _, x := range ts {
		if x.Descricao != tarefa.TituloOculto && casa(ps, x.Descricao, x.ClienteNome) {
			it := itemDaTarefa(x, l.agora, "responde pela tarefa")
			it.tipos = nil
			itens = append(itens, it)
		}
	}
	return itens, err
}

// concluidasCom procura nas já concluídas com a visão das abertas; responsavel é só gente ativa, e o motivo, também quem já saiu.
func concluidasCom(ctx context.Context, l *leituraDaOperacao, ps []string) ([]ItemOperacao, error) {
	ts, err := tarefa.ConcluidasComResponsaveis(ctx, l.Banco, l.quem)
	if err != nil {
		return nil, err
	}
	ts = slices.DeleteFunc(ts, func(t tarefa.TarefaConcluida) bool { return !casa(ps, t.Descricao, t.ClienteNome) })
	var gente []pgtype.UUID
	for _, t := range ts {
		gente = append(append(gente, t.ConcluidaPor), t.Responsaveis...)
	}
	nomes, err := usuario.NomesDeUsuarios(ctx, l.Banco, l.quem.TenantID, gente)
	itens := make([]ItemOperacao, len(ts))
	for i, t := range ts {
		itens[i] = ItemOperacao{Nome: t.Descricao, Cliente: t.ClienteNome, Motivos: []string{motivoDaConcluida(t, nomes)},
			Quando: t.ConcluidaEm.In(fusoSP).Format(formatoHora), Tempo: haQuanto(l.agora, t.ConcluidaEm), Link: "/tarefas?aberto=" + t.ID.String(),
			donos: t.Responsaveis, peso: -int(t.ConcluidaEm.Unix())} // a mais nova primeiro
	}
	return itens, err
}

func motivoDaConcluida(t tarefa.TarefaConcluida, nomes map[pgtype.UUID]string) string {
	if n := nomes[t.ConcluidaPor]; n != "" {
		return "concluída por " + n
	}
	var respondiam []string
	for _, id := range t.Responsaveis {
		respondiam = append(respondiam, nomes[id])
	}
	if len(respondiam) == 0 {
		return "concluída, sem registro de quem foi"
	}
	return "concluída, sem registro de quem foi; respondia por ela: " + strings.Join(respondiam, ", ")
}

func donosDaPasta(c controladoria.ClienteDaCarteira) []pgtype.UUID {
	var out []pgtype.UUID
	for _, r := range []*controladoria.Responsavel{c.Advogado, c.Estagiario} {
		if r != nil {
			out = append(out, idDe(r.ID))
		}
	}
	return out
}

// palavrasDoTermo deixa fora a partícula curta ("de", "da"), que casaria com qualquer nome; número curto fica.
func palavrasDoTermo(termo string) []string {
	return slices.DeleteFunc(tarefa.Palavras(termo), func(p string) bool {
		return len(p) < 3 && strings.Trim(p, "0123456789") != ""
	})
}

// casa diz se todas as palavras do termo estão nos textos, sem ligar para acento, caixa e ordem.
func casa(termo []string, textos ...string) bool {
	ps := tarefa.Palavras(strings.Join(textos, " "))
	return !slices.ContainsFunc(termo, func(p string) bool { return !slices.Contains(ps, p) })
}
