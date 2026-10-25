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

// Aviso diz que algo mudou numa conversa; não carrega conteúdo nem dado pessoal.
type Aviso struct {
	TenantID   pgtype.UUID `json:"tenantId"`
	ConversaID pgtype.UUID `json:"conversaId"`
	Tipo       string      `json:"tipo"`
}

// Hub segura a única conexão do LISTEN; tela aberta nunca ocupa conexão do pool (decisão 001).
type Hub struct {
	config        *pgx.ConnConfig
	esperaInicial time.Duration
	jaEscutou     bool // só a goroutine de Rodar lê e escreve

	mu         sync.Mutex
	assinantes map[pgtype.UUID]map[chan Aviso]struct{}
}

// New só prepara a configuração; a conexão nasce em Rodar, para a subida não depender do banco.
func New(databaseURL string) (*Hub, error) {
	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("configurar conexão do tempo real: %w", err)
	}
	config.RuntimeParams["application_name"] = nomeDaConexao
	return &Hub{config: config, esperaInicial: time.Second, assinantes: map[pgtype.UUID]map[chan Aviso]struct{}{}}, nil
}

// Assinar entrega os avisos do tenant até cancelar, que fecha o canal e pode ser chamado mais de uma vez.
func (h *Hub) Assinar(tenantID pgtype.UUID) (<-chan Aviso, func()) {
	avisos := make(chan Aviso, tamanhoDoBuffer)
	h.mu.Lock()
	if h.assinantes[tenantID] == nil {
		h.assinantes[tenantID] = map[chan Aviso]struct{}{}
	}
	h.assinantes[tenantID][avisos] = struct{}{}
	h.mu.Unlock()
	var umaVez sync.Once
	return avisos, func() { umaVez.Do(func() { h.remover(tenantID, avisos) }) }
}

// remover pega o lock e solta a assinatura; o hub pode já tê-la soltado por estar lenta.
func (h *Hub) remover(tenantID pgtype.UUID, avisos chan Aviso) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.soltar(tenantID, avisos)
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
	h.assinantes = map[pgtype.UUID]map[chan Aviso]struct{}{}
}

func (h *Hub) distribuir(payload string) {
	var a Aviso
	if err := json.Unmarshal([]byte(payload), &a); err != nil || !a.TenantID.Valid {
		slog.Warn("tempo real: aviso ilegível descartado", "erro", err)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for avisos := range h.assinantes[a.TenantID] {
		select {
		case avisos <- a:
		default: // cenário 22: tela lenta com o buffer cheio perde a conexão, reconecta e relê; as outras não esperam
			h.soltar(a.TenantID, avisos)
		}
	}
}
