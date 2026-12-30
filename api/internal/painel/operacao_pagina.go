package painel

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/segredo"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/periodo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// recorte é o pedaço que a pessoa pediu: os dias, a parte e a posição do primeiro item (spec 116).
type recorte struct {
	periodo   periodo.Dias
	parte     string // como chaveDaParte; vazio = todas
	aPartirDe int
	partes    []string // as que a leitura tem, também as que não foram pedidas
}

// lerRecorte recusa, antes de ler, o período e a posição que não dá para atender.
func lerRecorte(l *leituraDaOperacao, p PedidoDaOperacao) error {
	dias, recusa := periodo.Ler(p.De, p.Ate)
	switch {
	case recusa != "":
		return RecusaDaOperacao(recusa)
	case !dias.Vazio() && p.Assunto != OperacaoPrazos && p.Assunto != OperacaoAudiencias:
		return RecusaDaOperacao("de e ate só valem nos assuntos prazos e audiencias; o que vence ou está na agenda num período é o assunto prazos.")
	case p.APartirDe < 0:
		return RecusaDaOperacao("aPartirDe é a posição do primeiro item, a partir de 1.")
	}
	l.recorte = recorte{periodo: dias, parte: chaveDaParte(p.Parte), aPartirDe: p.APartirDe}
	return nil
}

// chaveDaParte compara o nome da parte sem acento, caixa nem pontuação.
func chaveDaParte(nome string) string { return strings.Join(tarefa.Palavras(nome), " ") }

// limiteDaParte anota o nome da parte e diz se ela sai; pedida sozinha, vai até o limite de uma parte só.
func limiteDaParte(l *leituraDaOperacao, nome string, limite int) (int, bool) {
	if !slices.Contains(l.partes, nome) {
		l.partes = append(l.partes, nome)
	}
	if l.parte == "" {
		return limite, true
	}
	return maxItensOperacao, ehAParte(l.parte, chaveDaParte(nome))
}

// ehAParte aceita também o nome encurtado: "pendências" é "pendências das pastas".
func ehAParte(pedida, nome string) bool {
	ps := strings.Fields(nome)
	return !slices.ContainsFunc(strings.Fields(pedida), func(p string) bool { return !slices.Contains(ps, p) })
}

// juntar filtra pelo termo e pela pessoa, ordena, conta tudo e só depois corta; fontes são as leituras de que a parte depende.
func (l *leituraDaOperacao) juntar(nome, regra string, itens []ItemOperacao, limite int, fontes ...string) {
	limite, sai := limiteDaParte(l, nome, limite)
	if !sai {
		return
	}
	p := ParteDaOperacao{Nome: nome, Regra: regra, Itens: []ItemOperacao{},
		Incompleta: slices.ContainsFunc(fontes, func(f string) bool { return slices.Contains(l.out.NaoResponderam, f) })}
	motivos, pessoas := separarDaVisao(l, &p, itens)
	slices.SortStableFunc(p.Itens, naOrdem)
	slices.SortStableFunc(p.SemDono, naOrdem)
	p.SemResponsavel = len(p.SemDono)
	p.Total, p.PorMotivo = len(p.Itens), totais(motivos)
	if !l.pessoa.Valid {
		p.PorPessoa = totais(pessoas)
	}
	p.antes = min(max(l.aPartirDe-1, 0), p.Total)
	p.Itens = p.Itens[p.antes:]
	p = p.Cortar(limite)
	semSenha(p.Itens)
	semSenha(p.SemDono)
	l.out.Partes = append(l.out.Partes, p)
}

