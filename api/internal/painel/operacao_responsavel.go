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
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// nadaComOTermo diz como procurar de novo: "processo da Maria" não acha a Maria, porque "processo" não está no nome.
const nadaComOTermo = "Nada encontrado: toda palavra do termo precisa estar no nome. Se foi outra junto, procure de novo só com o nome ou o número."

// nadaDoTermoNoAssunto não deixa concluir que o escritório está sem pendência: só o que tem o termo foi olhado.
const nadaDoTermoNoAssunto = "Nada encontrado com esse termo neste assunto, o que não quer dizer que o escritório esteja sem pendência. Toda palavra " +
	"do termo precisa estar no cliente, no processo ou no título; se foi outra junto, procure de novo só com o nome ou o número."

// soArquivada é o vazio de quem só tem a pasta arquivada, que pastaArquivada diz.
const soArquivada = "Nada além da pasta arquivada, que está em pastaArquivada com quem respondia por ela."

const semTermo = RecusaDaOperacao("Diga o nome do cliente, o número do processo ou o assunto da tarefa.")

// filtrarPeloTermo vale para todo assunto menos o responsavel, em que cada leitura procura nos campos dela; sem termo, nada muda.
func filtrarPeloTermo(l *leituraDaOperacao, p PedidoDaOperacao) error {
	termo := strings.TrimSpace(p.Termo)
	if termo == "" || p.Assunto == OperacaoResponsavel {
		return nil
	}
	if strings.Trim(termo, "0123456789") == "" { // FormatarCNJ parte qualquer texto de 20 letras, e o nome não seria achado
		termo = processo.FormatarCNJ(termo)
	}
	if l.termo = palavrasDoTermo(termo); len(l.termo) == 0 {
		return semTermo
	}
	return nil
}

// nomeParecido diz qual pasta tem o nome quase igual ao do termo quando nenhuma o tem como foi escrito, ou que a que tem está arquivada. Não
// troca o nome sozinho: o cliente certo pode só não ter nada neste assunto.
func nomeParecido(ctx context.Context, l *leituraDaOperacao, termo string) (aviso string) {
	l.tentar(ctx, "nomes parecidos", func(ctx context.Context) error {
		ativas, err := controladoria.BuscarPasta(ctx, l.Banco, l.quem.TenantID, termo)
		if err != nil || len(controladoria.ComONome(ativas, termo)) > 0 {
			return err
		}
		arquivada, err := avisoDaArquivada(ctx, l, termo)
		if err != nil || arquivada != "" {
			l.out.PastaArquivada = arquivada
			return err
		}
		ps, err := controladoria.PastasParecidas(ctx, l.Banco, l.quem.TenantID, termo)
		if err != nil || len(ps) == 0 {
			return err
		}
		nomes := make([]string, len(ps))
		for i, p := range ps {
			nomes[i] = p.Nome
		}
		aviso = " " + nome.Aviso(termo, nomes) + " Diga isso à pessoa e procure de novo com o nome certo."
		return nil
	})
	return aviso
}

// doTermo diz se o item tem o termo; sem termo, todos têm. O título oculto da tarefa de espaço privado não conta como título.
func doTermo(l *leituraDaOperacao, it ItemOperacao) bool {
	return len(l.termo) == 0 || (it.Nome != tarefa.TituloOculto && casa(l.termo, it.Nome, it.Cliente, it.achar, l.pastas[it.Link]))
}

// lerPastas dá a doTermo o nome da pasta, por onde a tela também acha o processo, e a clienteDoItem de quem ele é.
func lerPastas(ctx context.Context, l *leituraDaOperacao) {
	l.tentar(ctx, "pastas dos processos", func(ctx context.Context) error {
		ps, clientes, err := processo.Pastas(ctx, l.Banco, l.quem.TenantID)
		l.pastas, l.clientes = make(map[string]string, len(ps)), make(map[string]pgtype.UUID, len(ps))
		for id, pasta := range ps {
			link := linkDoProcesso(id.String())
			l.pastas[link], l.clientes[link] = pasta, clientes[id]
		}
		return err
	})
}

