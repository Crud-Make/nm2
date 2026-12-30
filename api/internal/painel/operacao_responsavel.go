package painel

import (
	"context"
	"math"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/nome"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// nadaComOTermo diz como procurar de novo: "processo da Maria" não acha a Maria, porque "processo" não está no nome.
const nadaComOTermo = "Nada encontrado: toda palavra do termo precisa estar no nome. Se foi outra junto, procure de novo só com o nome ou o número."

// parecido marca o termo da segunda tentativa: casa aceita também o nome que soa igual ou tem uma letra errada.
const parecido = "~"

// verResponsavel procura o termo na pasta, no processo e na tarefa aberta e diz quem responde por cada um. Só quando as três
// responderam e nada bate exatamente procura o nome parecido, e a visão diz qual foi usado.
func (l *leituraDaOperacao) verResponsavel(ctx context.Context, termo string) error {
	ps := palavrasDoTermo(termo)
	if len(ps) == 0 {
		return RecusaDaOperacao("Diga o nome do cliente, o número do processo ou o assunto da tarefa.")
	}
	l.out.Vazio = nadaComOTermo
	var achados []ItemOperacao
	procurar := func(parte, regra string, ler func(context.Context, []string) ([]ItemOperacao, error)) {
		l.tentar(ctx, parte, func(ctx context.Context) error {
			itens, err := ler(ctx, ps)
			if err == nil {
				achados = append(achados, itens...)
				l.juntar(parte, regra, itens, maxItensPorParte)
			}
			return err
		})
	}
	nasTres := func() {
		procurar("pastas", "advogado e estagiário da pasta não arquivada", l.pastasCom)
		procurar("processos", "responsável da caixa da última movimentação, advogado e estagiário da pasta do cliente", l.processosCom)
		procurar("tarefas abertas", "todos os responsáveis da tarefa não concluída", l.tarefasCom)
	}
	if nasTres(); len(achados) > 0 || len(l.out.NaoResponderam) > 0 {
		return nil
	}
	// a palavra vai como foi escrita, com o ç, que diz o som; a que o exato ignora continua de fora
	escritas := slices.DeleteFunc(strings.Fields(termo), func(p string) bool { return len(palavrasDoTermo(p)) == 0 })
	ps, l.out.Partes = []string{parecido + strings.Join(escritas, " ")}, []ParteDaOperacao{}
	if nasTres(); len(achados) > 0 {
		l.out.Visao += ". " + nome.Aviso(termo, nomesAchados(escritas, achados))
	}
	return nil
}

// nomesAchados são os nomes usados no lugar do termo: o do cliente inteiro, que separa dois parecidos; sem cliente, só as
// palavras que casaram no título.
func nomesAchados(escritas []string, itens []ItemOperacao) []string {
	procurado := nome.Ler(strings.Join(escritas, " "))
	var clientes, palavras []string
	for _, it := range itens {
		quem, pasta := strings.CutPrefix(it.Nome, "Pasta de ")
		if !pasta {
			quem = strings.TrimPrefix(it.Cliente, "parte contrária: ")
		}
		if _, ok := procurado.Em(quem); ok {
			clientes = append(clientes, quem)
		} else if a, ok := procurado.Em(it.Nome + " " + quem); ok {
			palavras = append(palavras, a.Escrito)
		}
	}
	if len(clientes) > 0 {
		return clientes
	}
	return palavras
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

// casa diz se todas as palavras do termo estão nos textos, sem ligar para acento, caixa e ordem; com a marca de parecido,
// nem para o jeito de escrever.
func casa(termo []string, textos ...string) bool {
	texto := strings.Join(textos, " ")
	if escrito, ok := strings.CutPrefix(strings.Join(termo, " "), parecido); ok {
		_, achou := nome.Ler(escrito).Em(texto)
		return achou
	}
	ps := tarefa.Palavras(texto)
	return !slices.ContainsFunc(termo, func(p string) bool { return !slices.Contains(ps, p) })
}
