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
	tamanhoDoBuffer = 16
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

// remover fecha o canal com o lock: assim distribuir nunca envia para canal fechado.
func (h *Hub) remover(tenantID pgtype.UUID, avisos chan Aviso) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.assinantes[tenantID], avisos)
	if len(h.assinantes[tenantID]) == 0 {
		delete(h.assinantes, tenantID)
	}
	close(avisos)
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
		default: // assinante lento perde o aviso em vez de travar os outros; a tela relê ao reconectar
		}
	}
}
