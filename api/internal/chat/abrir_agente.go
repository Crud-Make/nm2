package chat

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// RotasAgente entrega a porta da pessoa para o agente da equipe (spec 057), com sessão, papel e o limite do contrato.
func RotasAgente(v sessao.Validador, b Transacional, nomes Nomes) []rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), abrirAgenteHTTP(b, nomes))
	nova := sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), novaAgenteHTTP(b, nomes))
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/chat/agente", Handler: h},
		{Metodo: http.MethodPost, Caminho: "/v1/chat/agente/nova", Handler: nova},
	}
}

// NovaConversaDoAgente cria mais uma conversa da pessoa com o agente (o "Nova conversa" do assistente no celular).
func NovaConversaDoAgente(ctx context.Context, b Transacional, nomes Nomes, quem sessao.Identidade) (Conversa, error) {
	var id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		id, err = q.CriarConversaDoAgente(ctx, db.CriarConversaDoAgenteParams{TenantID: quem.TenantID, CriadoPor: quem.UsuarioID})
		if err != nil {
			return err
		}
		eu := []pgtype.UUID{quem.UsuarioID}
		if _, err := q.IncluirParticipantes(ctx, db.IncluirParticipantesParams{TenantID: quem.TenantID, ConversaID: id, Usuarios: eu, Admins: eu}); err != nil {
			return err
		}
		return q.Avisar(ctx, db.AvisarParams{TenantID: quem.TenantID, ConversaID: id, Tipo: avisoConversa})
	})
	if err != nil {
		return Conversa{}, fmt.Errorf("nova conversa do agente: %w", err)
	}
	medirConversaCriada(ctx, tipoAgente, false)
	return Ver(ctx, b, nomes, quem, id)
}

func novaAgenteHTTP(b Transacional, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		c, err := NovaConversaDoAgente(r.Context(), b, nomes, quem)
		if err != nil {
			falhar(w, r, "nova conversa do agente", err)
			return
		}
		responder(w, http.StatusCreated, c)
	}
}

// AbrirConversaDoAgente devolve a conversa da pessoa com o agente ou cria uma, só ela participando; criada diz se nasceu agora.
// O índice único por pessoa faz duas chamadas ao mesmo tempo darem uma conversa só.
func AbrirConversaDoAgente(ctx context.Context, b Transacional, nomes Nomes, quem sessao.Identidade) (Conversa, bool, error) {
	var aberta db.AbrirConversaDoAgenteRow
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		aberta, err = q.AbrirConversaDoAgente(ctx, db.AbrirConversaDoAgenteParams{TenantID: quem.TenantID, CriadoPor: quem.UsuarioID})
		if err != nil || !aberta.Criada {
			return err
		}
		eu := []pgtype.UUID{quem.UsuarioID}
		if _, err := q.IncluirParticipantes(ctx, db.IncluirParticipantesParams{TenantID: quem.TenantID, ConversaID: aberta.ID, Usuarios: eu, Admins: eu}); err != nil {
			return err
		}
		return q.Avisar(ctx, db.AvisarParams{TenantID: quem.TenantID, ConversaID: aberta.ID, Tipo: avisoConversa})
	})
	if err != nil {
		return Conversa{}, false, fmt.Errorf("abrir conversa do agente: %w", err)
	}
	if aberta.Criada {
		medirConversaCriada(ctx, tipoAgente, false)
	}
	c, err := Ver(ctx, b, nomes, quem, aberta.ID)
	return c, aberta.Criada, err
}

func abrirAgenteHTTP(b Transacional, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		c, criada, err := AbrirConversaDoAgente(r.Context(), b, nomes, quem)
		if err != nil {
			falhar(w, r, "abrir conversa do agente", err)
			return
		}
		status := http.StatusOK
		if criada {
			status = http.StatusCreated
		}
		responder(w, status, c)
	}
}
