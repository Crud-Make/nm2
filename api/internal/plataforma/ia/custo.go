package ia

// preco é em dólares por milhão de tokens (https://developers.openai.com/api/docs/models/gpt-6-luna, 26/12/2026).
type preco struct {
	entrada, saida float64
	// longo vale para o pedido inteiro quando a entrada passa de limiteLongo tokens.
	limiteLongo              int
	entradaLonga, saidaLonga float64
}

// Escrita no cache custa 1,25x a entrada e leitura 0,1x (mesma página, "Pricing notes").
const (
	// centavosPorBusca é US$ 10 por 1.000 buscas (https://developers.openai.com/api/docs/pricing, "Built-in tools").
	centavosPorBusca  = 1.0
	fatorCacheEscrita = 1.25
	fatorCacheLida    = 0.1
)

var precos = map[string]preco{
	ModeloConversa: {entrada: 0.10, saida: 0.50, limiteLongo: 272_000, entradaLonga: 0.20, saidaLonga: 0.75},
}

// custoCentavos devolve o custo em centavos de dólar; ok é falso para modelo sem preço conhecido.
func custoCentavos(u Uso) (float64, bool) {
	p, ok := precos[u.Modelo]
	if !ok {
		return 0, false
	}
	entrada, saida := p.entrada, p.saida
	if u.Entrada+u.CacheLida+u.CacheEscrita > p.limiteLongo {
		entrada, saida = p.entradaLonga, p.saidaLonga
	}
	dolares := (float64(u.Entrada)*entrada +
		float64(u.CacheEscrita)*entrada*fatorCacheEscrita +
		float64(u.CacheLida)*entrada*fatorCacheLida +
		float64(u.Saida)*saida) / 1_000_000
	return dolares*100 + float64(u.BuscasWeb)*centavosPorBusca, true
}
