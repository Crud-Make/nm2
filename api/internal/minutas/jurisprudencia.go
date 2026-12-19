package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Limites da jurisprudência (spec 066-A), como no contrato.
const (
	maxTemaJuris     = 500
	maxJulgados      = 10
	maxEmentaJulgado = 2000
	maxCampoJulgado  = 120
	maxTokensJuris   = 8000
	instrucoesJuris  = `Você pesquisa jurisprudência brasileira para um advogado, só nos sites oficiais dos tribunais.
Regras:
- Use a busca na web; não invente julgado, número, data nem ementa. Só entra o que a página do tribunal mostrou.
- Responda só com um array JSON, sem texto antes ou depois, com até 10 itens no formato
  {"tribunal":"STJ","numero":"REsp 1.234.567/SP","data":"AAAA-MM-DD","ementa":"...","link":"https://..."}.
- data vazia quando a página não disser; link é a página do tribunal onde está o julgado.
- Nada achado: [].`
)

// tribunais são os sites onde a busca roda (allowed_domains; subdomínios entram): superiores, TRFs, TJs e TRTs.
var tribunais = func() []string {
	d := []string{"stf.jus.br", "stj.jus.br", "tst.jus.br", "tse.jus.br", "stm.jus.br"}
	for i := 1; i <= 6; i++ {
		d = append(d, fmt.Sprintf("trf%d.jus.br", i))
	}
	for _, uf := range strings.Fields("ac al am ap ba ce dft es go ma mg ms mt pa pb pe pi pr rj rn ro rr rs sc se sp to") {
		d = append(d, "tj"+uf+".jus.br")
	}
	for i := 1; i <= 24; i++ {
		d = append(d, fmt.Sprintf("trt%d.jus.br", i))
	}
	return d
}()

var (
	// ErrJurisSigilosa é a busca com documento sigiloso ou pedida como sigilosa (spec 019, item 15): vira 422.
	ErrJurisSigilosa = errors.New("minutas: processo sigiloso não vai para pesquisa externa")
	// ErrTetoIA é o gasto de IA do mês no teto (spec 023): vira 429.
	ErrTetoIA = errors.New("minutas: teto de gasto de ia")
)

// Julgado é o schema Julgado do contrato: um resultado da busca e, escolhido, uma fonte da minuta ("Veio de").
type Julgado struct {
	Tribunal string `json:"tribunal"`
	Numero   string `json:"numero"`
	Data     string `json:"data,omitempty"`
	Ementa   string `json:"ementa"`
	Link     string `json:"link"`
}

// Gasto liga a busca ao gasto de IA do escritório (spec 023), que é do módulo agente; quem liga é o cmd/nm.
type Gasto struct {
	Estourado func(ctx context.Context, tenant pgtype.UUID) bool
	Somar     func(ctx context.Context, tenant pgtype.UUID, centavos float64)
}

// BuscaJuris é o pedido de busca: o tema e, para barrar o sigilo, os documentos do caso e a marca de sigilosa.
type BuscaJuris struct {
	Tema         string
	DocumentoIDs []pgtype.UUID
	Sigilosa     bool
}

// BuscarJurisprudencia pesquisa nos sites dos tribunais e devolve os julgados que a IA extraiu; nada é gravado.
// O tema vai tarjado; dado pessoal que sobra é ErrDadoPessoalSobrou.
func (m *Modulo) BuscarJurisprudencia(ctx context.Context, q Quem, b BuscaJuris, g Gasto) ([]Julgado, error) {
	tema, err := m.temaParaBusca(ctx, q, b)
	if err != nil {
		return nil, err
	}
	if g.Estourado != nil && g.Estourado(ctx, q.TenantID) {
		return nil, ErrTetoIA
	}
	if m.modelo == nil {
		return nil, ErrIAFora{Motivo: "sem chave de ia"}
	}
	// Chamada externa fora de transação; o ia.Anthropic põe o prazo.
	r, err := m.modelo.Conversar(ctx, ia.Pedido{
		Modelo: ia.ModeloConversa, Estavel: instrucoesJuris, MaxTokens: maxTokensJuris,
		PesquisaWeb: true, DominiosWeb: tribunais,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "Tema: " + tema}},
	})
	if g.Somar != nil && r.Uso.CustoCentavos > 0 {
		g.Somar(ctx, q.TenantID, r.Uso.CustoCentavos)
	}
	if motivo, ok := motivoIA(err); ok {
		return nil, ErrIAFora{Motivo: string(motivo)}
	}
	if errors.Is(err, ia.ErrPesquisaWebDesligada) {
		return nil, ErrIAFora{Motivo: "A pesquisa web está desligada na conta do provedor de IA."}
	}
	if err != nil {
		return nil, fmt.Errorf("chamar modelo: %w", err)
	}
	achados := julgadosDaResposta(r.Texto)
	slog.InfoContext(ctx, "minutas: jurisprudência buscada", "tenant_id", q.TenantID.String(), "julgados", len(achados), "busca_falhou", r.BuscaFalhou)
	return achados, nil
}

