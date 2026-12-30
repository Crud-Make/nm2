package painel

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa/docliente"
)

const (
	linkDaPasta        = "/controladoria/"
	maxClientesNoAviso = 5
)

// comoLerACarteira fecha a regra de cada parte: a lista vem cortada, então "quantos" se responde com o total.
const comoLerACarteira = "; quantos são é o total: a lista traz só os primeiros, com os sem responsável antes"

// verPendencias lê as pastas do escritório inteiro para todo papel, como a tela da Controladoria (spec 115, item 15).
func (l *leituraDaOperacao) verPendencias(ctx context.Context) {
	l.tentar(ctx, "pendências das pastas", func(ctx context.Context) error {
		ps, err := controladoria.PendenciasDasPastas(ctx, l.Banco, l.quem.TenantID, pgtype.UUID{})
		if err != nil {
			return err
		}
		itens := make([]ItemOperacao, len(ps))
		for i, p := range ps {
			itens[i] = operacaoDaPasta(itemDaPendencia(p), l.agora, p.AdvogadoID, p.EstagiarioID)
		}
		l.juntar("pendências das pastas", "pendência não resolvida de pasta não arquivada, da mais antiga para a mais nova", itens, maxItensOperacao)
		return nil
	})
}

// verDocumentos conta pastas, não documentos: cada pasta aparece uma vez, com o que falta nela.
func (l *leituraDaOperacao) verDocumentos(ctx context.Context) {
	l.tentar(ctx, leituraDocumentos, func(ctx context.Context) error {
		ds, err := controladoria.DocumentosFaltando(ctx, l.Banco, l.quem.TenantID, pgtype.UUID{})
		if err != nil {
			return err
		}
		itens := make([]ItemOperacao, len(ds))
		for i, d := range ds {
			itens[i] = operacaoDaPasta(itemDosDocumentos(d), l.agora, d.AdvogadoID, d.EstagiarioID)
		}
		l.juntar("pastas com documento faltando", "pasta não arquivada com item do barema pendente, contada uma vez, da falta mais antiga para a mais nova",
			itens, maxItensPorParte)
		return nil
	})
	verChecklists(ctx, l)
}

// verChecklists lê o que falta nos checklists das tarefas: no ClickUp é lá que fica o documento que falta (spec 116, item 21). A de
// colega aparece, como na tela /tarefas; a de cliente travado, só para a direção. É função pelo motivo de verCarteira.
func verChecklists(ctx context.Context, l *leituraDaOperacao) {
	l.tentar(ctx, leituraChecklists, func(ctx context.Context) (err error) {
		var travados []pgtype.UUID
		if !l.admin() {
			if travados, err = controladoria.ClientesTravados(ctx, l.Banco, l.quem.TenantID); err != nil {
				return err
			}
		}
		ts, err := docliente.TarefasComItens(ctx, l.Banco, l.quem, travados)
		if err != nil {
			return err
		}
		itens := make([]ItemOperacao, len(ts))
		for i, t := range ts {
			itens[i] = ItemOperacao{Nome: t.Titulo, Cliente: t.Cliente, Quando: "desde " + t.CriadaEm.In(fusoSP).Format(formatoDia),
				Tempo: haQuanto(l.agora, t.CriadaEm), Link: linkDaTarefa + t.ID.String(), donos: t.Responsaveis, ordem: t.CriadaEm, cliente: t.ClienteID}
			itens[i].Motivos, itens[i].achar = porFazer(t.Itens)
		}
		l.juntar("tarefas com item de checklist por fazer", "tarefa não concluída nem arquivada com item de checklist por fazer, contada uma vez, da mais "+
			"antiga para a mais nova; desde é a criação da tarefa; o motivo é o checklist e o que falta nele, que pode ser documento ou um passo do trabalho: só chame de "+
			"documento o que for um", itens, maxItensPorParte)
		return nil
	})
}

