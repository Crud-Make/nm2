package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Tetos das fontes, como no schema FonteWeb e em Minuta.fontes.
const (
	maxFontes      = 50
	maxURLFonte    = 2048
	maxTituloFonte = 500
	maxTrechoFonte = 150
)

// FonteWeb é o schema FonteWeb do contrato: uma página citada na redação (decisão 022).
type FonteWeb struct {
	URL    string `json:"url"`
	Titulo string `json:"titulo"`
	Trecho string `json:"trecho,omitempty"`
}

// pesquisa junta o que a busca da redação deixou: as fontes sem url repetida e se ela deixou de rodar.
type pesquisa struct {
	fontes       []FonteWeb
	indisponivel bool
}

func (w *pesquisa) somar(citacoes []ia.Citacao) {
	for _, c := range citacoes {
		if len(w.fontes) >= maxFontes || c.URL == "" || len(c.URL) > maxURLFonte || w.tem(c.URL) {
			continue
		}
		w.fontes = append(w.fontes, FonteWeb{URL: c.URL, Titulo: cortarRunas(c.Titulo, maxTituloFonte), Trecho: cortarRunas(c.Trecho, maxTrechoFonte)})
	}
}

func (w *pesquisa) tem(url string) bool {
	for _, f := range w.fontes {
		if f.URL == url {
			return true
		}
	}
	return false
}

func cortarRunas(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// motivoCortada e motivoVazia: a minuta nunca conclui com o texto cortado ou sem texto.
const (
	motivoCortada = "A IA parou antes de terminar o texto; tente de novo ou peça um tamanho menor."
	motivoVazia   = "A IA não devolveu texto; tente de novo."
)

// regraBusca vai no sistema da etapa com pesquisa: o texto entra inteiro no documento.
const regraBusca = "\n- Não narre as buscas; escreva só o documento."

// respostaIncompleta: parada no teto de tokens ou texto vazio.
func respostaIncompleta(r ia.Resposta) (string, bool) {
	switch {
	case r.Parada == "max_tokens":
		return motivoCortada, true
	case strings.TrimSpace(r.Texto) == "":
		return motivoVazia, true
	}
	return "", false
}

// pesquisando diz ao registro da direção onde a pesquisa na internet foi pedida e por quem (spec 115, item 12b); pessoa inválida é
// o agente.
func pesquisando(ctx context.Context, onde string, tenant, pessoa pgtype.UUID) context.Context {
	return ia.ComOrigemWeb(ctx, ia.OrigemWeb{Origem: ia.OrigemMinutoNM, Onde: onde, TenantID: tenant, UsuarioID: pessoa})
}

// etapaWeb é a etapa de redação (ou do parecer) com a ferramenta web_search; sem pesquisa pedida, é a etapa comum.
// A conta com a busca desligada (400) refaz sem a ferramenta; o erro de uma busca (200) segue sem ela; os dois marcam
// a pesquisa como indisponível.
func (m *Modulo) etapaWeb(ctx context.Context, tenant, minutaID pgtype.UUID, uso *ia.Uso, p ia.Pedido, web *pesquisa) (string, error) {
	if web == nil {
		return m.etapa(ctx, tenant, minutaID, EtapaRedacao, uso, p)
	}
	p.PesquisaWeb, p.Estavel = true, p.Estavel+regraBusca
	r, err := m.etapaResposta(ctx, tenant, minutaID, EtapaRedacao, uso, p)
	if errors.Is(err, ia.ErrPesquisaWebDesligada) {
		web.indisponivel, p.PesquisaWeb = true, false
		r, err = m.etapaResposta(ctx, tenant, minutaID, EtapaRedacao, uso, p)
	}
	if err != nil {
		return "", err
	}
	web.indisponivel = web.indisponivel || r.BuscaFalhou
	web.somar(r.Citacoes)
	return r.Texto, nil
}

// gravarPesquisa grava as fontes e o aviso antes de concluir; falso = a minuta saiu de gerando (job repetido).
func gravarPesquisa(ctx context.Context, q *db.Queries, tenant, minutaID pgtype.UUID, web *pesquisa) (bool, error) {
	var fontes []byte
	if len(web.fontes) > 0 {
		var err error
		if fontes, err = json.Marshal(web.fontes); err != nil {
			return false, fmt.Errorf("codificar fontes: %w", err)
		}
	}
	n, err := q.GravarPesquisaWeb(ctx, db.GravarPesquisaWebParams{
		Fontes: fontes, PesquisaWebIndisponivel: web.indisponivel, TenantID: tenant, ID: minutaID,
	})
	if err != nil {
		return false, fmt.Errorf("gravar pesquisa web: %w", err)
	}
	return n > 0, nil
}

// legislacaoDe põe na Minuta da API os artigos, a pesquisa web e as fontes gravadas.
func legislacaoDe(m *Minuta, r db.Minuta) {
	m.PesquisaWeb, m.PesquisaWebIndisponivel = r.PesquisaWeb, r.PesquisaWebIndisponivel
	_ = json.Unmarshal(r.Artigos, &m.Artigos) // nulo ou fora do formato: sem artigos
	_ = json.Unmarshal(r.Fontes, &m.Fontes)   // idem
	_ = json.Unmarshal(r.Julgados, &m.Julgados)
}

// regraLegislacao vai com a seção dos artigos (spec 019, item 6): só eles contam como conferidos.
const regraLegislacao = "Legislação e jurisprudência escolhidas pelo advogado: cite como conferido só o texto que está aqui; " +
	"qualquer outra lei, artigo ou julgado que citar vai com [CONFERIR: tema]"

// textoLegislacao escreve os artigos lidos do acervo; lei é pública e não passa pela tarja.
func textoLegislacao(artigos []ArtigoLido) string {
	var b strings.Builder
	for _, a := range artigos {
		fmt.Fprintf(&b, "%s, %s: %s\n\n", a.Norma, a.Numero, a.Texto)
	}
	return strings.TrimSpace(b.String())
}

// legislacaoDa lê no acervo os artigos que a minuta escolheu; o que sumiu do acervo depois do pedido fica de fora.
func (m *Modulo) legislacaoDa(ctx context.Context, mi db.Minuta) (string, error) {
	juris := textoJulgados(mi.Julgados)
	var escolhidos []ArtigoEscolhido
	if len(mi.Artigos) == 0 || json.Unmarshal(mi.Artigos, &escolhidos) != nil || len(escolhidos) == 0 || m.lerArtigos == nil {
		return juris, nil
	}
	lidos, err := m.lerArtigos(ctx, escolhidos)
	if err != nil {
		return "", fmt.Errorf("ler legislação escolhida: %w", err)
	}
	return strings.TrimSpace(textoLegislacao(lidos) + "\n\n" + juris), nil
}
