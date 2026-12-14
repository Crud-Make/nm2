package evolution

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/evolution/internal/db"
)

// Situacao é o card "WhatsApp (QR code)" de Conexões.
type Situacao struct {
	Estado string `json:"estado"` // nao_conectado, pareando, conectado ou desconectado
	Numero string `json:"numero,omitempty"`
	QRCode string `json:"qrcode,omitempty"` // data URL da imagem, só pareando
}

// estados traduz o connectionState da Evolution (open, connecting, close).
var estados = map[string]string{"open": "conectado", "connecting": "pareando", "close": "desconectado"}

// Conectar cria a instância (ou reconecta a que existe), aponta o webhook para o nm2 e devolve o QR.
// Doc: POST /instance/create, POST /webhook/set/{instance}, GET /instance/connect/{instance}.
func (m *Modulo) Conectar(ctx context.Context, tenantID pgtype.UUID) (Situacao, error) {
	segredo, err := aleatorio()
	if err != nil {
		return Situacao{}, err
	}
	inst, err := db.New(m.pool).GarantirInstancia(ctx, db.GarantirInstanciaParams{
		TenantID: tenantID, NomeInstancia: "nm2-" + tenantID.String(), SegredoWebhook: segredo,
	})
	if err != nil {
		return Situacao{}, fmt.Errorf("gravar instância: %w", err)
	}
	webhook := map[string]any{
		"enabled": true, "url": m.urlPublica + "/v1/webhooks/evolution/" + inst.SegredoWebhook,
		"byEvents": false, "base64": false, "events": []string{"MESSAGES_UPSERT", "CONNECTION_UPDATE"},
	}
	nome := url.PathEscape(inst.NomeInstancia)
	err = m.chamar(ctx, http.MethodGet, "/instance/connectionState/"+nome, nil, nil)
	switch {
	case errors.Is(err, ErrNaoEncontrada):
		var criada struct {
			QRCode struct {
				Base64 string `json:"base64"`
			} `json:"qrcode"`
		}
		corpo := map[string]any{"instanceName": inst.NomeInstancia, "qrcode": true, "integration": "WHATSAPP-BAILEYS", "webhook": webhook}
		if err := m.chamar(ctx, http.MethodPost, "/instance/create", corpo, &criada); err != nil {
			return Situacao{}, err
		}
		return Situacao{Estado: "pareando", QRCode: criada.QRCode.Base64}, nil
	case err != nil:
		return Situacao{}, err
	}
	if err := m.chamar(ctx, http.MethodPost, "/webhook/set/"+nome, map[string]any{"webhook": webhook}, nil); err != nil {
		return Situacao{}, err
	}
	return m.Situacao(ctx, tenantID)
}

// Situacao lê o estado na Evolution, grava o que mudou e traz o QR enquanto pareia.
// Evolution fora do ar: devolve o último estado gravado, sem QR.
func (m *Modulo) Situacao(ctx context.Context, tenantID pgtype.UUID) (Situacao, error) {
	q := db.New(m.pool)
	inst, err := q.Instancia(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Situacao{Estado: "nao_conectado"}, nil
	}
	if err != nil {
		return Situacao{}, fmt.Errorf("ler instância: %w", err)
	}
	s := Situacao{Estado: inst.Estado, Numero: inst.Numero}
	nome := url.PathEscape(inst.NomeInstancia)
	var estado struct {
		Instance struct {
			State string `json:"state"`
		} `json:"instance"`
	}
	if err := m.chamar(ctx, http.MethodGet, "/instance/connectionState/"+nome, nil, &estado); err != nil {
		slog.WarnContext(ctx, "evolution: estado", "erro", err)
		return s, nil
	}
	if novo, ok := estados[estado.Instance.State]; ok {
		s.Estado = novo
	}
	if s.Estado == "conectado" && s.Numero == "" {
		s.Numero = m.numero(ctx, inst.NomeInstancia)
	}
	if s.Estado == "pareando" {
		var qr struct {
			Base64 string `json:"base64"`
		}
		if err := m.chamar(ctx, http.MethodGet, "/instance/connect/"+nome, nil, &qr); err == nil {
			s.QRCode = qr.Base64
		}
	}
	if s.Estado != inst.Estado || s.Numero != inst.Numero {
		if err := q.GravarEstado(ctx, db.GravarEstadoParams{Estado: s.Estado, Numero: s.Numero, TenantID: tenantID}); err != nil {
			return Situacao{}, fmt.Errorf("gravar estado: %w", err)
		}
	}
	return s, nil
}

// numero lê o ownerJid da instância (GET /instance/fetchInstances); falhar só deixa o card sem número.
func (m *Modulo) numero(ctx context.Context, nome string) string {
	var lista []struct {
		OwnerJid string `json:"ownerJid"`
	}
	if err := m.chamar(ctx, http.MethodGet, "/instance/fetchInstances?instanceName="+url.QueryEscape(nome), nil, &lista); err != nil || len(lista) == 0 {
		return ""
	}
	return telefone(lista[0].OwnerJid)
}

// Desconectar sai do WhatsApp, apaga a instância na Evolution e a linha do escritório.
// Doc: DELETE /instance/logout/{instance}, DELETE /instance/delete/{instance}.
func (m *Modulo) Desconectar(ctx context.Context, tenantID pgtype.UUID) error {
	q := db.New(m.pool)
	inst, err := q.Instancia(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("ler instância: %w", err)
	}
	nome := url.PathEscape(inst.NomeInstancia)
	if err := m.chamar(ctx, http.MethodDelete, "/instance/logout/"+nome, nil, nil); err != nil {
		slog.WarnContext(ctx, "evolution: logout", "erro", err) // já desconectada: segue para apagar
	}
	if err := m.chamar(ctx, http.MethodDelete, "/instance/delete/"+nome, nil, nil); err != nil && !errors.Is(err, ErrNaoEncontrada) {
		return err
	}
	if err := q.ApagarInstancia(ctx, tenantID); err != nil {
		return fmt.Errorf("apagar instância: %w", err)
	}
	return nil
}

// telefone tira o sufixo do JID ("5511999999999@s.whatsapp.net" vira "5511999999999").
func telefone(jid string) string {
	n, _, _ := strings.Cut(jid, "@")
	n, _, _ = strings.Cut(n, ":") // ownerJid pode vir com o device: 5511...:12@s.whatsapp.net
	return n
}

func aleatorio() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("gerar segredo: %w", err)
	}
	return hex.EncodeToString(b), nil
}
