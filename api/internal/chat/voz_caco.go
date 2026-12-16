package chat

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 079: a resposta do Caco em voz. A fala sai uma vez e fica guardada como mídia avulsa.

// Falante gera o mp3 do texto com o teto de IA do mês; o main liga à OpenAI (plataforma/fala).
type Falante interface {
	Falar(ctx context.Context, tenant pgtype.UUID, texto string) ([]byte, error)
}

// ErrSemVoz vira 503: teto do mês, chave ausente ou provedor fora do ar.
var ErrSemVoz = errors.New("voz indisponível")

// maxFala é o tanto da resposta que vira voz (o input da API aceita até 4096).
const maxFala = 4000

var (
	reLink     = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	reMarcacao = regexp.MustCompile("(?m)^\\s{0,3}(#{1,6}|>|[-*+]|\\d+\\.)\\s+|[*_`~|]")
)

// textoFalado tira o markdown (link vira o texto dele) e corta em maxFala caracteres.
func textoFalado(md string) string {
	t := strings.TrimSpace(reMarcacao.ReplaceAllString(reLink.ReplaceAllString(md, "$1"), ""))
	if r := []rune(t); len(r) > maxFala {
		t = string(r[:maxFala])
	}
	return t
}

// VozDaMensagem devolve a mídia com a fala da resposta do agente, gerando na primeira vez (fora da transação).
func VozDaMensagem(ctx context.Context, b Transacional, arq Arquivos, f Falante, quem sessao.Identidade, mensagem pgtype.UUID) (pgtype.UUID, error) {
	m, err := db.New(b).VozDaMensagem(ctx, db.VozDaMensagemParams{UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ID: mensagem})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, ErrNaoEncontrada
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("voz da mensagem: %w", err)
	}
	if m.VozMidiaID.Valid {
		return m.VozMidiaID, nil
	}
	texto := textoFalado(m.Texto)
	if texto == "" {
		return pgtype.UUID{}, ErrNaoEncontrada
	}
	audio, err := f.Falar(ctx, quem.TenantID, texto)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("%w: %w", ErrSemVoz, err)
	}
	var id pgtype.UUID
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		if id, err = arq.GuardarAvulsa(ctx, tx, quem.TenantID, audio, "audio/mpeg", "caco.mp3"); err != nil {
			return embrulhar("guardar voz", err)
		}
		// shortcut: na corrida o segundo pedido grava mídia que fica sem uso; raro, não vale trava.
		_, err := db.New(tx).GuardarVozDaMensagem(ctx, db.GuardarVozDaMensagemParams{VozMidiaID: id, TenantID: quem.TenantID, ID: mensagem})
		return embrulhar("gravar voz na mensagem", err)
	})
	return id, err
}

// RotasVozCaco entrega GET /v1/chat/mensagens/{id}/voz com sessão, papel e 30 por minuto.
func RotasVozCaco(v sessao.Validador, b Transacional, arq Arquivos, f Falante) []rota.Rota {
	return []rota.Rota{{Metodo: http.MethodGet, Caminho: "/v1/chat/mensagens/{id}/voz",
		Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), vozHTTP(b, arq, f))}}
}

func vozHTTP(b Transacional, arq Arquivos, f Falante) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		var id pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
			return
		}
		midia, err := VozDaMensagem(r.Context(), b, arq, f, quem, id)
		if errors.Is(err, ErrSemVoz) {
			sessao.Problema(w, http.StatusServiceUnavailable, "Voz indisponível agora")
			return
		}
		if err != nil {
			falhar(w, r, "voz do agente", err)
			return
		}
		arq.ServirAvulsa(w, r, quem.TenantID, midia, false)
	}
}
