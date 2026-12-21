package fatos

import "hash/fnv"

// escolher devolve uma das formas equivalentes pelo hash da semente e do tipo do fato: o mesmo pedido sai sempre com
// o mesmo texto, e pedidos diferentes variam a forma sem variar o fato.
func escolher(semente, tipo string, formas ...string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(semente + "\x00" + tipo))
	return formas[int(h.Sum32()>>1)%len(formas)]
}
