package processo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// Painel são os números da tela de processos (spec 042). Por advogado não entra: a movimentação não guarda a caixa.
type Painel struct {
	Chegaram    ContagemChegada   `json:"chegaram"`
	Leitura     ContagemLeitura   `json:"leitura"`
	Prazos      ContagemPrazos    `json:"prazos"`
	PorDia      []PontoDoDia      `json:"porDia"`
	PorTribunal []Fatia           `json:"porTribunal"`
	PorTipo     []FatiaDoTipo     `json:"porTipo"`
	Processos   ContagemProcessos `json:"processos"`
}

// ContagemChegada conta o que chegou hoje e nos últimos 7 dias, dentro do período.
type ContagemChegada struct {
	Hoje     int `json:"hoje"`
	SeteDias int `json:"seteDias"`
}

// ContagemLeitura separa o que já foi lido, o que espera alguém e o que ficou a conferir.
type ContagemLeitura struct {
	NaoLidas   int `json:"naoLidas"`
	AConferir  int `json:"aConferir"`
	Analisadas int `json:"analisadas"`
}

// ContagemPrazos é a fila de prazo em aberto. VencemHojeOuAmanha alimenta o cartão da aba de prazos.
type ContagemPrazos struct {
	Vencidos           int `json:"vencidos"`
	VencemHoje         int `json:"vencemHoje"`
	VencemHojeOuAmanha int `json:"vencemHojeOuAmanha"`
	VencemEm3          int `json:"vencemEm3"`
	Proximos7          int `json:"proximos7"`
	Abertos            int `json:"abertos"`
}

// ContagemProcessos não segue o período, menos Protocoladas: parado é a regra da spec 026; EmProducao conta peça em
// rascunho ligada a movimentação (spec 034); Protocoladas, as peças protocoladas no período (decisão de 05/11, 034).
type ContagemProcessos struct {
	Parados      int `json:"parados"`
	EmAndamento  int `json:"emAndamento"`
	EmProducao   int `json:"emProducao"`
	Protocoladas int `json:"protocoladas"`
}

// PontoDoDia é um dia do gráfico de área.
type PontoDoDia struct {
	Dia   string `json:"dia"`
	Total int    `json:"total"`
}

// Fatia é uma fatia do gráfico de tribunal.
type Fatia struct {
	Tribunal string `json:"tribunal"`
	Total    int    `json:"total"`
}

// FatiaDoTipo agrupa pelo tipo da leitura; vazio significa a conferir.
type FatiaDoTipo struct {
	Tipo  string `json:"tipo"`
	Total int    `json:"total"`
}

type recorte struct {
	hoje, de, ate pgtype.Date
	tenant        pgtype.UUID
}

// Producao são as contagens que o painel pede à produção jurídica.
type Producao struct {
	EmProducao, Protocoladas int
}

// ContadorDeProducao conta as peças do escritório (em produção e protocoladas entre de e ate). Vem do módulo producao
// (dono da tabela), que já importa processo; por isso entra por injeção e não por import (decisão 003).
type ContadorDeProducao func(ctx context.Context, tenant pgtype.UUID, de, ate pgtype.Date) (Producao, error)

// LerPainel soma o painel do escritório. periodo vazio vale 30 dias, o padrão da tela.
func LerPainel(ctx context.Context, b Banco, contar ContadorDeProducao, tenant pgtype.UUID, periodo string,
	agora time.Time) (Painel, error) {
	hoje := HojeSP(agora)
	de, ate, err := janelaDoPainel(periodo, hoje)
	if err != nil {
		return Painel{}, err
	}
	bruto, err := buscarPainel(ctx, db.New(b), recorte{hoje: diaPG(hoje), de: de, ate: ate, tenant: tenant})
	if err != nil {
		return Painel{}, err
	}
	if bruto.producao, err = contar(ctx, tenant, de, ate); err != nil {
		return Painel{}, fmt.Errorf("produção: %w", err)
	}
	return montarPainel(bruto), nil
}

func janelaDoPainel(periodo string, hoje time.Time) (pgtype.Date, pgtype.Date, error) {
	fim := diaPG(hoje)
	switch periodo {
	case "", "30":
		return diaPG(hoje.AddDate(0, 0, -29)), fim, nil
	case "hoje":
		return fim, fim, nil
	case "7":
		return diaPG(hoje.AddDate(0, 0, -6)), fim, nil
	case "tudo":
		return pgtype.Date{}, pgtype.Date{}, nil
	default:
		return pgtype.Date{}, pgtype.Date{}, errFiltroInvalido
	}
}

