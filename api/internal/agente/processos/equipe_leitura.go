package processos

import (
	"context"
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
	naoAchou       = "Não achei processo com esse número ou parte contrária."
	maisDeUm       = "Mais de um processo casa com isso; pergunte qual, pelo número: "
	falhaDeLeitura = "Não consegui ler os processos agora."
	andamentos     = 5
)

// item é o processo como o modelo o recebe, com o link da tela.
type item struct {
	Numero         string `json:"numero"`
	Cliente        string `json:"cliente,omitempty"`
	ParteContraria string `json:"parteContraria,omitempty"`
	Area           string `json:"area,omitempty"`
	Situacao       string `json:"situacao"`
	DiasParado     int    `json:"diasParado"`
	ProximoPrazo   string `json:"proximoPrazo,omitempty"`
	Link           string `json:"link"`
}

func novoItem(p processo.Processo) item {
	i := item{Numero: processo.FormatarCNJ(p.NumeroCNJ), ParteContraria: p.ParteContraria, Area: p.Area,
		Situacao: p.Situacao, DiasParado: p.DiasParado, ProximoPrazo: data(p.ProximoPrazo), Link: "/processos?aberto=" + p.ID.String()}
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
		return equipe.Recusar(ctx, ch.Nome, v.p.Quem.TenantID, "Entrada inválida: busca é o número ou a parte contrária.")
	}
	pg, err := processo.ListarProcessos(ctx, v.e.pool, v.p.Quem.TenantID, processo.Filtro{Busca: strings.TrimSpace(e.Busca)})
	return equipe.Devolver(ctx, ch.Nome, v.p.Quem.TenantID, map[string]any{"processos": itens(pg.Itens)}, err, falhaDeLeitura)
}

func (v *vez) parados(ctx context.Context) ia.Resultado {
	pg, err := processo.ListarProcessos(ctx, v.e.pool, v.p.Quem.TenantID, processo.Filtro{Situacao: processo.Ativo, SoParados: true})
	return equipe.Devolver(ctx, ListarParados.Nome, v.p.Quem.TenantID, map[string]any{"processos": itens(pg.Itens)}, err, falhaDeLeitura)
}

func (v *vez) prazos(ctx context.Context) ia.Resultado {
	ps, err := processo.ListarPrazosEmAberto(ctx, v.e.pool, v.p.Quem.TenantID)
	type linha struct {
		processo.PrazoEmAberto
		Link string `json:"link"`
	}
	ls := make([]linha, len(ps))
	for i, p := range ps {
		ls[i] = linha{p, "/processos?aberto=" + p.ProcessoID.String()}
	}
	return equipe.Devolver(ctx, LerPrazosEmAberto.Nome, v.p.Quem.TenantID, map[string]any{"prazos": ls}, err, falhaDeLeitura)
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
		return equipe.Recusar(ctx, ch.Nome, v.p.Quem.TenantID, "Entrada inválida: processo é o número ou a parte contrária.")
	}
	f, recusa, err := v.resolver(ctx, e.Processo)
	if recusa != "" {
		return equipe.Recusar(ctx, ch.Nome, v.p.Quem.TenantID, recusa)
	}
	type andamento struct {
		Data   string `json:"data"`
		Tipo   string `json:"tipo,omitempty"`
		Resumo string `json:"resumo,omitempty"`
	}
	type prazo struct {
		ID         string `json:"id"`
		DataLimite string `json:"dataLimite"`
	}
	out := struct {
		item
		Andamentos []andamento `json:"andamentos"`
		Prazos     []prazo     `json:"prazosEmAberto"`
	}{item: novoItem(f.Processo)}
	for i, m := range f.LinhaDoTempo {
		if i < andamentos {
			a := andamento{Data: data(m.DataMovimento)}
			if m.Leitura != nil {
				a.Tipo, a.Resumo = m.Leitura.Tipo, m.Leitura.ResumoEquipe
			}
			out.Andamentos = append(out.Andamentos, a)
		}
		if p := m.Prazo; p != nil && p.CumpridoEm.IsZero() {
			out.Prazos = append(out.Prazos, prazo{p.ID.String(), data(p.DataLimite)})
		}
	}
	return equipe.Devolver(ctx, ch.Nome, v.p.Quem.TenantID, out, err, falhaDeLeitura)
}

// resolver acha o único processo do tenant que casa com o texto; recusa não vazia vai ao modelo como está.
func (v *vez) resolver(ctx context.Context, texto string) (processo.Ficha, string, error) {
	return AcharProcesso(ctx, v.e.pool, v.p.Quem.TenantID, texto)
}

// AcharProcesso é o resolver para quem não é o Processos (a proposta de acompanhamento, spec 111).
func AcharProcesso(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, texto string) (processo.Ficha, string, error) {
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return processo.Ficha{}, "Diga o número ou a parte contrária do processo.", nil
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
			ns[i] = processo.FormatarCNJ(p.NumeroCNJ)
		}
		return processo.Ficha{}, maisDeUm + strings.Join(ns, ", ") + ".", nil
	}
	f, err := processo.VerFicha(ctx, pool, tenant, pg.Itens[0].ID)
	return f, "", err
}

func itens(ps []processo.Processo) []item {
	is := make([]item, len(ps))
	for i, p := range ps {
		is[i] = novoItem(p)
	}
	return is
}