// temaParaBusca barra o pedido fora do limite e o sigiloso (spec 019, item 15) e devolve o tema tarjado.
func (m *Modulo) temaParaBusca(ctx context.Context, q Quem, b BuscaJuris) (string, error) {
	if n := utf8.RuneCountInString(strings.TrimSpace(b.Tema)); n < 3 || utf8.RuneCountInString(b.Tema) > maxTemaJuris || len(b.DocumentoIDs) > maxDocumentos {
		return "", ErrPedidoInvalido
	}
	if b.Sigilosa {
		return "", ErrJurisSigilosa
	}
	if len(b.DocumentoIDs) > 0 {
		sig, err := db.New(m.pool).AlgumDocumentoSigiloso(ctx, db.AlgumDocumentoSigilosoParams{TenantID: q.TenantID, Ids: b.DocumentoIDs})
		if err != nil {
			return "", fmt.Errorf("conferir sigilo: %w", err)
		}
		if sig {
			return "", ErrJurisSigilosa
		}
	}
	return novoAnonimizadorSigiloso().tarjarGuardado(b.Tema, "o tema")
}

// julgadosDaResposta lê o array JSON da resposta e fica só com os julgados válidos de site de tribunal.
func julgadosDaResposta(texto string) []Julgado {
	saida := []Julgado{}
	i, f := strings.Index(texto, "["), strings.LastIndex(texto, "]")
	if i < 0 || f < i {
		return saida
	}
	var lidos []Julgado
	if json.Unmarshal([]byte(texto[i:f+1]), &lidos) != nil {
		return saida
	}
	for _, j := range lidos {
		j.Ementa = cortarRunas(strings.TrimSpace(j.Ementa), maxEmentaJulgado)
		if len(saida) < maxJulgados && julgadoValido(j) {
			saida = append(saida, j)
		}
	}
	return saida
}

// julgadosValidos confere a lista do pedido: até 10, campos no limite e link de site de tribunal.
func julgadosValidos(js []Julgado) bool {
	if len(js) > maxJulgados {
		return false
	}
	for _, j := range js {
		if !julgadoValido(j) {
			return false
		}
	}
	return true
}

func julgadoValido(j Julgado) bool {
	for _, c := range []string{j.Tribunal, j.Numero, j.Data} {
		if utf8.RuneCountInString(c) > maxCampoJulgado {
			return false
		}
	}
	e := utf8.RuneCountInString(j.Ementa)
	return j.Tribunal != "" && j.Numero != "" && e > 0 && e <= maxEmentaJulgado && len(j.Link) <= maxURLFonte && deTribunal(j.Link)
}

// deTribunal: https num dos sites da lista ou subdomínio dele.
func deTribunal(link string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	for _, d := range tribunais {
		if h == d || strings.HasSuffix(h, "."+d) {
			return true
		}
	}
	return false
}

// julgadosJSON é a lista gravada em minutas.julgados; sem julgado, nulo.
func julgadosJSON(js []Julgado) []byte {
	if len(js) == 0 {
		return nil
	}
	b, _ := json.Marshal(js) // só strings
	return b
}

// textoJulgados escreve os julgados escolhidos para o contexto; julgado é público e não passa pela tarja.
func textoJulgados(gravados []byte) string {
	var js []Julgado
	if len(gravados) == 0 || json.Unmarshal(gravados, &js) != nil {
		return ""
	}
	var b strings.Builder
	for _, j := range js {
		fmt.Fprintf(&b, "%s, %s (%s), %s: %s\n\n", j.Tribunal, j.Numero, j.Data, j.Link, j.Ementa)
	}
	return strings.TrimSpace(b.String())
}
