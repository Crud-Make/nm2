package processos

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/calculo"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

const (
	naoAchou = "A busca não achou processo com esse número, nome de cliente ou parte contrária. Toda palavra dela precisa estar " +
		"no nome: se foi outra junto (o assunto, a peça), procure de novo só com o nome. Isso não prova que ele não existe: pode estar sem cliente ligado ou com o nome escrito de outro jeito. Diga que não achou e peça o número ou " +
		"outro nome; não afirme que não há processo."
	maisDeUm       = "Mais de um processo casa com isso; mostre estes e pergunte qual: "
	falhaDeLeitura = "Não consegui ler os processos agora."
	// origemProcessos: nome de cliente, parte contrária e resumo de movimentação são texto de gente e de tribunal.
	origemProcessos = "processos do escritório"
	andamentos      = 5
	maxParados      = 30
)

// lista são os processos achados; as contagens vêm antes porque a voz corta o fim.
type lista struct {
	Total     int    `json:"total,omitempty"`
	TemMais   bool   `json:"temMais,omitempty"`
	Aviso     string `json:"aviso,omitempty"`
	Processos []item `json:"processos"`
}

// item é o processo como o modelo o recebe, com o link da tela.
type item struct {
	Numero         string `json:"numero"`
	Cliente        string `json:"cliente,omitempty"`
	ParteContraria string `json:"parteContraria,omitempty"`
	Area           string `json:"area,omitempty"`
	Situacao       string `json:"situacao"`
	DiasParado     int    `json:"diasParado"`
	ProximoPrazo   string `json:"prazoEmAbertoMaisAntigo,omitempty"` // pode já ter vencido
	Link           string `json:"link"`
	id             pgtype.UUID
}

// AlvoDaConsulta diz ao registro qual processo foi lido (spec 116, item 13).
func (i item) AlvoDaConsulta() (tipo, id string) { return equipe.AlvoProcesso, i.id.String() }

// AlvoDaConsulta é o do processo, quando só um foi achado.
func (l lista) AlvoDaConsulta() (tipo, id string) {
	if len(l.Processos) != 1 || l.TemMais {
		return "", ""
	}
	return l.Processos[0].AlvoDaConsulta()
}

func novoItem(p processo.Processo) item {
	i := item{Numero: processo.FormatarCNJ(p.NumeroCNJ), ParteContraria: p.ParteContraria, Area: p.Area,
		Situacao: p.Situacao, DiasParado: p.DiasParado, ProximoPrazo: data(p.ProximoPrazo), Link: "/processos?aberto=" + p.ID.String(), id: p.ID}
	if p.Cliente != nil {
		i.Cliente = p.Cliente.Nome
	}
	return i
}

func data(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("02/01/2006")
}

func (v *vez) buscar(ctx context.Context, ch ia.Chamada) ia.Resultado {
	var e struct{ Busca string }
	if !ler(ch.Entrada, &e) || strings.TrimSpace(e.Busca) == "" {
		return equipe.Recusar(ctx, ch.Nome, v.p.Quem.TenantID, "Entrada inválida: busca é o número, o nome do cliente ou a parte contrária.")
	}
	pg, err := processo.ListarProcessos(ctx, v.e.pool, v.p.Quem.TenantID, processo.Filtro{Busca: strings.TrimSpace(e.Busca)})
	out := lista{TemMais: pg.Proximo != "", Processos: itens(pg.Itens)}
	if len(pg.Itens) == 0 && err == nil {
		if r, achou := verSemProcesso(ctx, v, ch.Nome, e.Busca); achou {
			return r
		}
	}
	if len(pg.Itens) == 0 { // só a orientação do sistema, que dentro do delimitador não valeria
		out.Aviso = naoAchou
		return equipe.Devolver(ctx, ch.Nome, v.p.Quem.TenantID, out, err, falhaDeLeitura)
	}
	return equipe.DevolverConteudo(ctx, ch.Nome, v.p.Quem.TenantID, origemProcessos, out, err, falhaDeLeitura)
}

// parados lê todos antes de cortar: a página da tela vem na ordem do cadastro e deixaria de fora o mais parado.
func (v *vez) parados(ctx context.Context) ia.Resultado {
	ps, err := processo.ListarTodos(ctx, v.e.pool, v.p.Quem.TenantID, processo.Filtro{Situacao: processo.Ativo, SoParados: true})
	slices.SortStableFunc(ps, func(a, b processo.Processo) int { return cmp.Compare(b.DiasParado, a.DiasParado) })
	out := lista{Total: len(ps), TemMais: len(ps) > maxParados, Processos: itens(ps[:min(len(ps), maxParados)])}
	return equipe.DevolverConteudo(ctx, ListarParados.Nome, v.p.Quem.TenantID, origemProcessos, out, err, falhaDeLeitura)
}

// calcularPrazo conta o prazo com o calendário forense do sistema; o erro diz ao modelo o campo que falta.
func (v *vez) calcularPrazo(ctx context.Context, ch ia.Chamada) ia.Resultado {
	r, err := calculo.PrazoDoJSON(ch.Entrada)
	if err != nil {
		return equipe.Recusar(ctx, ch.Nome, v.p.Quem.TenantID, "Não calculei: "+err.Error()+".")
	}
	return equipe.Devolver(ctx, ch.Nome, v.p.Quem.TenantID, r, nil, "")
}

