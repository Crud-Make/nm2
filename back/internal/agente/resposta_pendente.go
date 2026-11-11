package agente

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// Estados da resposta represada pelo modo assistido (spec 053).
const (
	EstadoPendente        = "pendente"
	EstadoEnviada         = "enviada"
	EstadoEditadaEEnviada = "editada_e_enviada"
	EstadoDescartada      = "descartada"
)

var (
	// ErrSemRespostaPendente diz que a conversa não tem rascunho pendente (GET 204, as outras 404).
	ErrSemRespostaPendente = errors.New("agente: sem resposta pendente")
	// ErrRespostaDecidida diz que outro clique decidiu primeiro (409 do enviar).
	ErrRespostaDecidida = errors.New("agente: resposta pendente já decidida")
	// ErrTextoDoRascunho recusa o texto editado sem mensagem ou com mais de 3 (spec 053, cenário 7).
	ErrTextoDoRascunho = errors.New("agente: rascunho precisa de 1 a 3 mensagens")
)

// RespostaPendente é a resposta do agente que espera a equipe: até 3 mensagens, uma por linha (cenário 7).
type RespostaPendente struct {
	ID, ConversaID, TurnoID     pgtype.UUID
	TextoOriginal, TextoEditado string // TextoEditado vazio: ninguém editou
	Estado                      string
	DecididoPor                 pgtype.UUID // inválido: ninguém decidiu, ou o sistema descartou
	DecididoEm, CriadoEm        time.Time
}

func pendenteDe(r db.RespostasPendente) RespostaPendente {
	return RespostaPendente{
		ID: r.ID, ConversaID: r.ConversaID, TurnoID: r.TurnoID, TextoOriginal: r.TextoOriginal,
		TextoEditado: r.TextoEditado.String, Estado: r.Estado, DecididoPor: r.DecididoPorID,
		DecididoEm: r.DecididoEm.Time, CriadoEm: r.CriadoEm.Time,
	}
}

// mensagens são as linhas do texto que sai: o editado quando há, senão o original.
func (p RespostaPendente) mensagens() []string {
	if p.TextoEditado != "" {
		return linhas(p.TextoEditado)
	}
	return linhas(p.TextoOriginal)
}

// linhas separa uma mensagem por linha, sem as vazias.
func linhas(texto string) []string {
	var ls []string
	for l := range strings.SplitSeq(texto, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			ls = append(ls, l)
		}
	}
	return ls
}

// VerRespostaPendente devolve o rascunho pendente da conversa; sem ele, ErrSemRespostaPendente.
func VerRespostaPendente(ctx context.Context, b DBTX, tenant, conv pgtype.UUID) (RespostaPendente, error) {
	r, err := db.New(b).VerRascunhoPendente(ctx, db.VerRascunhoPendenteParams{TenantID: tenant, ConversaID: conv})
	if errors.Is(err, pgx.ErrNoRows) {
		return RespostaPendente{}, ErrSemRespostaPendente
	}
	if err != nil {
		return RespostaPendente{}, fmt.Errorf("ver resposta pendente: %w", err)
	}
	return pendenteDe(r), nil
}
