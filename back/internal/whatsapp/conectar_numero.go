package whatsapp

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/back/internal/whatsapp/internal/db"
)

// ErrNumeroJaConectado é o número que já tem canal, neste ou noutro escritório: nada gravado.
var ErrNumeroJaConectado = errors.New("número do whatsapp já conectado")

// PedidoNumero é o cadastro manual que o admin preenche (spec 030, item 16, decisão de 05/11).
type PedidoNumero struct {
	WabaID        string
	PhoneNumberID string
	Token         string
}

// NumeroConectado volta uma vez só: o caminho e o verify token do webhook não ficam guardados em claro.
type NumeroConectado struct {
	NumeroExibido  string `json:"numeroExibido"`
	WebhookCaminho string `json:"webhookCaminho"`
	VerifyToken    string `json:"verifyToken"`
}

// ConectarNumero confere na Graph API que o número é da conta e que o token a lê, e só então grava o canal, com o
// token cifrado. A Meta é chamada antes de qualquer transação. O número não é registrado na Meta por aqui.
func (e *Envio) ConectarNumero(ctx context.Context, tenantID pgtype.UUID, p PedidoNumero) (NumeroConectado, error) {
	exibido, err := e.numeroDaConta(ctx, p)
	if err != nil {
		return NumeroConectado{}, fmt.Errorf("conferir número na meta: %w", err)
	}
	cifrado, err := e.cifra.Cifrar([]byte(p.Token), tenantID.Bytes[:])
	if err != nil {
		return NumeroConectado{}, fmt.Errorf("cifrar token do whatsapp: %w", err)
	}
	caminho, verify := rand.Text(), rand.Text()
	_, err = db.New(e.pool).CadastrarCanal(ctx, db.CadastrarCanalParams{
		TenantID: tenantID, WabaID: p.WabaID, PhoneNumberID: p.PhoneNumberID,
		TokenHash: meta.HashToken(caminho), VerifyTokenHash: meta.HashToken(verify),
		NumeroExibido: pgtype.Text{String: exibido, Valid: exibido != ""}, TokenCifrado: cifrado,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return NumeroConectado{}, ErrNumeroJaConectado
	}
	if err != nil {
		return NumeroConectado{}, fmt.Errorf("cadastrar canal do whatsapp: %w", err)
	}
	slog.InfoContext(ctx, "conexao.numero_conectado.v1", "canal", "whatsapp", "tenant_id", tenantID.String())
	return NumeroConectado{NumeroExibido: exibido, WebhookCaminho: "/webhooks/whatsapp/" + caminho, VerifyToken: verify}, nil
}

type numerosDaConta struct {
	Data []struct {
		ID            string `json:"id"`
		NumeroExibido string `json:"display_phone_number"`
	} `json:"data"`
}

// numeroDaConta lista os números da WABA (GET /{waba-id}/phone_numbers) e devolve o exibido do número pedido.
// Token recusado ou número fora da conta: meta.ErrTokenRecusado ou meta.ErrTokenOutraConta; rede ou 5xx: meta.ErrMetaFora.
func (e *Envio) numeroDaConta(ctx context.Context, p PedidoNumero) (string, error) {
	ctx, cancelar := context.WithTimeout(ctx, meta.PrazoEnvio)
	defer cancelar()
	endereco := e.base + "/" + url.PathEscape(p.WabaID) + "/phone_numbers?fields=id,display_phone_number&limit=100"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endereco, nil)
	if err != nil {
		return "", fmt.Errorf("montar consulta dos números: %w", err)
	}
	meta.Bearer(req, p.Token)
	var resp numerosDaConta
	if err := meta.Chamar(e.http, req, &resp); err != nil {
		if recusa, ok := errors.AsType[*meta.ErroEnvio](err); ok {
			if recusa.Status >= http.StatusInternalServerError || recusa.Status == http.StatusTooManyRequests {
				return "", fmt.Errorf("%w: http %d", meta.ErrMetaFora, recusa.Status)
			}
			return "", meta.ErrTokenRecusado
		}
		return "", fmt.Errorf("%w: %w", meta.ErrMetaFora, err)
	}
	for _, n := range resp.Data {
		if n.ID == p.PhoneNumberID {
			return n.NumeroExibido, nil
		}
	}
	return "", meta.ErrTokenOutraConta
}
