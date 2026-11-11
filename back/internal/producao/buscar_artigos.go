package producao

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/producao/internal/db"
)

// Limites da busca de artigos para o contexto da minuta (contrato, buscarArtigosLegislacao).
const (
	minBusca      = 2
	maxBusca      = 200
	maxNormaBusca = 40
	maxAchados    = 20
)

// ArtigoLegislacao é o schema ArtigoLegislacao do contrato.
type ArtigoLegislacao struct {
	Norma  string `json:"norma"`
	Numero string `json:"numero"`
	Texto  string `json:"texto"`
}

// BuscarArtigos procura até 20 artigos por palavras no acervo (spec 056, item 18); lei é pública, sem tenant.
func BuscarArtigos(ctx context.Context, banco Banco, q, norma string) ([]ArtigoLegislacao, error) {
	linhas, err := db.New(banco).BuscarArtigos(ctx, db.BuscarArtigosParams{
		Pergunta: q, Norma: textoOuNulo(strings.TrimSpace(norma)), Limite: maxAchados,
	})
	if err != nil {
		return nil, fmt.Errorf("buscar artigos: %w", err)
	}
	itens := make([]ArtigoLegislacao, 0, len(linhas))
	for _, l := range linhas {
		itens = append(itens, ArtigoLegislacao{Norma: l.Norma, Numero: l.Numero, Texto: l.Texto})
	}
	return itens, nil
}

func buscarArtigosHTTP(banco Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q, norma := strings.TrimSpace(r.URL.Query().Get("q")), r.URL.Query().Get("norma")
		if n := utf8.RuneCountInString(q); n < minBusca || n > maxBusca || utf8.RuneCountInString(norma) > maxNormaBusca {
			sessao.Problema(w, http.StatusBadRequest, "Escreva de 2 a 200 caracteres para buscar.")
			return
		}
		itens, err := BuscarArtigos(r.Context(), banco, q, norma)
		if err != nil {
			falhar(w, r, "buscar artigos", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": itens})
	}
}

// LerArtigos devolve o texto dos pares (norma, número) pedidos, na ordem do pedido; o par que o acervo não tem não
// volta. É a leitura que o MinutoNM usa para pôr a legislação no contexto (spec 056, item 18).
func LerArtigos(ctx context.Context, banco Banco, normas, numeros []string) ([]ArtigoLegislacao, error) {
	if len(normas) != len(numeros) {
		return nil, fmt.Errorf("ler artigos: %d normas para %d números", len(normas), len(numeros))
	}
	linhas, err := db.New(banco).ArtigosEscolhidos(ctx, db.ArtigosEscolhidosParams{Normas: normas, Numeros: numeros})
	if err != nil {
		return nil, fmt.Errorf("ler artigos escolhidos: %w", err)
	}
	itens := make([]ArtigoLegislacao, 0, len(linhas))
	for _, l := range linhas {
		itens = append(itens, ArtigoLegislacao{Norma: l.Norma, Numero: l.Numero, Texto: l.Texto})
	}
	return itens, nil
}
