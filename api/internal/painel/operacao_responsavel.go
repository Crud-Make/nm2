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
)

// nadaComOTermo diz como procurar de novo: "processo da Maria" não acha a Maria, porque "processo" não está no nome.
const nadaComOTermo = "Nada encontrado: toda palavra do termo precisa estar no nome. Se foi outra junto, procure de novo só com o nome ou o número."

// verResponsavel procura o termo na pasta, no processo e na tarefa aberta e diz quem responde por cada um.
func (l *leituraDaOperacao) verResponsavel(ctx context.Context, termo string) error {
	ps := palavrasDoTermo(termo)
	if len(ps) == 0 {
		return RecusaDaOperacao("Diga o nome do cliente, o número do processo ou o assunto da tarefa.")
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