func (v *vez) ver(ctx context.Context, ch ia.Chamada) ia.Resultado {
	var e struct{ Processo string }
	if !ler(ch.Entrada, &e) {
		return equipe.Recusar(ctx, ch.Nome, v.p.Quem.TenantID, "Entrada inválida: processo é o número, o nome do cliente ou a parte contrária.")
	}
	f, recusa, err := v.resolver(ctx, e.Processo)
	if recusa != "" {
		return recusarProcesso(ctx, v, ch.Nome, e.Processo, recusa)
	}
	type andamento struct {
		Data string `json:"data"`
		oQueE
	}
	type prazo struct {
		ID         string `json:"id"`
		DataLimite string `json:"dataLimite"`
		oQueE
	}
	out := struct {
		item
		Responsaveis      []string    `json:"responsaveis"`
		TotalDeAndamentos int         `json:"totalDeAndamentos"`
		Andamentos        []andamento `json:"andamentos"`
		Prazos            []prazo     `json:"prazosEmAberto"`
	}{item: novoItem(f.Processo), TotalDeAndamentos: len(f.LinhaDoTempo)}
	if err == nil {
		out.Responsaveis, err = v.responsaveis(ctx, f.ID)
	}
	for i, m := range f.LinhaDoTempo {
		if i < andamentos {
			out.Andamentos = append(out.Andamentos, andamento{data(m.DataMovimento), lido(m)})
		}
		if p := m.Prazo; p != nil && p.CumpridoEm.IsZero() {
			out.Prazos = append(out.Prazos, prazo{p.ID.String(), data(p.DataLimite), lido(m)})
		}
	}
	return equipe.DevolverConteudo(ctx, ch.Nome, v.p.Quem.TenantID, origemProcessos, out, err, falhaDeLeitura)
}

// oQueE é o que a leitura diz da movimentação; vazio enquanto não foi lida.
type oQueE struct {
	Tipo   string `json:"tipo,omitempty"`
	Resumo string `json:"resumo,omitempty"`
}

func lido(m processo.Movimentacao) oQueE {
	if m.Leitura == nil {
		return oQueE{}
	}
	return oQueE{m.Leitura.Tipo, m.Leitura.ResumoEquipe}
}

// responsaveis são os nomes de quem responde pelo processo, pela regra do painel; nulo é ninguém definido.
func (v *vez) responsaveis(ctx context.Context, id pgtype.UUID) ([]string, error) {
	if v.e.nomes == nil {
		return nil, nil
	}
	donos, err := processo.Responsaveis(ctx, v.e.pool, v.p.Quem.TenantID)
	if err != nil {
		return nil, err
	}
	nomes, err := v.e.nomes(ctx, v.p.Quem.TenantID, donos[id])
	return slices.Sorted(maps.Values(nomes)), err
}

// resolver acha o único processo do tenant que casa com o texto; recusa não vazia vai ao modelo como está.
func (v *vez) resolver(ctx context.Context, texto string) (processo.Ficha, string, error) {
	return AcharProcesso(ctx, v.e.pool, v.p.Quem.TenantID, texto)
}

// AcharProcesso é o resolver para quem não é o Processos (a proposta de acompanhamento, spec 111).
func AcharProcesso(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, texto string) (processo.Ficha, string, error) {
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return processo.Ficha{}, "Diga o número, o nome do cliente ou a parte contrária do processo.", nil
	}
	pg, err := processo.ListarProcessos(ctx, pool, tenant, processo.Filtro{Busca: texto})
	switch {
	case err != nil:
		return processo.Ficha{}, "", err
	case len(pg.Itens) == 0:
		return processo.Ficha{}, naoAchou, nil
	case len(pg.Itens) > 1:
		ns := make([]string, len(pg.Itens))
		for i, p := range pg.Itens {
			ns[i] = comQuemE(p)
		}
		achados, _ := ia.Conteudo(origemProcessos, strings.Join(ns, "; "))
		return processo.Ficha{}, maisDeUm + achados, nil
	}
	f, err := processo.VerFicha(ctx, pool, tenant, pg.Itens[0].ID)
	return f, "", err
}

// comQuemE diz o número e as partes, para a pessoa escolher entre os que casaram.
func comQuemE(p processo.Processo) string {
	cliente := "sem cliente ligado"
	if p.Cliente != nil && p.Cliente.Nome != "" {
		cliente = "cliente " + umaLinha(p.Cliente.Nome)
	}
	if p.ParteContraria != "" {
		cliente += ", contra " + umaLinha(p.ParteContraria)
	}
	return processo.FormatarCNJ(p.NumeroCNJ) + " (" + cliente + ")"
}

func itens(ps []processo.Processo) []item {
	is := make([]item, len(ps))
	for i, p := range ps {
		is[i] = novoItem(p)
	}
	return is
}
