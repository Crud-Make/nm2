package financeiro

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// RotasComprovantes entrega os comprovantes a confirmar (spec 038-D, itens 25 a 27), com sessão, papel e o limite
// por sessão do contrato.
func RotasComprovantes(v sessao.Validador, b Transacional, img Imagens) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/comprovantes", Handler: proteger(120, listarComprovantesHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/comprovantes/{id}/imagem", Handler: proteger(120, imagemComprovanteHTTP(b, img))},
		{Metodo: http.MethodPost, Caminho: "/v1/comprovantes/{id}/confirmar", Handler: limitarCorpo(proteger(30, confirmarComprovanteHTTP(b)))},
		{Metodo: http.MethodPost, Caminho: "/v1/comprovantes/{id}/descartar", Handler: proteger(30, descartarComprovanteHTTP(b))},
	}
}
