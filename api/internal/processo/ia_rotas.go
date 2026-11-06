package processo

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// RotasIA entrega a leitura do processo pela IA (spec 055, parte A): sessão, papel e 10 por minuto, só no clique.
func RotasIA(v sessao.Validador, b Banco, a *Assistente) []rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(10, time.Minute), insightsHTTP(b, a))
	return []rota.Rota{{Metodo: http.MethodPost, Caminho: "/v1/processos/{id}/insights-ia", Handler: limitarCorpo(0, h)}}
}
