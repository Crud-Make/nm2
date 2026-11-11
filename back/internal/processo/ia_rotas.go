package processo

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoDoProtocolo cabe 24 mil caracteres de até 4 bytes, mais o nome e o JSON (spec 055-B).
const corpoDoProtocolo = 100_000

// RotasIA entrega a leitura do processo e do protocolo pela IA (spec 055): sessão, papel e 10 por minuto, só no clique.
func RotasIA(v sessao.Validador, b Banco, a *Assistente) []rota.Rota {
	ins := sessao.Proteger(v, sessao.Atendente, limite.Novo(10, time.Minute), insightsHTTP(b, a))
	prot := sessao.Proteger(v, sessao.Atendente, limite.Novo(10, time.Minute), protocoloHTTP(a))
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/processos/{id}/insights-ia", Handler: limitarCorpo(0, ins)},
		{Metodo: http.MethodPost, Caminho: "/v1/processos/protocolo-ia", Handler: limitarCorpo(corpoDoProtocolo, prot)},
	}
}
