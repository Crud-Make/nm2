package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// NovoComentarioPainel é o corpo do POST; Chave inválida (zero) = sem repetição protegida.
type NovoComentarioPainel struct {
	Texto       string
	Mencionados []pgtype.UUID
	Chave       pgtype.UUID
}

// CriarComentarioPainel grava o comentário no painel que a pessoa vê e, com menção, refaz o aviso do painel na
// Central na mesma transação; a mesma Idempotency-Key devolve o já criado.
func CriarComentarioPainel(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, painel pgtype.UUID, n NovoComentarioPainel) (ComentarioPainel, error) {
	if _, err := painelVisivel(ctx, db.New(b), quem, painel); err != nil {
		return ComentarioPainel{}, err
	}
	if c, ok, err := comentarioPainelDaChave(ctx, b, quem.TenantID, painel, n.Chave); err != nil || ok {
		return c, err
	}
	if err := conferirEquipe(ctx, d, quem.TenantID, n.Mencionados, pgtype.UUID{}); err != nil {
		return ComentarioPainel{}, err
	}
	var c ComentarioPainel
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		l, err := db.New(tx).CriarComentarioPainel(ctx, db.CriarComentarioPainelParams{TenantID: quem.TenantID,
			VisualizacaoID: painel, UsuarioID: quem.UsuarioID, Texto: n.Texto, Mencionados: semNulo(n.Mencionados),
			ChaveIdempotencia: n.Chave})
		if errors.Is(err, pgx.ErrNoRows) {
			return errChaveRepetidaComentario
		}
		if err != nil {
			return fmt.Errorf("criar comentário do painel: %w", err)
		}
		c = comentarioPainelDe(db.ComentariosDoPainelRow(l))
		if len(n.Mencionados) == 0 {
			return nil
		}
		return avisarMencaoPainel(ctx, tx, d, quem, painel)
	})
	if errors.Is(err, errChaveRepetidaComentario) {
		// Sem linha: outro POST com a mesma chave chegou antes, ou o painel deixou de ser visível no meio.
		dela, ok, err := comentarioPainelDaChave(ctx, b, quem.TenantID, painel, n.Chave)
		if err == nil && !ok {
			err = ErrNoNaoEncontrado
		}
		return dela, err
	}
	return c, err
}

func comentarioPainelDaChave(ctx context.Context, b Banco, tenant, painel, chave pgtype.UUID) (ComentarioPainel, bool, error) {
	if !chave.Valid {
		return ComentarioPainel{}, false, nil
	}
	l, err := db.New(b).ComentarioPainelPorChave(ctx, db.ComentarioPainelPorChaveParams{TenantID: tenant,
		VisualizacaoID: painel, ChaveIdempotencia: chave})
	if errors.Is(err, pgx.ErrNoRows) {
		return ComentarioPainel{}, false, nil
	}
	if err != nil {
		return ComentarioPainel{}, false, fmt.Errorf("comentário do painel pela chave: %w", err)
	}
	return comentarioPainelDe(db.ComentariosDoPainelRow(l)), true, nil
}

type corpoComentarioPainel struct {
	Texto       *string  `json:"texto"`
	Mencionados []string `json:"mencionados"`
}

// novo confere o formato do corpo (400) e o texto (422).
func (c corpoComentarioPainel) novo() (NovoComentarioPainel, int) {
	var n NovoComentarioPainel
	var ok bool
	if n.Mencionados, ok = uuidsUnicos(c.Mencionados, mencionadosMax); !ok || c.Texto == nil {
		return n, http.StatusBadRequest
	}
	if n.Texto = *c.Texto; !textoComentarioValido(n.Texto) {
		return n, http.StatusUnprocessableEntity
	}
	return n, 0
}

func criarComentarioPainelHTTP(b Transacional, d Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := painelVisivel(r.Context(), db.New(b), quem, id); err != nil {
			falharConversa(w, r, "ver painel", err)
			return
		}
		chave, ok := chaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		var c corpoComentarioPainel
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		n, status := c.novo()
		if status != 0 {
			sessao.Problema(w, status, "Comentário deve ter de 1 a 10000 caracteres")
			return
		}
		n.Chave = chave
		com, err := CriarComentarioPainel(r.Context(), b, d, quem, id, n)
		if err != nil {
			falharConversa(w, r, "criar comentário do painel", err)
			return
		}
		responder(w, http.StatusCreated, com)
	}
}