// porFazer diz, por checklist, os primeiros itens da tarefa e quantos ficaram sem dizer; achar tem todos.
func porFazer(is []docliente.ItemAberto) (motivos []string, achar string) {
	for i, it := range is {
		achar += it.Checklist + " " + it.DentroDe + " " + it.Texto + " "
		if i >= maxRotulos {
			continue
		}
		texto := cortarNome(it.Texto)
		if it.DentroDe != "" { // "RG" sozinho não diz que é o do cônjuge
			texto += " (" + cortarNome(it.DentroDe) + ")"
		}
		if i > 0 && it.Checklist == is[i-1].Checklist {
			motivos[len(motivos)-1] += ", " + texto
		} else {
			motivos = append(motivos, it.Checklist+": "+texto)
		}
	}
	if n := len(is) - maxRotulos; n > 0 {
		motivos = append(motivos, fmt.Sprintf("e mais %d por fazer", n))
	}
	return motivos, achar
}

func operacaoDaPasta(p ItemPendente, agora time.Time, donos ...pgtype.UUID) ItemOperacao {
	it := ItemOperacao{Nome: p.Titulo, Cliente: p.ClienteNome, Motivos: []string{p.Detalhe}, tipos: []string{p.Detalhe},
		Quando: "desde " + p.criado.In(fusoSP).Format(formatoDia), Tempo: haQuanto(agora, p.criado), Link: p.Destino, donos: donos, ordem: p.criado,
		achar: strings.Join(p.Faltando, " ")} // o título só diz os primeiros documentos
	if p.ClienteID != nil {
		it.cliente = *p.ClienteID
	}
	return it
}

// avisoDaArquivada diz que a pasta com o termo está arquivada e quem respondia por ela: as partes só mostram as ativas.
func avisoDaArquivada(ctx context.Context, l *leituraDaOperacao, termo string) (string, error) {
	ps, err := controladoria.BuscarPastaArquivada(ctx, l.Banco, l.quem.TenantID, termo)
	if ps = controladoria.ComONome(ps, termo); err != nil || len(ps) == 0 {
		return "", err
	}
	linhas := make([]string, min(len(ps), maxClientesNoAviso))
	for i := range linhas {
		quem := cmp.Or(strings.Join(papeis(ps[i].Advogado, ps[i].Estagiario), ", "), motivoSemResponsavel)
		linhas[i] = fmt.Sprintf("%s (%s, %s%s)", ps[i].Nome, quem, linkDaPasta, ps[i].ID)
	}
	comeco, mais := "Está arquivada a pasta de ", ""
	if len(ps) > 1 {
		comeco = fmt.Sprintf("São %d pastas arquivadas com o termo, de clientes diferentes: ", len(ps))
	}
	if len(ps) > len(linhas) {
		mais = " e outras"
	}
	return comeco + strings.Join(linhas, "; ") + mais +
		". Quem respondia por cada uma até arquivar está entre parênteses; o que foi feito está no histórico do cliente.", nil
}

// papeis diz quem é o advogado e quem é o estagiário, só os que a pasta tem.
func papeis(advogado, estagiario string) (out []string) {
	if advogado != "" {
		out = append(out, "advogado "+advogado)
	}
	if estagiario != "" {
		out = append(out, "estagiário "+estagiario)
	}
	return out
}

// verCarteira diz quantos e quais clientes, processos ativos e tarefas abertas há e com quem estão (spec 115, item 14d).
// É função, não método, porque leituraDaOperacao está no teto de métodos (skill arquitetura).
func verCarteira(ctx context.Context, l *leituraDaOperacao) {
	l.out.Vazio = "Nenhuma pasta nem processo ativo nesta visão."
	lerPastas(ctx, l)
	parte := func(nome, regra string, ler func(context.Context) ([]ItemOperacao, error), fontes ...string) {
		l.tentar(ctx, nome, func(ctx context.Context) error {
			itens, err := ler(ctx)
			if err == nil {
				l.juntar(nome, regra+comoLerACarteira, itens, maxItensPorParte, fontes...)
			}
			return err
		})
	}
	parte("clientes", "pasta não arquivada da Controladoria, também a concluída, com o advogado e o estagiário dela",
		func(ctx context.Context) ([]ItemOperacao, error) { return clientesDaCarteira(ctx, l) })
	donos := l.lerDonos(ctx)
	parte(leituraAtivos, "responde o responsável da caixa da última movimentação, o advogado e o estagiário da pasta do cliente",
		func(ctx context.Context) (itens []ItemOperacao, err error) {
			ps, err := processo.ListarTodos(ctx, l.Banco, l.quem.TenantID, processo.Filtro{Situacao: processo.Ativo})
			for _, p := range ps {
				itens = append(itens, naCarteira(l, itemDoProcesso(p, donos[p.ID], "", "")))
			}
			return itens, err
		}, leituraResponsaveis)
	l.semDonos = false // a tarefa traz os próprios responsáveis
	regra, sai := regraDasTarefas(l, "tarefa não concluída nem arquivada, contada uma vez mesmo com mais de um responsável")
	if !sai {
		return
	}
	l.out.Vazio = "Nenhuma pasta, processo ativo nem tarefa aberta nesta visão."
	parte("tarefas abertas", regra, func(ctx context.Context) ([]ItemOperacao, error) { return tarefasDaCarteira(ctx, l) })
}

