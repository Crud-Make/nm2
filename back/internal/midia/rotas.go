package midia

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Rotas devolve as rotas da mídia com os limites do x-limites: a da sessão e a pública da Meta.
func (m *Modulo) Rotas(v sessao.Validador) []rota.Rota {
	baixar := sessao.Proteger(v, sessao.Atendente, limite.Novo(240, time.Minute), m.Baixar)
	publica := sessao.LimitarPorIP(limite.Novo(120, time.Minute), m.BaixarPublica)
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/mensagens/{id}/midia", Handler: baixar},
		{Metodo: http.MethodGet, Caminho: "/v1/midias-publicas/{token}", Handler: publica},
	}
}
