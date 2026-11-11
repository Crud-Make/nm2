package webhook

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// Teste é a resposta do botão Testar.
type Teste struct {
	OK         bool   `json:"ok"`
	StatusHTTP int    `json:"statusHttp,omitempty"`
	DuracaoMs  int64  `json:"duracaoMs"`
	Erro       string `json:"erro,omitempty"`
}

// Testar envia teste.v1 assinado na hora, sem fila e sem histórico; vale também com o destino pausado.
func (m *Modulo) Testar(ctx context.Context, tenantID, id pgtype.UUID) (Teste, error) {
	d, err := db.New(m.pool).DestinoWebhook(ctx, db.DestinoWebhookParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Teste{}, ErrNaoEncontrado
	}
	if err != nil {
		return Teste{}, fmt.Errorf("ler destino: %w", err)
	}
	segredos, err := m.segredos(tenantID, d)
	if err != nil {
		return Teste{Erro: "segredo ilegível; troque o segredo"}, nil
	}
	var aleatorio pgtype.UUID
	_, _ = rand.Read(aleatorio.Bytes[:]) // crypto/rand.Read nunca falha (doc do pacote)
	aleatorio.Bytes[6], aleatorio.Bytes[8], aleatorio.Valid = aleatorio.Bytes[6]&0x0f|0x40, aleatorio.Bytes[8]&0x3f|0x80, true
	idEntrega := aleatorio.String()
	corpo, err := json.Marshal(envelope{
		Evento: eventoTeste, IDEntrega: idEntrega, AconteceuEm: time.Now().UTC(),
		Dados: map[string]string{"mensagem": "Teste do NM 2.0"},
	})
	if err != nil {
		return Teste{}, fmt.Errorf("montar teste: %w", err)
	}
	r := m.postar(ctx, d.Url, idEntrega, 1, corpo, segredos)
	return Teste{OK: r.ok(), StatusHTTP: r.statusHTTP, DuracaoMs: r.duracao.Milliseconds(), Erro: r.erro}, nil
}