// parecido marca o termo da segunda tentativa: casa aceita também o nome que soa igual ou tem uma letra errada.
const parecido = "~"

// verResponsavel procura o termo na pasta, no processo e na tarefa, aberta ou já concluída, e diz quem responde por cada um. Só
// quando tudo respondeu e nada bate exatamente procura o nome parecido, e a visão diz qual foi usado.
func (l *leituraDaOperacao) verResponsavel(ctx context.Context, termo string) error {
	ps := palavrasDoTermo(termo)
	if len(ps) == 0 {
		return semTermo
	}
	l.out.Vazio = nadaComOTermo
	lerPastas(ctx, l)
	achados := procurarEmTudo(ctx, l, ps)
	if !slices.ContainsFunc(achados, func(it ItemOperacao) bool { return strings.HasPrefix(it.Link, linkDaPasta) }) {
		dizerArquivada(ctx, l, termo)
	}
	if len(achados) > 0 || l.out.Vazio == soArquivada || len(l.out.NaoResponderam) > 0 {
		return nil // o nome exato existe, ou não dá para dizer que não
	}
	// a palavra vai como foi escrita, com o ç, que diz o som; a que o exato ignora continua de fora
	escritas := slices.DeleteFunc(strings.Fields(termo), func(p string) bool { return len(palavrasDoTermo(p)) == 0 })
	l.out.Partes = []ParteDaOperacao{}
	if achados = procurarEmTudo(ctx, l, []string{parecido + strings.Join(escritas, " ")}); len(achados) > 0 {
		l.out.Visao += ". " + nome.Aviso(termo, nomesAchados(escritas, achados))
	}
	return nil
}

// procurarEmTudo junta uma parte por leitura e devolve os itens de todas, também os que o corte esconde.
func procurarEmTudo(ctx context.Context, l *leituraDaOperacao, ps []string) (achados []ItemOperacao) {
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
	procurar("pastas", "advogado e estagiário da pasta não arquivada", l.pastasCom)
	procurar("processos", "responsável da caixa da última movimentação, advogado e estagiário da pasta do cliente", l.processosCom)
	procurar("tarefas abertas", "todos os responsáveis da tarefa não concluída", l.tarefasCom)
	procurar("tarefas concluídas", "tarefa marcada como concluída, a mais nova primeiro; o motivo diz quem concluiu ou, sem esse registro, quem respondia por ela",
		func(ctx context.Context, ps []string) ([]ItemOperacao, error) { return concluidasCom(ctx, l, ps) })
	return achados
}

// dizerArquivada põe na resposta a pasta arquivada com o termo, que as partes não mostram (spec 116, item 31).
func dizerArquivada(ctx context.Context, l *leituraDaOperacao, termo string) {
	l.tentar(ctx, "pastas arquivadas", func(ctx context.Context) error {
		aviso, err := avisoDaArquivada(ctx, l, termo)
		if aviso != "" {
			l.out.PastaArquivada, l.out.Vazio = aviso, soArquivada
		}
		return err
	})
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
				Link: linkDaPasta + c.ID, donos: donosDaPasta(c), cliente: idDe(c.ID)})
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
		if it.tipos = nil; casa(ps, it.Nome, p.NumeroCNJ, it.Cliente, p.ParteContraria, l.pastas[it.Link]) {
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
			Quando: t.ConcluidaEm.In(fusoSP).Format(formatoHora), Tempo: haQuanto(l.agora, t.ConcluidaEm), Link: linkDaTarefa + t.ID.String(),
			donos: t.Responsaveis, cliente: t.ClienteID, peso: -int(t.ConcluidaEm.Unix())} // a mais nova primeiro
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

// particulas são as do nome e as que ligam o título. A outra palavra curta é nome: sem o "Sá", "Maria Sá" traria todas as Marias.
var particulas = slices.Concat(nome.Particulas, []string{"a", "o", "x", "as", "os", "em", "na", "no", "ao", "vs"})

// palavrasDoTermo deixa fora as partículas.
func palavrasDoTermo(termo string) []string {
	return slices.DeleteFunc(tarefa.Palavras(termo), func(p string) bool { return slices.Contains(particulas, p) })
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
