package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// maxArtigosPedido é o teto de artigos no contexto (contrato, POST /v1/minutas).
const maxArtigosPedido = 30

var (
	// ErrPesquisaWebNaoSeAplica é pesquisaWeb no chat ou no Molde (spec 056-C3): vira 422.
	ErrPesquisaWebNaoSeAplica = errors.New("minutas: pesquisa web não se aplica")
	// ErrArtigosNoMolde é artigos no Molde, que só troca dados do caso (spec 056-C3): vira 422.
	ErrArtigosNoMolde = errors.New("minutas: artigos não se aplicam ao Molde")
)

// ArtigoEscolhido é o schema ArtigoEscolhido do contrato: um artigo do acervo posto no contexto.
type ArtigoEscolhido struct {
	Norma  string `json:"norma"`
	Numero string `json:"numero"`
}

// ArtigoLido é o artigo com o texto, como o acervo de legislação devolve.
type ArtigoLido struct {
	Norma  string
	Numero string
	Texto  string
}

// LeitorArtigos lê os textos dos artigos escolhidos no acervo do módulo producao (spec 056, item 18); quem liga é o
// cmd/nm, para o minutas não importar o banco de outro módulo. Artigo que não existe não volta.
type LeitorArtigos func(ctx context.Context, escolhidos []ArtigoEscolhido) ([]ArtigoLido, error)

// ArtigoForaDoAcervo é o artigo pedido que o acervo não tem: vira 422 com ele no título.
type ArtigoForaDoAcervo struct{ ArtigoEscolhido }

func (e ArtigoForaDoAcervo) Error() string {
	return fmt.Sprintf("artigo fora do acervo: %s %s", e.Norma, e.Numero)
}

// LigarLegislacao entrega a leitura do acervo depois de montado o módulo.
func (m *Modulo) LigarLegislacao(ler LeitorArtigos) { m.lerArtigos = ler }

// legislacaoValida: pesquisa web só em minuta e análise fora do Molde; artigos em todo modo, menos no Molde.
func legislacaoValida(p Pedido, modo string) error {
	molde := aderenciaComPadrao(p.Aderencia) == AderenciaMolde
	switch {
	case p.PesquisaWeb && (modo == ModoChat || molde):
		return ErrPesquisaWebNaoSeAplica
	case (len(p.Artigos) > 0 || len(p.Julgados) > 0) && molde:
		return ErrArtigosNoMolde
	case len(p.Artigos) > maxArtigosPedido || !julgadosValidos(p.Julgados):
		return ErrPedidoInvalido
	}
	for _, a := range p.Artigos {
		if a.Norma == "" || a.Numero == "" || len([]rune(a.Norma)) > 40 || len([]rune(a.Numero)) > 40 {
			return ErrPedidoInvalido
		}
	}
	return nil
}

// artigosJSON é a lista gravada em minutas.artigos; sem artigo, nulo.
func artigosJSON(a []ArtigoEscolhido) []byte {
	if len(a) == 0 {
		return nil
	}
	b, _ := json.Marshal(a) // lista de strings sempre codifica
	return b
}

// conferirArtigos lê os textos e acusa o primeiro artigo pedido que o acervo não tem.
func (m *Modulo) conferirArtigos(ctx context.Context, escolhidos []ArtigoEscolhido) ([]ArtigoLido, error) {
	if len(escolhidos) == 0 {
		return nil, nil
	}
	if m.lerArtigos == nil {
		return nil, errors.New("minutas: leitura da legislação não ligada")
	}
	lidos, err := m.lerArtigos(ctx, escolhidos)
	if err != nil {
		return nil, fmt.Errorf("ler artigos escolhidos: %w", err)
	}
	tem := map[ArtigoEscolhido]bool{}
	for _, l := range lidos {
		tem[ArtigoEscolhido{Norma: l.Norma, Numero: l.Numero}] = true
	}
	for _, e := range escolhidos {
		if !tem[e] {
			return nil, ArtigoForaDoAcervo{e}
		}
	}
	return lidos, nil
}
