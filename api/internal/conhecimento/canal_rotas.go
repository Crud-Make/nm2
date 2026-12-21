package conhecimento

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// RotasCanal devolve as rotas do canal do Claude (spec 095): as do admin, por sessão, e as da máquina, pela chave do
// canal (decisão 034), que dividem um limite de 30 chamadas por minuto por chave.
func (s *Servico) RotasCanal(v sessao.Validador) []rota.Rota {
	adm := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(porMinuto, time.Minute), h)
	}
	porChave := limite.Novo(30, time.Minute)
	maq := func(h http.HandlerFunc) http.HandlerFunc { return s.protegerCanal(porChave, h) }
	const base = "/v1/conhecimento/canal"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: base + "/chaves", Handler: adm(60, s.listarChavesCanalHTTP)},
		{Metodo: http.MethodPost, Caminho: base + "/chaves", Handler: cortarCorpo(1024, adm(10, s.criarChaveCanalHTTP))},
		{Metodo: http.MethodDelete, Caminho: base + "/chaves/{id}", Handler: adm(30, s.revogarChaveCanalHTTP)},
		{Metodo: http.MethodGet, Caminho: base + "/bases", Handler: adm(60, s.listarBasesCanalHTTP)},
		{Metodo: http.MethodGet, Caminho: base + "/servico/bases", Handler: maq(s.listarBasesCanalHTTP)},
		{Metodo: http.MethodPut, Caminho: base + "/servico/bases/{chave}", Handler: cortarCorpo(corpoEnvioCanal, maq(s.enviarBaseCanalHTTP))},
		{Metodo: http.MethodDelete, Caminho: base + "/servico/bases/{chave}", Handler: maq(s.arquivarBaseCanalHTTP)},
		{Metodo: http.MethodPost, Caminho: base + "/servico/consulta", Handler: cortarCorpo(corpoBusca, maq(s.consultarCanalHTTP))},
	}
}
