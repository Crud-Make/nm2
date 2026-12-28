// Package temporeal escuta os avisos do Postgres numa conexão só e os distribui em memória por tenant.
package temporeal

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	// Canal é o mesmo do pg_notify da query Avisar, em conversa/queries.sql.
	Canal           = "conversas"
	nomeDaConexao   = "nm-temporeal"
	tamanhoDoBuffer = 64 // cenário 22 da spec 003
)

// Aviso diz que algo mudou numa conversa; só o chat.mensagem_parcial carrega conteúdo.
// UsuarioID só vem nele e em chat.digitando e chat.presenca (decisão 016); ListaID e EspacoID só em clicknm.mudou.v1
// (spec 055).
type Aviso struct {
	TenantID   pgtype.UUID `json:"tenantId"`
	ConversaID pgtype.UUID `json:"conversaId,omitzero"`
	Tipo       string      `json:"tipo"`
	UsuarioID  pgtype.UUID `json:"usuarioId,omitzero"`
	ListaID    pgtype.UUID `json:"listaId,omitzero"`
	EspacoID   pgtype.UUID `json:"espacoId,omitzero"`
	// MensagemID (provisório: o id do pedido) e Texto acumulado só em chat.mensagem_parcial, o stream do Caco; o aviso
	// com Texto só é entregue às telas de UsuarioID.
	MensagemID pgtype.UUID `json:"mensagemId,omitzero"`
	Texto      string      `json:"texto,omitzero"`
}

// Hub segura a única conexão do LISTEN; tela aberta nunca ocupa conexão do pool (decisão 001).
type Hub struct {
	config        *pgx.ConnConfig
	esperaInicial time.Duration
	jaEscutou     bool // só a goroutine de Rodar lê e escreve

	mu         sync.Mutex
	assinantes map[pgtype.UUID]map[chan Aviso]pgtype.UUID // tenant → canal → usuário da tela
	online     map[pgtype.UUID]map[pgtype.UUID]int        // tenant → usuário → streams abertos (decisão 016)
}

// New só prepara a configuração; a conexão nasce em Rodar, para a subida não depender do banco.
func New(databaseURL string) (*Hub, error) {
	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("configurar conexão do tempo real: %w", err)
	}
	config.RuntimeParams["application_name"] = nomeDaConexao
	return &Hub{config: config, esperaInicial: time.Second, assinantes: map[pgtype.UUID]map[chan Aviso]pgtype.UUID{},
		online: map[pgtype.UUID]map[pgtype.UUID]int{}}, nil
}

// Assinar entrega os avisos do tenant até cancelar, que fecha o canal e pode ser chamado mais de uma vez.
// O usuário conta para a presença enquanto a assinatura vive, mesmo que o hub solte o canal antes (decisão 016).
func (h *Hub) Assinar(tenantID, usuarioID pgtype.UUID) (<-chan Aviso, func()) {
	avisos := make(chan Aviso, tamanhoDoBuffer)
	h.mu.Lock()
	h.entrar(tenantID, usuarioID) // antes de assinar: a própria tela não recebe a própria entrada
	if h.assinantes[tenantID] == nil {
		h.assinantes[tenantID] = map[chan Aviso]pgtype.UUID{}
	}
	h.assinantes[tenantID][avisos] = usuarioID
	h.mu.Unlock()
	var umaVez sync.Once
	return avisos, func() { umaVez.Do(func() { h.remover(tenantID, usuarioID, avisos) }) }
}

// remover pega o lock, solta a assinatura (o hub pode já tê-la soltado por estar lenta) e tira um da presença.
func (h *Hub) remover(tenantID, usuarioID pgtype.UUID, avisos chan Aviso) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.soltar(tenantID, avisos)
	h.sair(tenantID, usuarioID)
}

// soltar fecha o canal com o lock já tomado (assim distribuir nunca envia para canal fechado) e só uma vez.
func (h *Hub) soltar(tenantID pgtype.UUID, avisos chan Aviso) {
	if _, ok := h.assinantes[tenantID][avisos]; !ok {
		return
	}
	delete(h.assinantes[tenantID], avisos)
	if len(h.assinantes[tenantID]) == 0 {
		delete(h.assinantes, tenantID)
	}
	close(avisos)
}

// soltarTodas fecha toda assinatura: o aviso da queda do LISTEN se perdeu e a tela relê ao reconectar (cenário 20).
func (h *Hub) soltarTodas() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, canais := range h.assinantes {
		for avisos := range canais {
			close(avisos)
		}
	}
	h.assinantes = map[pgtype.UUID]map[chan Aviso]pgtype.UUID{}
}

func (h *Hub) distribuir(payload string) {
	var a Aviso
	if err := json.Unmarshal([]byte(payload), &a); err != nil || !a.TenantID.Valid {
		slog.Warn("tempo real: aviso ilegível descartado", "erro", err)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.entregar(a)
}

// entregar manda o aviso às assinaturas do tenant com o lock já tomado; o que leva texto é conversa de uma pessoa com o
// Caco e só vai às telas dela.
func (h *Hub) entregar(a Aviso) {
	for avisos, usuario := range h.assinantes[a.TenantID] {
		if a.Texto != "" && (!a.UsuarioID.Valid || usuario != a.UsuarioID) {
			continue
		}
		select {
		case avisos <- a:
		default: // cenário 22: tela lenta com o buffer cheio perde a conexão, reconecta e relê; as outras não esperam
			h.soltar(a.TenantID, avisos)
		}
	}
}
