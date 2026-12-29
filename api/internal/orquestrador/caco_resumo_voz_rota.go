package orquestrador

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// RotaVozEncerrada entrega POST /v1/caco/voz/encerrada: o navegador avisa o fim da ligação depois do último lote de
// falas; publica o evento (uma vez por conversa e sessão) e o resumo sai em job, sem segurar a resposta.
func (n *Memorias) RotaVozEncerrada(v sessao.Validador) []rota.Rota {
	return []rota.Rota{{Metodo: http.MethodPost, Caminho: "/v1/caco/voz/encerrada",
		Handler: sessao.LimitarCorpo(1024, sessao.Proteger(v, sessao.Atendente, limite.Novo(20, time.Minute), n.vozEncerradaHTTP))}}
}

func (n *Memorias) vozEncerradaHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	var c struct {
		Sessao string `json:"sessao"`
		Falas  int    `json:"falas"`
	}
	var sess pgtype.UUID
	if json.NewDecoder(r.Body).Decode(&c) != nil || sess.Scan(c.Sessao) != nil || c.Falas < 0 {
		sessao.Problema(w, http.StatusBadRequest, "Corpo inválido")
		return
	}
	if c.Falas < minFalasResumo {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	conversa, _, err := chat.AbrirConversaDoAgente(r.Context(), n.pool, chat.Nomes(n.pessoas.Donos.Nomes), quem)
	if err != nil {
		falhar(w, r, "voz encerrada", err)
		return
	}
	err = eventos.EmTransacao(r.Context(), n.pool, func(tx pgx.Tx) error {
		return eventos.Publicar(r.Context(), tx, quem.TenantID, eventos.Evento{Nome: EventoVozEncerrada,
			Chave: conversa.ID + ":" + sess.String(), Dados: eventos.Dados{"usuarioId": quem.UsuarioID.String(),
				"conversaId": conversa.ID, "falas": strconv.Itoa(min(c.Falas, 999))}})
	})
	if err != nil {
		falhar(w, r, "voz encerrada", err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}