// separarDaVisao põe em p o que passa pelo termo e pela pessoa, e à parte o que não é de ninguém, e conta os motivos e as pessoas.
func separarDaVisao(l *leituraDaOperacao, p *ParteDaOperacao, itens []ItemOperacao) (motivos, pessoas map[string]int) {
	motivos, pessoas = map[string]int{}, map[string]int{}
	for _, it := range itens {
		if !doTermo(l, it) {
			continue
		}
		it.donos = separarQuemSaiu(l, it.Link, it.donos)
		it.Responsavel = l.nomesDe(it.donos)
		semDono := len(it.donos) == 0 && !l.semDonos
		if l.soSemDono && !semDono || l.pessoa.Valid && !slices.Contains(it.donos, l.pessoa) {
			switch {
			case semDono:
				p.SemDono = append(p.SemDono, it)
			case l.admin(): // de colega, só a direção sabe
				p.DeOutros++
			}
			continue
		}
		for _, t := range it.tipos {
			motivos[t]++
		}
		for _, n := range l.nomesOuNinguem(it.donos) {
			pessoas[n]++
		}
		p.Itens, l.achados = append(p.Itens, it), append(l.achados, clienteDoItem(l, it))
	}
	return motivos, pessoas
}

// semSenha mascara o que alguém escreveu à mão no título ou no motivo; o corte vem depois, para não partir a senha.
func semSenha(itens []ItemOperacao) {
	for i := range itens {
		itens[i].Nome = cortarNome(segredo.Trocar(itens[i].Nome))
		for j, m := range itens[i].Motivos {
			itens[i].Motivos[j] = segredo.Trocar(m)
		}
	}
}

// naOrdem fecha no link, que é único: sem isso o empate trocaria de lugar entre uma página e outra.
func naOrdem(a, b ItemOperacao) int {
	return cmp.Or(cmp.Compare(a.peso, b.peso), a.ordem.Compare(b.ordem), cmp.Compare(a.Nome, b.Nome), cmp.Compare(a.Link, b.Link))
}

// Cortar fica com os n primeiros itens e acerta quantos faltam e a posição do que vem depois deles.
func (p ParteDaOperacao) Cortar(n int) ParteDaOperacao {
	p.Itens, p.SemDono = p.Itens[:min(len(p.Itens), n)], p.SemDono[:min(len(p.SemDono), n, maxSemDono)]
	ditos := p.antes + len(p.Itens)
	if p.ForaDaLista, p.ContinuaEm = p.Total-ditos, 0; p.ForaDaLista > 0 {
		p.ContinuaEm = ditos + 1
	}
	return p
}

// clienteDeTudo é o cliente de todos os itens; um de outro cliente, ou sem ele, já faz a leitura não ser de ninguém.
func clienteDeTudo(l *leituraDaOperacao) (cliente pgtype.UUID) {
	lidos := 0
	for _, p := range l.out.Partes {
		for _, it := range p.Itens {
			dele := clienteDoItem(l, it)
			if lidos++; lidos == 1 {
				cliente = dele
			} else if dele != cliente {
				return pgtype.UUID{}
			}
		}
	}
	return cliente
}

// clienteDoItem é, no processo, o da pasta dele; sem pasta, ou com audiência de outro cliente, o processo não é de ninguém.
func clienteDoItem(l *leituraDaOperacao, it ItemOperacao) pgtype.UUID {
	if !strings.HasPrefix(it.Link, linkDoProcesso("")) {
		return it.cliente
	}
	dele := l.clientes[it.Link]
	if it.cliente != (pgtype.UUID{}) && it.cliente != dele {
		return pgtype.UUID{}
	}
	return dele
}

func totais(m map[string]int) []TotalPorNome {
	out := make([]TotalPorNome, 0, len(m))
	for n, t := range m {
		out = append(out, TotalPorNome{n, t})
	}
	slices.SortFunc(out, func(a, b TotalPorNome) int { return cmp.Or(cmp.Compare(b.Total, a.Total), cmp.Compare(a.Nome, b.Nome)) })
	return out
}

