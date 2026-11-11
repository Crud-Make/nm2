package chat

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const (
	corpoMaxParticipantes = 16384
	corpoMaxSilenciado    = 256
)

// RotasPainel entrega o painel, a pasta e a presença do chat (spec 041-C, decisão 016).
func RotasPainel(v sessao.Validador, b Transacional, nomes Nomes, equipe Equipe, p Presenca) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	base := "/v1/chat/conversas/{id}"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: base + "/participantes", Handler: proteger(120, verParticipantesHTTP(b, nomes))},
		{Metodo: http.MethodPost, Caminho: base + "/participantes", Handler: limitarCorpo(corpoMaxParticipantes, proteger(30, participantesHTTP(b, nomes)))},
		{Metodo: http.MethodDelete, Caminho: base + "/participantes/eu", Handler: proteger(30, sairHTTP(b))},
		{Metodo: http.MethodPut, Caminho: base + "/silenciado", Handler: limitarCorpo(corpoMaxSilenciado, proteger(60, silenciarHTTP(b)))},
		{Metodo: http.MethodPost, Caminho: base + "/arquivar", Handler: proteger(30, arquivarHTTP(b))},
		{Metodo: http.MethodPost, Caminho: base + "/digitando", Handler: proteger(60, digitandoHTTP(b, p))},
		{Metodo: http.MethodGet, Caminho: "/v1/chat/online", Handler: proteger(60, onlineHTTP(p))},
		{Metodo: http.MethodPost, Caminho: "/v1/clientes/{id}/chat", Handler: proteger(60, pastaHTTP(b, nomes, equipe))},
	}
}
