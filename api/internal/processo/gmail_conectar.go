package processo

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

const (
	validadeStateGmail = 10 * time.Minute
	prazoGmail         = 30 * time.Second
)

var (
	errGmailDesligado = errors.New("gmail sem credencial do google configurada")
	errStateGmail     = errors.New("state do gmail inválido")
)

// EstadoGmail é o GET /v1/conexoes/gmail.
type EstadoGmail struct {
	Configurada bool    `json:"configurada"`
	Conectada   bool    `json:"conectada"`
	Endereco    *string `json:"endereco,omitempty"`
	Erro        *string `json:"erro,omitempty"`
}

// VerGmail diz se o servidor tem o app do Google e se o escritório conectou a conta.
func (m *Modulo) VerGmail(ctx context.Context, tenantID pgtype.UUID) (EstadoGmail, error) {
	out := EstadoGmail{Configurada: m.gmail != nil}
	c, err := db.New(m.pool).LerContaGmail(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, fmt.Errorf("ler conta do gmail: %w", err)
	}
	out.Conectada, out.Endereco = true, &c.Endereco
	if c.Erro.Valid {
		out.Erro = &c.Erro.String
	}
	return out, nil
}

// AutorizarGmail devolve a URL de consentimento com o state assinado pela sessão.
func (m *Modulo) AutorizarGmail(quem sessao.Identidade) (string, error) {
	if m.gmail == nil {
		return "", errGmailDesligado
	}
	validade := strconv.FormatInt(time.Now().Add(validadeStateGmail).Unix(), 10)
	return m.gmail.URLAutorizacao(validade + "." + m.macGmail(quem, validade)), nil
}

// state = validade.HMAC(sessão, tenant, validade): outra sessão ou o prazo vencido o invalida.
func (m *Modulo) macGmail(quem sessao.Identidade, validade string) string {
	h := hmac.New(sha256.New, m.chave)
	h.Write(quem.SessaoID.Bytes[:])
	h.Write(quem.TenantID.Bytes[:])
	h.Write([]byte(validade))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

func (m *Modulo) conferirStateGmail(quem sessao.Identidade, state string) error {
	validade, mac, ok := strings.Cut(state, ".")
	if !ok || !hmac.Equal([]byte(mac), []byte(m.macGmail(quem, validade))) {
		return errStateGmail
	}
	if ate, err := strconv.ParseInt(validade, 10, 64); err != nil || time.Now().Unix() > ate {
		return errStateGmail
	}
	return nil
}

// ConectarGmail troca o code, grava o token cifrado e, na conta nova, o historyId atual; a reconectada segue de onde parou.
func (m *Modulo) ConectarGmail(ctx context.Context, tenantID pgtype.UUID, code string) error {
	if m.gmail == nil {
		return errGmailDesligado
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoGmail)
	defer cancelar()
	token, err := m.gmail.Trocar(ctx, code)
	if err != nil {
		return err
	}
	cx, err := m.gmail.Caixa(ctx, token)
	if err != nil {
		return err
	}
	endereco, historyID, err := cx.Perfil(ctx)
	if err != nil {
		return err
	}
	cifrado, err := m.cifra.Cifrar(token, tenantID.Bytes[:])
	if err != nil {
		return fmt.Errorf("cifrar token do gmail: %w", err)
	}
	err = db.New(m.pool).SalvarContaGmail(ctx, db.SalvarContaGmailParams{TenantID: tenantID, Endereco: endereco, TokenCifrado: cifrado, HistoryID: historyID})
	if err != nil {
		return fmt.Errorf("gravar conta do gmail: %w", err)
	}
	slog.InfoContext(ctx, "gmail conectado", "tenant_id", tenantID.String(), "endereco", "***@"+dominio(endereco))
	return nil
}

// DesconectarGmail apaga o token; a leitura para na próxima rodada.
func (m *Modulo) DesconectarGmail(ctx context.Context, tenantID pgtype.UUID) error {
	if err := db.New(m.pool).ApagarContaGmail(ctx, tenantID); err != nil {
		return fmt.Errorf("apagar conta do gmail: %w", err)
	}
	return nil
}
