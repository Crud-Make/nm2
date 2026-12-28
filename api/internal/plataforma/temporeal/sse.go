package temporeal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const (
	conexoesPorUsuario = 10
	prazoDeEscrita     = 10 * time.Second
	prazoDaSessao      = 5 * time.Second
	retryMinimoMs      = 2000
	retryMaximoMs      = 8000
)

// intervaloDoPing é variável só para o teste encurtar o tique; o ping também reconfere a sessão (cenário 21).
var intervaloDoPing = 25 * time.Second

// stream guarda o que o handler do SSE precisa; o contador vive aqui porque cada processo conta as próprias conexões.
type stream struct {
	hub       *Hub
	vida      context.Context
	validador sessao.Validador

	mu      sync.Mutex
	abertas map[pgtype.UUID]int
}

// Rotas entrega o GET /v1/eventos; vida é o contexto do processo e, cancelado, fecha todo stream aberto.
func (h *Hub) Rotas(vida context.Context, v sessao.Validador) []rota.Rota {
	s := &stream{hub: h, vida: vida, validador: v, abertas: map[pgtype.UUID]int{}}
	return []rota.Rota{{
		Metodo:  http.MethodGet,
		Caminho: "/v1/eventos",
		Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), s.servir),
	}}
}

func (s *stream) servir(w http.ResponseWriter, r *http.Request) {
	id, ok := sessao.Ler(r.Context())
	cookie, err := r.Cookie(sessao.NomeCookie)
	if !ok || err != nil {
		sessao.Problema(w, http.StatusUnauthorized, "sessao ausente")
		return
	}
	if !s.ocupar(id.UsuarioID) {
		sessao.Recusar(w, retryMaximoMs*time.Millisecond) // cenário 23: a 11ª conexão do usuário
		return
	}
	defer s.liberar(id.UsuarioID)
	avisos, cancelar := s.hub.Assinar(id.TenantID, id.UsuarioID)
	defer cancelar()
	rc := http.NewResponseController(w)
	// O servidor tem ReadTimeout de 2 min; o stream fica aberto mais que isso.
	if err := rc.SetReadDeadline(time.Time{}); err != nil {
		slog.WarnContext(r.Context(), "tempo real: limpar prazo de leitura", "erro", err)
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no") // proxy na frente (nginx) não segura o stream
	if err := s.transmitir(r.Context(), rc, w, avisos, sessao.HashToken(cookie.Value)); err != nil {
		slog.DebugContext(r.Context(), "tempo real: stream encerrado", "erro", err)
	}
}

func (s *stream) ocupar(usuario pgtype.UUID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.abertas[usuario] >= conexoesPorUsuario {
		return false
	}
	s.abertas[usuario]++
	return true
}

func (s *stream) liberar(usuario pgtype.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.abertas[usuario]--
	if s.abertas[usuario] <= 0 {
		delete(s.abertas, usuario)
	}
}

// transmitir escreve até a tela sair, o processo parar, o hub fechar o canal ou a sessão cair.
func (s *stream) transmitir(ctx context.Context, rc *http.ResponseController, w io.Writer, avisos <-chan Aviso, hash []byte) error {
	if err := escrever(rc, w, linhaDeRetry()); err != nil {
		return err
	}
	tique := time.NewTicker(intervaloDoPing)
	defer tique.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-s.vida.Done():
			return nil
		case a, aberto := <-avisos:
			if !aberto {
				return nil
			}
			if err := escreverAviso(rc, w, a); err != nil {
				return err
			}
		case <-tique.C:
			if err := escrever(rc, w, ": ping\n\n"); err != nil {
				return err
			}
			if !s.sessaoViva(ctx, hash) {
				return nil
			}
		}
	}
}

// sessaoViva só derruba o stream na sessão revogada ou vencida; banco fora do ar espera o próximo tique.
func (s *stream) sessaoViva(ctx context.Context, hash []byte) bool {
	ctx, cancelar := context.WithTimeout(ctx, prazoDaSessao)
	defer cancelar()
	_, err := s.validador.Validar(ctx, hash)
	if errors.Is(err, sessao.ErrSemSessao) {
		return false
	}
	if err != nil {
		slog.WarnContext(ctx, "tempo real: reconferir sessão", "erro", err)
	}
	return true
}

// linhaDeRetry sorteia a espera de reconexão para um deploy não virar rajada (cenário 19).
func linhaDeRetry() string {
	ms := retryMinimoMs + rand.IntN(retryMaximoMs-retryMinimoMs+1) //nolint:gosec // espalhar reconexões, não é segredo
	return "retry: " + strconv.Itoa(ms) + "\n\n"
}

// escreverAviso manda só tipo, conversa, o usuário no chat.digitando e chat.presenca, a lista e o espaço no
// clicknm.mudou.v1 e a mensagem e o texto no chat.mensagem_parcial: o tenant fica no servidor e a tela relê o resto
// por REST.
func escreverAviso(rc *http.ResponseController, w io.Writer, a Aviso) error {
	dado, err := json.Marshal(struct {
		Tipo       string      `json:"tipo"`
		ConversaID pgtype.UUID `json:"conversaId,omitzero"`
		UsuarioID  pgtype.UUID `json:"usuarioId,omitzero"`
		ListaID    pgtype.UUID `json:"listaId,omitzero"`
		EspacoID   pgtype.UUID `json:"espacoId,omitzero"`
		MensagemID pgtype.UUID `json:"mensagemId,omitzero"`
		Texto      string      `json:"texto,omitzero"`
	}{a.Tipo, a.ConversaID, a.UsuarioID, a.ListaID, a.EspacoID, a.MensagemID, a.Texto})
	if err != nil {
		return fmt.Errorf("codificar aviso: %w", err)
	}
	return escrever(rc, w, "data: "+string(dado)+"\n\n")
}

// escrever põe prazo em cada escrita: o WriteTimeout do servidor não serve a um stream longo.
func escrever(rc *http.ResponseController, w io.Writer, texto string) error {
	if err := rc.SetWriteDeadline(time.Now().Add(prazoDeEscrita)); err != nil {
		return fmt.Errorf("prazo de escrita: %w", err)
	}
	if _, err := io.WriteString(w, texto); err != nil {
		return fmt.Errorf("escrever: %w", err)
	}
	if err := rc.Flush(); err != nil {
		return fmt.Errorf("flush: %w", err)
	}
	return nil
}
