package ia

// preco é em dólares por milhão de tokens; a fonte é a tabela de modelos da skill claude-api (cache de 2026-10-06).
type preco struct {
	entrada, saida float64
	// longo vale quando o prompt inteiro passa de limiteLongo tokens (o Haiku 5.5 cobra mais acima de 100K).
	limiteLongo              int
	entradaLonga, saidaLonga float64
}

// Escrita no cache de 5 minutos custa 1,25x a entrada e leitura 0,1x (skill claude-api, prompt-caching.md).
const (
	// centavosPorBusca é US$ 10 por 1.000 buscas (página da ferramenta web search, "Usage and pricing").
	centavosPorBusca  = 1.0
	fatorCacheEscrita = 1.25
	fatorCacheLida    = 0.1
)

var precos = map[string]preco{
	"claude-sonnet-5-5": {entrada: 2, saida: 10},
	ModeloRapido:        {entrada: 0.10, saida: 0.50, limiteLongo: 100_000, entradaLonga: 0.50, saidaLonga: 2.50},
}

// custoCentavos devolve o custo em centavos de dólar; ok é falso para modelo sem preço conhecido.
func custoCentavos(u Uso) (float64, bool) {
	p, ok := precos[u.Modelo]
	if !ok {
		return 0, false
	}
	entrada, saida := p.entrada, p.saida
	if p.limiteLongo > 0 && u.Entrada+u.CacheLida+u.CacheEscrita > p.limiteLongo {
		entrada, saida = p.entradaLonga, p.saidaLonga
	}
	dolares := (float64(u.Entrada)*entrada +
		float64(u.CacheEscrita)*entrada*fatorCacheEscrita +
		float64(u.CacheLida)*entrada*fatorCacheLida +
		float64(u.Saida)*saida) / 1_000_000
	return dolares*100 + float64(u.BuscasWeb)*centavosPorBusca, true
}
