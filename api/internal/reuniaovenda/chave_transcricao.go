package reuniaovenda

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// ErrSemSoniox vira 503 "transcrição não configurada".
var ErrSemSoniox = errors.New("reuniaovenda: SONIOX_API_KEY vazia")

// SonioxURL é a rota de chave temporária do Soniox; variável para o teste apontar a um servidor falso.
var SonioxURL = "https://api.soniox.com/v1/auth/temporary-api-key"

var sonioxHTTP = &http.Client{Timeout: 10 * time.Second}

// ChaveTranscricao é o schema ChaveTranscricaoAoVivo.
type ChaveTranscricao struct {
	Chave    string    `json:"chave"`
	ExpiraEm time.Time `json:"expiraEm"`
}

// EmitirChaveTranscricao confere a reunião no tenant e pede ao Soniox uma chave de uso único (decisão 030).
func EmitirChaveTranscricao(ctx context.Context, b Banco, mestra string, tenant, id pgtype.UUID) (ChaveTranscricao, error) {
	// dono antes da dependência: de outro tenant é 404 mesmo sem Soniox
	if _, err := Ver(ctx, b, tenant, id); err != nil {
		return ChaveTranscricao{}, err
	}
	if mestra == "" {
		return ChaveTranscricao{}, ErrSemSoniox
	}
	// a chave só abre a conexão em 60 s; a sessão de áudio dura até 3 h
	corpo, _ := json.Marshal(map[string]any{
		"usage_type": "transcribe_websocket", "expires_in_seconds": 60, "single_use": true,
		"max_session_duration_seconds": 10800, "client_reference_id": id.String(),
	})
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, SonioxURL, bytes.NewReader(corpo))
	if err != nil {
		return ChaveTranscricao{}, fmt.Errorf("montar pedido ao soniox: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+mestra)
	req.Header.Set("Content-Type", "application/json")
	resp, err := sonioxHTTP.Do(req)
	if err != nil {
		return ChaveTranscricao{}, fmt.Errorf("%w: soniox: %w", ErrIndisponivel, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return ChaveTranscricao{}, fmt.Errorf("%w: soniox status %d", ErrIndisponivel, resp.StatusCode)
	}
	var r struct {
		APIKey    string    `json:"api_key"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil || r.APIKey == "" {
		return ChaveTranscricao{}, fmt.Errorf("%w: resposta do soniox ilegível", ErrIndisponivel)
	}
	return ChaveTranscricao{Chave: r.APIKey, ExpiraEm: r.ExpiresAt}, nil
}
