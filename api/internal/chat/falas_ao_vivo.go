package chat

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FalaAoVivo é um turno da conversa por voz ao vivo (spec 081): papel "usuario" ou "caco".
type FalaAoVivo struct {
	Papel string `json:"papel"`
	Texto string `json:"texto"`
}

// maxFalasPorEnvio limita o lote de transcrição de uma vez.
const maxFalasPorEnvio = 50

// GravarFalas grava a transcrição na conversa do agente da pessoa, sem acionar o agente (ele já respondeu por voz).
func GravarFalas(ctx context.Context, b Transacional, nomes Nomes, quem sessao.Identidade, falas []FalaAoVivo) error {
	if len(falas) == 0 || len(falas) > maxFalasPorEnvio {
		return &ErrRegra{"Envie de 1 a 50 falas"}
	}
	for _, f := range falas {
		if (f.Papel != "usuario" && f.Papel != "caco") || strings.TrimSpace(f.Texto) == "" ||
			utf8.RuneCountInString(f.Texto) > maxTextoAgente || temNUL(f.Texto) {
			return &ErrRegra{"FalaAoVivo com papel inválido ou texto vazio"}
		}
	}
	c, _, err := AbrirConversaDoAgente(ctx, b, nomes, quem)
	if err != nil {
		return err
	}
	conversa := pgtype.UUID{}
	if err := conversa.Scan(c.ID); err != nil {
		return embrulhar("id da conversa do agente", err)
	}
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		for _, f := range falas {
			var err error
			if f.Papel == "caco" {
				_, err = q.GravarMensagemDoAgente(ctx, db.GravarMensagemDoAgenteParams{TenantID: quem.TenantID, ConversaID: conversa, Texto: f.Texto})
			} else {
				id := pgtype.UUID{Valid: true}
				_, _ = rand.Read(id.Bytes[:])
				_, err = q.GravarMensagem(ctx, db.GravarMensagemParams{TenantID: quem.TenantID, ConversaID: conversa,
					AutorID: quem.UsuarioID, Texto: f.Texto, Tipo: "texto", Mencionados: []pgtype.UUID{}, IDCliente: id})
			}
			if err != nil {
				return embrulhar("gravar fala ao vivo", err)
			}
		}
		if err := q.TocarConversa(ctx, db.TocarConversaParams{TenantID: quem.TenantID, ConversaID: conversa}); err != nil {
			return embrulhar("subir conversa do agente", err)
		}
		return embrulhar("avisar falas", q.Avisar(ctx, db.AvisarParams{TenantID: quem.TenantID, ConversaID: conversa, Tipo: avisoMensagem}))
	})
}

// FalasDesde devolve o que a pessoa e o Caco disseram na conversa do agente depois de desde, em ordem (spec 113, item 5).
func FalasDesde(ctx context.Context, b Banco, quem sessao.Identidade, conversa string, desde time.Time) ([]fala.FalaDaSessao, error) {
	var id pgtype.UUID
	if err := id.Scan(conversa); err != nil {
		return nil, embrulhar("id da conversa do agente", err)
	}
	linhas, err := db.New(b).FalasDoAgenteDesde(ctx, db.FalasDoAgenteDesdeParams{TenantID: quem.TenantID, ConversaID: id,
		Desde: pgtype.Timestamptz{Time: desde, Valid: true}, UsuarioID: quem.UsuarioID})
	if err != nil {
		return nil, embrulhar("falas desde a proposta", err)
	}
	falas := make([]fala.FalaDaSessao, len(linhas))
	for i, l := range linhas {
		falas[i] = fala.FalaDaSessao{ID: l.ID.String(), DoModelo: l.DoAgente, Texto: l.Texto}
	}
	return falas, nil
}

// RotasFalasAoVivo entrega POST /v1/caco/voz/falas com sessão, papel e 60 por minuto; gastou recebe as falas gravadas
// e o usage da Realtime API (nil se não veio) para somar o custo da sessão no gasto de IA do mês.
func RotasFalasAoVivo(v sessao.Validador, b Transacional, nomes Nomes, gastou func(context.Context, sessao.Identidade, []FalaAoVivo, *fala.UsoAoVivo)) []rota.Rota {
	return []rota.Rota{{Metodo: http.MethodPost, Caminho: "/v1/caco/voz/falas",
		Handler: sessao.LimitarCorpo(1<<20, sessao.Proteger(v, sessao.Atendente, limite.Novo(60, time.Minute), func(w http.ResponseWriter, r *http.Request) {
			quem, _ := sessao.Ler(r.Context())
			var corpo struct {
				Falas []FalaAoVivo    `json:"falas"`
				Uso   *fala.UsoAoVivo `json:"uso"`
			}
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&corpo) != nil {
				sessao.Problema(w, http.StatusBadRequest, "Corpo inválido")
				return
			}
			if err := GravarFalas(r.Context(), b, nomes, quem, corpo.Falas); err != nil {
				falhar(w, r, "falas ao vivo", err)
				return
			}
			gastou(r.Context(), quem, corpo.Falas, corpo.Uso)
			w.WriteHeader(http.StatusNoContent)
		}))}}
}
