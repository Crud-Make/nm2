package minutas

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// NatJus (spec 066-J): o e-NatJus do CNJ não tem API pública (só o formulário pje.jus.br/e-natjus/pesquisaPublica.php),
// então a busca é a pesquisa web da decisão 022 restrita aos domínios oficiais. O advogado escolhe o que vira fonte
// (POST .../documentos-minuta/texto com origem natjus).

// dominiosNatJus são os allowed_domains da busca: o e-NatJus mora no pje.jus.br e a página do programa no cnj.jus.br.
var dominiosNatJus = []string{"pje.jus.br", "cnj.jus.br"}

const (
	maxConsultaFonte = 200
	prazoNatJus      = 2 * time.Minute
	instrucoesNatJus = `Pesquise notas técnicas e pareceres do e-NatJus (CNJ) sobre o tema pedido: medicamento,
procedimento ou tecnologia em saúde. Para cada nota achada, diga em poucas linhas a tecnologia, a condição de saúde,
a conclusão (favorável ou não) e o número da nota, citando a página. Não invente nota que a busca não trouxe; se nada
for achado, diga isso.`
)

// ErrConsultaInvalida é a consulta vazia ou longa demais: vira 422.
var ErrConsultaInvalida = errors.New("minutas: consulta inválida")

// ResultadoFonte é uma página achada: vira fonte se o advogado escolher.
type ResultadoFonte struct {
	Titulo string `json:"titulo"`
	URL    string `json:"url"`
	Trecho string `json:"trecho"`
}

// BuscaNatJus é o resumo da IA e as páginas citadas.
type BuscaNatJus struct {
	Resumo     string           `json:"resumo"`
	Resultados []ResultadoFonte `json:"resultados"`
}

// BuscarNatJus pesquisa na web só nos domínios do CNJ, com a consulta tarjada; o custo (tokens e buscas) soma no gasto da IA do escritório.
func (m *Modulo) BuscarNatJus(ctx context.Context, q Quem, consulta string) (BuscaNatJus, error) {
	consulta = strings.TrimSpace(consulta)
	if consulta == "" || utf8.RuneCountInString(consulta) > maxConsultaFonte || temControle(consulta) {
		return BuscaNatJus{}, ErrConsultaInvalida
	}
	if m.teto.Estourado != nil && m.teto.Estourado(ctx, q.TenantID) {
		return BuscaNatJus{}, ErrIAFora{Motivo: motivoTetoConsenso}
	}
	anon := daPergunta(ctx, m.buscas.Nomes, q.TenantID, true, consulta)
	cctx, cancelar := context.WithTimeout(ctx, prazoNatJus)
	defer cancelar()
	r, err := m.modelo.Conversar(pesquisando(cctx, "e-NatJus", q.TenantID, q.UsuarioID), ia.Pedido{
		Modelo: ia.ModeloConversa, Esforco: ia.EsforcoBaixo, Estavel: instrucoesNatJus, MaxTokens: 4000,
		PesquisaWeb: true, DominiosWeb: dominiosNatJus,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "Tema: " + anon.tarjar(consulta)}},
	})
	if m.teto.Somar != nil {
		m.teto.Somar(context.WithoutCancel(ctx), q.TenantID, r.Uso.CustoCentavos)
	}
	if err != nil || r.BuscaFalhou && len(r.Citacoes) == 0 {
		slog.WarnContext(ctx, "minutas: busca natjus", "tenant_id", q.TenantID.String(), "erro", err)
		return BuscaNatJus{}, ErrIAFora{Motivo: "a busca no e-NatJus está fora do ar; siga sem ela ou tente de novo"}
	}
	b := BuscaNatJus{Resumo: anon.devolver(r.Texto), Resultados: []ResultadoFonte{}}
	vistos := map[string]bool{}
	for _, c := range r.Citacoes {
		if vistos[c.URL] {
			continue
		}
		vistos[c.URL] = true
		b.Resultados = append(b.Resultados, ResultadoFonte{Titulo: c.Titulo, URL: c.URL, Trecho: c.Trecho})
	}
	return b, nil
}

// buscarNatJusHTTP é o GET /v1/natjus/busca?q=.
func (m *Modulo) buscarNatJusHTTP(w http.ResponseWriter, r *http.Request) {
	res, err := m.BuscarNatJus(r.Context(), quemDe(r), r.URL.Query().Get("q"))
	responderBusca(w, r, res, err)
}

// responderBusca fecha as buscas de fonte pública: 422 da consulta, 503 da fonte fora do ar (a minuta segue sem ela).
func responderBusca(w http.ResponseWriter, r *http.Request, res any, err error) {
	var fora ErrIAFora
	switch {
	case errors.Is(err, ErrConsultaInvalida):
		sessao.Problema(w, http.StatusUnprocessableEntity, "consulta invalida")
	case errors.As(err, &fora):
		problemaComDetalhe(w, http.StatusServiceUnavailable, "fonte indisponivel", fora.Motivo)
	case err != nil:
		responderErro(w, r, "buscar fonte publica", err)
	default:
		responder(w, http.StatusOK, res)
	}
}
