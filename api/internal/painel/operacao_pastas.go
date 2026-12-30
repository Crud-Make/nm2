package painel

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/processo"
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
			itens, maxItensOperacao)
		return nil
	})
}

func operacaoDaPasta(p ItemPendente, agora time.Time, donos ...pgtype.UUID) ItemOperacao {
	return ItemOperacao{Nome: p.Titulo, Cliente: p.ClienteNome, Motivos: []string{p.Detalhe}, tipos: []string{p.Detalhe},
		Quando: "desde " + p.criado.In(fusoSP).Format(formatoDia), Tempo: haQuanto(agora, p.criado), Link: p.Destino, donos: donos, ordem: p.criado,
		achar: strings.Join(p.Faltando, " ")} // o título só diz os primeiros documentos
}

// verCarteira diz quantos e quais clientes, processos ativos e tarefas abertas há e com quem estão (spec 115, item 14d).
// É função, não método, porque leituraDaOperacao está no teto de métodos (skill arquitetura).
func verCarteira(ctx context.Context, l *leituraDaOperacao) {
	l.out.Vazio = "Nenhuma pasta nem processo ativo nesta visão."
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
	regra := "tarefa não concluída nem arquivada, contada uma vez mesmo com mais de um responsável"
	if !l.admin() && l.pessoa != l.quem.UsuarioID {
		l.out.Visao += ", menos as tarefas dos colegas, que só a administração vê"
		if l.pessoa.Valid { // sairia só a tarefa que o colega divide com quem pergunta, como se fosse tudo
			return
		}
		regra = "só as de quem perguntou: " + regra
	}
	l.out.Vazio = "Nenhuma pasta, processo ativo nem tarefa aberta nesta visão."
	parte("tarefas abertas", regra, func(ctx context.Context) ([]ItemOperacao, error) { return tarefasDaCarteira(ctx, l) })
}

// clientesDaCarteira são as pastas que a tela da Controladoria conta, com o papel de cada um na pasta.
func clientesDaCarteira(ctx context.Context, l *leituraDaOperacao) (itens []ItemOperacao, err error) {
	pg, err := controladoria.Listar(ctx, l.Banco, l.quem.TenantID, controladoria.Filtros{Pagina: 1, PorPagina: math.MaxInt32})
	for _, c := range pg.Itens {
		it := naCarteira(l, ItemOperacao{Nome: c.Nome, Link: "/controladoria/" + c.ID, donos: donosDaPasta(c)})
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
	ts, err := l.tarefas(ctx, pgtype.UUID{})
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