type brutoPainel struct {
	mov       db.SomarMovimentacoesDoPainelRow
	prazos    db.SomarPrazosDoPainelRow
	processos db.SomarProcessosDoPainelRow
	producao  Producao
	dias      []db.PainelPorDiaRow
	tribunais []db.PainelPorTribunalRow
	tipos     []db.PainelPorTipoRow
}

func buscarPainel(ctx context.Context, q *db.Queries, r recorte) (brutoPainel, error) {
	var b brutoPainel
	var err error
	mov := db.SomarMovimentacoesDoPainelParams{Hoje: r.hoje, TenantID: r.tenant, De: r.de, Ate: r.ate}
	if b.mov, err = q.SomarMovimentacoesDoPainel(ctx, mov); err != nil {
		return b, fmt.Errorf("somar movimentações: %w", err)
	}
	pz := db.SomarPrazosDoPainelParams{Hoje: r.hoje, TenantID: r.tenant}
	if b.prazos, err = q.SomarPrazosDoPainel(ctx, pz); err != nil {
		return b, fmt.Errorf("somar prazos: %w", err)
	}
	if b.processos, err = q.SomarProcessosDoPainel(ctx, db.SomarProcessosDoPainelParams{Hoje: r.hoje, TenantID: r.tenant}); err != nil {
		return b, fmt.Errorf("somar processos: %w", err)
	}
	comum := db.PainelPorDiaParams{TenantID: r.tenant, De: r.de, Ate: r.ate}
	if b.dias, err = q.PainelPorDia(ctx, comum); err != nil {
		return b, fmt.Errorf("por dia: %w", err)
	}
	if b.tribunais, err = q.PainelPorTribunal(ctx, db.PainelPorTribunalParams(comum)); err != nil {
		return b, fmt.Errorf("por tribunal: %w", err)
	}
	if b.tipos, err = q.PainelPorTipo(ctx, db.PainelPorTipoParams(comum)); err != nil {
		return b, fmt.Errorf("por tipo: %w", err)
	}
	return b, nil
}

func montarPainel(b brutoPainel) Painel {
	p := Painel{
		Chegaram: ContagemChegada{Hoje: int(b.mov.ChegaramHoje), SeteDias: int(b.mov.ChegaramSeteDias)},
		Leitura: ContagemLeitura{
			NaoLidas: int(b.mov.NaoLidas), AConferir: int(b.mov.AConferir), Analisadas: int(b.mov.Analisadas),
		},
		Prazos: ContagemPrazos{
			Vencidos: int(b.prazos.Vencidos), VencemHoje: int(b.prazos.VencemHoje),
			VencemHojeOuAmanha: int(b.prazos.VencemHojeOuAmanha), VencemEm3: int(b.prazos.VencemEm3),
			Proximos7: int(b.prazos.Proximos7), Abertos: int(b.prazos.Abertos),
		},
		PorDia:      make([]PontoDoDia, 0, len(b.dias)),
		PorTribunal: tribunaisDoPainel(b.tribunais),
		PorTipo:     make([]FatiaDoTipo, 0, len(b.tipos)),
		Processos: ContagemProcessos{Parados: int(b.processos.Parados), EmAndamento: int(b.processos.EmAndamento),
			EmProducao: b.producao.EmProducao, Protocoladas: b.producao.Protocoladas},
	}
	for _, d := range b.dias {
		p.PorDia = append(p.PorDia, PontoDoDia{Dia: d.Dia.Time.Format(time.DateOnly), Total: int(d.Total)})
	}
	for _, t := range b.tipos {
		p.PorTipo = append(p.PorTipo, FatiaDoTipo{Tipo: t.Tipo, Total: int(t.Total)})
	}
	return p
}

func tribunaisDoPainel(linhas []db.PainelPorTribunalRow) []Fatia {
	saida := make([]Fatia, 0, len(linhas))
	for _, l := range linhas {
		nome := Tribunal("0000000000000" + l.Segmento + "0000")
		if nome == "" {
			nome = "Não identificado"
		}
		saida = append(saida, Fatia{Tribunal: nome, Total: int(l.Total)})
	}
	return saida
}

func painelHTTP(pool Banco, contar ContadorDeProducao) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		p, err := LerPainel(r.Context(), pool, contar, tenant, r.URL.Query().Get("periodo"), time.Now())
		if errors.Is(err, errFiltroInvalido) {
			sessao.Problema(w, http.StatusBadRequest, "Período inválido: use hoje, 7, 30 ou tudo")
			return
		}
		if err != nil {
			falhar(w, r, "ler painel", err)
			return
		}
		responder(w, p)
	}
}
