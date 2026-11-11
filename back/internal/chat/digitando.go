package chat

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/temporeal"
)

const avisoDigitando = "chat.digitando"

// Presenca é o hub do tempo real: entrega aviso só de memória e diz quem está online (decisão 016).
type Presenca interface {
	Publicar(a temporeal.Aviso)
	Online(tenantID pgtype.UUID) []pgtype.UUID
}

// digitandoHTTP confere a participação e entrega chat.digitando direto ao hub, sem gravar e sem NOTIFY (item 25).
// Um a cada 3 s por usuário e conversa (x-limites); acima, 429.
func digitandoHTTP(b Banco, p Presenca) http.HandlerFunc {
	porConversa := limite.Novo(1, 3*time.Second)
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		// O limite vem antes da consulta: rajada não chega ao banco.
		if esgotado, espera := porConversa.Tentar(quem.UsuarioID.String() + ":" + r.PathValue("id")); esgotado {
			sessao.Recusar(w, espera)
			return
		}
		id, quem, ok := conversaDoCaminho(w, r, b)
		if !ok {
			return
		}
		p.Publicar(temporeal.Aviso{TenantID: quem.TenantID, ConversaID: id, Tipo: avisoDigitando, UsuarioID: quem.UsuarioID})
		w.WriteHeader(http.StatusNoContent)
	}
}

// onlineHTTP devolve quem do escritório tem o SSE aberto (item 24); só ids, o nome vem de GET /v1/usuarios.
func onlineHTTP(p Presenca) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		ids := p.Online(quem.TenantID)
		textos := make([]string, 0, len(ids))
		for _, id := range ids {
			textos = append(textos, id.String())
		}
		responder(w, http.StatusOK, map[string][]string{"usuarioIds": textos})
	}
}
