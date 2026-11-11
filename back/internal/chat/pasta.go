package chat

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/back/internal/controladoria"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const descricaoDaPasta = "Conversa da equipe sobre esta pasta"

// Equipe devolve os ids da equipe ativa do tenant (porta do módulo usuario).
type Equipe func(ctx context.Context, tenantID pgtype.UUID) ([]pgtype.UUID, error)

// AbrirDaPasta acha a conversa do cliente ou cria um grupo com o nome dele e a equipe toda; quem abre entra (item 26).
// Uma por cliente pela UNIQUE parcial; criada diz se nasceu agora.
func AbrirDaPasta(ctx context.Context, b Transacional, nomes Nomes, equipe Equipe, quem sessao.Identidade, cliente pgtype.UUID) (Conversa, bool, error) {
	pasta, err := controladoria.Ver(ctx, b, quem.TenantID, cliente)
	if errors.Is(err, controladoria.ErrClienteNaoEncontrado) {
		return Conversa{}, false, &ErrVinculo{"Cliente não encontrado"}
	}
	if err != nil {
		return Conversa{}, false, fmt.Errorf("conferir cliente: %w", err)
	}
	todos, err := equipe(ctx, quem.TenantID)
	if err != nil {
		return Conversa{}, false, fmt.Errorf("equipe do escritório: %w", err)
	}
	p := db.AbrirDaPastaParams{TenantID: quem.TenantID, Nome: pgtype.Text{String: pasta.Nome, Valid: true},
		Descricao: pgtype.Text{String: descricaoDaPasta, Valid: true}, ClienteID: cliente, CriadoPor: quem.UsuarioID}
	var aberta db.AbrirDaPastaRow
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		aberta, err = entrarNaPasta(ctx, db.New(tx), p, todos)
		return err
	})
	if err != nil {
		return Conversa{}, false, fmt.Errorf("abrir conversa da pasta: %w", err)
	}
	if aberta.Criada {
		medirConversaCriada(ctx, "grupo", true)
	}
	c, err := Ver(ctx, b, nomes, quem, aberta.ID)
	return c, aberta.Criada, err
}

// entrarNaPasta abre a conversa e inclui a equipe (na criada) ou só quem abre; avisa quando alguém entrou.
func entrarNaPasta(ctx context.Context, q *db.Queries, p db.AbrirDaPastaParams, equipe []pgtype.UUID) (db.AbrirDaPastaRow, error) {
	aberta, err := q.AbrirDaPasta(ctx, p)
	if err != nil {
		return aberta, err
	}
	usuarios := []pgtype.UUID{p.CriadoPor}
	if aberta.Criada {
		usuarios = append(usuarios, equipe...)
	}
	n, err := q.IncluirParticipantes(ctx, db.IncluirParticipantesParams{TenantID: p.TenantID, ConversaID: aberta.ID,
		Usuarios: usuarios, Admins: []pgtype.UUID{p.CriadoPor}})
	if err != nil || n == 0 {
		return aberta, err
	}
	return aberta, q.Avisar(ctx, db.AvisarParams{TenantID: p.TenantID, ConversaID: aberta.ID, Tipo: avisoConversa})
}

func pastaHTTP(b Transacional, nomes Nomes, equipe Equipe) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		var cliente pgtype.UUID
		if cliente.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, "Cliente não encontrado")
			return
		}
		c, criada, err := AbrirDaPasta(r.Context(), b, nomes, equipe, quem, cliente)
		if err != nil {
			falhar(w, r, "conversa da pasta", err)
			return
		}
		status := http.StatusOK
		if criada {
			status = http.StatusCreated
		}
		responder(w, status, c)
	}
}
