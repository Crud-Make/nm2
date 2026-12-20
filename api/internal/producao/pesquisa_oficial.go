package producao

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Limites do schema FonteWeb e da lista de fontes do contrato (spec 093, item 11).
const (
	maxFontes      = 20
	maxURLFonte    = 2048
	maxTituloFonte = 500
	maxTrechoFonte = 150
)

// FonteWeb é o schema FonteWeb do contrato: um site oficial que a busca na web leu.
type FonteWeb struct {
	URL    string `json:"url"`
	Titulo string `json:"titulo"`
	Trecho string `json:"trecho,omitempty"`
}

// consultaOficial é a resposta do modelo com as fontes oficiais; Uso soma as duas chamadas quando houve refazer.
type consultaOficial struct {
	Texto        string
	Parada       string
	Uso          ia.Uso
	Fontes       []FonteWeb
	Indisponivel bool
}

// comPesquisaOficial liga a busca na web restrita aos sites oficiais (spec 093, item 7).
func comPesquisaOficial(p ia.Pedido) ia.Pedido {
	p.PesquisaWeb, p.DominiosWeb = true, ia.DominiosOficiais
	return p
}

// conversarOficial chama o modelo; com a busca desligada na conta refaz uma vez sem ela, e busca que falhou sem
// nenhuma citação também marca a pesquisa como indisponível (spec 093, cenários de falha).
func conversarOficial(ctx context.Context, m ia.Modelo, onde string, p ia.Pedido) (consultaOficial, error) {
	r, err := m.Conversar(ctx, p)
	c := consultaOficial{Uso: r.Uso}
	if p.PesquisaWeb && errors.Is(err, ia.ErrPesquisaWebDesligada) {
		p.PesquisaWeb, p.DominiosWeb, c.Indisponivel = false, nil, true
		r, err = m.Conversar(ctx, p)
		c.Uso = somarUso(c.Uso, r.Uso)
	}
	c.Texto, c.Parada, c.Fontes = r.Texto, r.Parada, fontesOficiais(r.Citacoes)
	c.Indisponivel = c.Indisponivel || p.PesquisaWeb && r.BuscaFalhou && len(c.Fontes) == 0
	// Só contagens: nada da pergunta nem das páginas vai para o log.
	slog.InfoContext(ctx, "producao: pesquisa oficial", "onde", onde, "fontes", len(c.Fontes),
		"buscas_web", c.Uso.BuscasWeb, "indisponivel", c.Indisponivel, "ok", err == nil)
	return c, err
}

func somarUso(a, b ia.Uso) ia.Uso {
	a.Entrada += b.Entrada
	a.Saida += b.Saida
	a.CacheLida += b.CacheLida
	a.CacheEscrita += b.CacheEscrita
	a.BuscasWeb += b.BuscasWeb
	a.CustoCentavos += b.CustoCentavos
	return a
}

// fontesOficiais tira URL repetida mantendo a ordem do texto, até 20, nos tamanhos do contrato; nunca nula.
func fontesOficiais(cs []ia.Citacao) []FonteWeb {
	fontes := make([]FonteWeb, 0, min(len(cs), maxFontes))
	vistas := map[string]bool{}
	for _, c := range cs {
		url := strings.TrimSpace(c.URL)
		if url == "" || len(url) > maxURLFonte || vistas[url] || len(fontes) == maxFontes {
			continue
		}
		vistas[url] = true
		titulo := strings.TrimSpace(cortar(c.Titulo, maxTituloFonte))
		if titulo == "" {
			titulo = url
		}
		fontes = append(fontes, FonteWeb{URL: url, Titulo: titulo, Trecho: strings.TrimSpace(cortar(c.Trecho, maxTrechoFonte))})
	}
	return fontes
}
