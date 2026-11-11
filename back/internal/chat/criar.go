package chat

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/back/internal/controladoria"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

// Criar grava o grupo ou o canal com quem cria como único admin (itens 7 e 8) e avisa no SSE.
func Criar(ctx context.Context, b Transacional, nomes Nomes, quem sessao.Identidade, n Nova) (Conversa, error) {
	if _, err := conferirUsuarios(ctx, nomes, quem.TenantID, n.Participantes); err != nil {
		return Conversa{}, err
	}
	if err := conferirVinculos(ctx, b, quem.TenantID, n); err != nil {
		return Conversa{}, err
	}
	p := db.CriarConversaParams{
		TenantID: quem.TenantID, Tipo: n.Tipo, Nome: pgtype.Text{String: n.Nome, Valid: true},
		Descricao: pgtype.Text{String: n.Descricao, Valid: n.Descricao != ""}, Publico: n.Tipo == "canal" && n.Publico,
		Prioridade: n.Prioridade, ClienteID: n.ClienteID, ProcessoID: n.ProcessoID, EncerraEm: n.EncerraEm, CriadoPor: quem.UsuarioID,
	}
	var id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		if id, err = q.CriarConversa(ctx, p); err != nil {
			return err
		}
		todos := append([]pgtype.UUID{quem.UsuarioID}, n.Participantes...)
		inc := db.IncluirParticipantesParams{TenantID: quem.TenantID, ConversaID: id, Usuarios: todos, Admins: []pgtype.UUID{quem.UsuarioID}}
		if _, err := q.IncluirParticipantes(ctx, inc); err != nil {
			return err
		}
		return q.Avisar(ctx, db.AvisarParams{TenantID: quem.TenantID, ConversaID: id, Tipo: avisoConversa})
	})
	if err != nil {
		return Conversa{}, fmt.Errorf("criar conversa do chat: %w", err)
	}
	medirConversaCriada(ctx, n.Tipo, n.ClienteID.Valid || n.ProcessoID.Valid)
	return Ver(ctx, b, nomes, quem, id)
}

// conferirVinculos pergunta ao módulo dono se o cliente e o processo são do tenant.
func conferirVinculos(ctx context.Context, b Banco, tenant pgtype.UUID, n Nova) error {
	if n.ClienteID.Valid {
		_, err := controladoria.Ver(ctx, b, tenant, n.ClienteID)
		if errors.Is(err, controladoria.ErrClienteNaoEncontrado) {
			return &ErrVinculo{"Cliente não encontrado"}
		}
		if err != nil {
			return fmt.Errorf("conferir cliente: %w", err)
		}
	}
	if n.ProcessoID.Valid {
		_, err := processo.VerProcesso(ctx, b, tenant, n.ProcessoID)
		if errors.Is(err, processo.ErrNaoEncontrada) {
			return &ErrVinculo{"Processo não encontrado"}
		}
		if err != nil {
			return fmt.Errorf("conferir processo: %w", err)
		}
	}
	return nil
}

func criarHTTP(b Transacional, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c corpoNova
		if !lerCorpo(w, r, &c) {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		n, ok := c.formato(quem.UsuarioID)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Dados do chat inválidos")
			return
		}
		if titulo := c.regras(&n, time.Now()); titulo != "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, titulo)
			return
		}
		conversa, err := Criar(r.Context(), b, nomes, quem, n)
		if err != nil {
			falhar(w, r, "criar conversa", err)
			return
		}
		responder(w, http.StatusCreated, conversa)
	}
}
