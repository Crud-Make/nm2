package ia

import (
	"fmt"
	"strings"
)

// DominiosTribunais são os sites dos tribunais (allowed_domains; subdomínios entram): superiores, TRFs, TJs e TRTs.
var DominiosTribunais = func() []string {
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

// DominiosOficiais são os sites oficiais da pesquisa da Produção Jurídica (spec 093, item 7): Planalto, tribunais,
// CNJ, Senado, Câmara e LexML.
var DominiosOficiais = append(append([]string{"planalto.gov.br"}, DominiosTribunais...),
	"cnj.jus.br", "senado.leg.br", "camara.leg.br", "lexml.gov.br")