// clientesDaCarteira são as pastas que a tela da Controladoria conta, com o papel de cada um na pasta.
func clientesDaCarteira(ctx context.Context, l *leituraDaOperacao) (itens []ItemOperacao, err error) {
	pg, err := controladoria.Listar(ctx, l.Banco, l.quem.TenantID, controladoria.Filtros{Pagina: 1, PorPagina: math.MaxInt32})
	for _, c := range pg.Itens {
		it := naCarteira(l, ItemOperacao{Nome: c.Nome, Link: linkDaPasta + c.ID, donos: donosDaPasta(c), cliente: idDe(c.ID)})
		papel := func(nome string, r *controladoria.Responsavel) {
			if r != nil && l.nomes[idDe(r.ID)] != "" {
				it.Motivos = append(it.Motivos, nome+" "+r.Nome)
			}
		}
		papel("advogado", c.Advogado)
		papel("estagiário", c.Estagiario)
		if c.Status == "concluido" { // entra no total, como na tela, e sai contada à parte
			it.Motivos, it.tipos = append(it.Motivos, "pasta concluída"), append(it.tipos, "pasta concluída")
		}
		itens = append(itens, it)
	}
	return itens, err
}

// tarefasDaCarteira lê todas as do admin, mesmo na visão de uma pessoa, para contar as que não são de ninguém.
func tarefasDaCarteira(ctx context.Context, l *leituraDaOperacao) (itens []ItemOperacao, err error) {
	ts, err := l.tarefas(ctx)
	for _, t := range ts {
		it := naCarteira(l, itemDaTarefa(t, l.agora, ""))
		if t.Prazo == nil {
			it.ordem = l.agora.AddDate(100, 0, 0) // sem prazo vem depois de todo prazo
		}
		itens = append(itens, it)
	}
	return itens, err
}

// naCarteira marca o item sem responsável ativo e o põe na frente; sem ler os responsáveis, não acusa falta.
func naCarteira(l *leituraDaOperacao, it ItemOperacao) ItemOperacao {
	tipo := "com responsável"
	it.peso = 1
	switch {
	case l.semDonos:
		tipo = "responsável não lido"
	case len(l.ativos(it.donos)) == 0:
		tipo, it.peso = motivoSemResponsavel, 0
	}
	it.Motivos, it.tipos = []string{tipo}, []string{tipo}
	return it
}

// oQueSepara segue o histórico do cliente: do travado, quem não é da administração só recebe o link.
func oQueSepara(l *leituraDaOperacao, c controladoria.ClienteDaCarteira) string {
	var out []string
	if final := c.FinalDoDocumento(); final != "" {
		out = append(out, "CPF ou CNPJ de final "+final)
	}
	if c.Advogado != nil && l.nomes[idDe(c.Advogado.ID)] != "" { // quem saiu do escritório não cuida de ninguém
		out = append(out, "advogado "+c.Advogado.Nome)
	}
	if !c.ProcessamentoAutorizado && !l.admin() {
		out = nil
	}
	return strings.Join(append(out, linkDaPasta+c.ID), ", ")
}

// marcarIguais põe a pasta no cliente do item quando dois têm o mesmo nome: só pelo nome não se sabe de qual é.
func marcarIguais(l *leituraDaOperacao, nomes map[pgtype.UUID]string) {
	iguais := map[string]int{}
	for _, n := range nomes {
		iguais[chaveDaParte(n)]++
	}
	for _, p := range l.out.Partes {
		for i, it := range p.Itens {
			id := clienteDoItem(l, it)
			if iguais[chaveDaParte(nomes[id])] > 1 && !strings.HasPrefix(it.Link, linkDaPasta) {
				p.Itens[i].Cliente = nomes[id] + " (" + linkDaPasta + id.String() + ")"
			}
		}
	}
}