// conferirPagina recusa, depois de ler, a parte que não existe e a posição que não diz em qual das partes vale.
func conferirPagina(l *leituraDaOperacao) error {
	nomes := strings.Join(l.partes, ", ")
	switch {
	case l.aPartirDe > 1 && len(l.out.Partes) > 1:
		return RecusaDaOperacao("aPartirDe vale para uma parte só; mande também parte, que é uma destas: " + nomes + ".")
	case l.parte != "" && len(l.out.Partes) == 0 && len(l.out.NaoResponderam) == 0:
		recusa := "Este pedido não tem essa parte; parte é uma destas: " + nomes + ". O que está sem responsável é pessoa ninguém."
		if l.pessoa.Valid && deColega(l) {
			recusa += " As tarefas e a agenda dos colegas só a administração vê."
		}
		return RecusaDaOperacao(recusa)
	}
	return nil
}

// dizerVazio troca o vazio do assunto quando algo apareceu ou não respondeu, e quando só se olhou um termo ou uma parte.
func dizerVazio(ctx context.Context, l *leituraDaOperacao, termo string) {
	achou := slices.ContainsFunc(l.out.Partes, func(p ParteDaOperacao) bool { return p.Total+p.SemResponsavel+p.DeOutros > 0 })
	dizerQuemSaiu(ctx, l)
	switch {
	case achou || len(l.out.NaoResponderam) > 0:
		l.out.Vazio = ""
		dizerHomonimos(ctx, l, palavrasDoTermo(termo))
	case len(l.termo) > 0:
		l.out.Vazio = nadaDoTermoNoAssunto + nomeParecido(ctx, l, termo)
		if l.out.PastaArquivada != "" {
			l.out.Vazio = soArquivada
		}
		dizerSoltas(ctx, l, termo)
	case l.parte != "":
		l.out.Vazio = "Nada nesta parte; as outras não foram pedidas."
	}
}

// dizerHomonimos avisa que o nome procurado serve a mais de um cliente do resultado, com o que separa um do outro: sem isso o total soma
// todos calado (spec 116, item 33). Número de processo e título de tarefa não estão no nome do cliente e não disparam.
func dizerHomonimos(ctx context.Context, l *leituraDaOperacao, procurado []string) {
	if len(procurado) == 0 || !slices.ContainsFunc(l.achados, func(c pgtype.UUID) bool { return c != l.achados[0] }) {
		return
	}
	l.tentar(ctx, "clientes com o mesmo nome", func(ctx context.Context) error {
		nomes, err := controladoria.NomesDeClientes(ctx, l.Banco, l.quem.TenantID, l.achados)
		maps.DeleteFunc(nomes, func(_ pgtype.UUID, n string) bool { return !casa(procurado, n) })
		if err != nil || len(nomes) < 2 {
			return err
		}
		ativas, err := controladoria.Listar(ctx, l.Banco, l.quem.TenantID, controladoria.Filtros{Pagina: 1, PorPagina: math.MaxInt32})
		if err != nil {
			return err
		}
		l.out.Visao = strings.TrimSuffix(l.out.Visao, ".") + fmt.Sprintf(". %d clientes têm esse nome e o total soma todos: %s. Separe um do outro e pergunte qual é", len(nomes), quaisClientes(l, nomes, ativas.Itens))
		marcarIguais(l, nomes)
		return nil
	})
}

// quaisClientes diz os primeiros por nome, com o que os separa, e quantos faltam.
func quaisClientes(l *leituraDaOperacao, nomes map[pgtype.UUID]string, ativas []controladoria.ClienteDaCarteira) string {
	quais := make([]string, 0, len(nomes))
	for id, n := range nomes {
		link := linkDaPasta + id.String()
		separa := "arquivada, " + link
		if i := slices.IndexFunc(ativas, func(c controladoria.ClienteDaCarteira) bool { return linkDaPasta+c.ID == link }); i >= 0 {
			separa = oQueSepara(l, ativas[i])
		}
		quais = append(quais, n+" ("+separa+")")
	}
	slices.Sort(quais)
	mais := ""
	if n := len(quais) - maxClientesNoAviso; n > 0 {
		quais, mais = quais[:maxClientesNoAviso], " e mais "+strconv.Itoa(n)
	}
	return strings.Join(quais, "; ") + mais
}
