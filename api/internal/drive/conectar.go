package drive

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

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/drive/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const (
	validadeState = 10 * time.Minute
	prazoGoogle   = 30 * time.Second
)

var errState = errors.New("state do drive inválido")

// Autorizar devolve a URL de consentimento com o state assinado pela sessão.
func (m *Modulo) Autorizar(quem sessao.Identidade) (string, error) {
	if m.google == nil {
		return "", errDesligado
	}
	validade := strconv.FormatInt(time.Now().Add(validadeState).Unix(), 10)
	return m.google.URLAutorizacao(validade + "." + m.mac(quem, validade)), nil
}

// state = validade.HMAC(sessão, tenant, validade): outra sessão ou o prazo vencido o invalida.
func (m *Modulo) mac(quem sessao.Identidade, validade string) string {
	h := hmac.New(sha256.New, m.chave)
	h.Write(quem.SessaoID.Bytes[:])
	h.Write(quem.TenantID.Bytes[:])
	h.Write([]byte(validade))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

func (m *Modulo) conferirState(quem sessao.Identidade, state string) error {
	validade, mac, ok := strings.Cut(state, ".")
	if !ok || !hmac.Equal([]byte(mac), []byte(m.mac(quem, validade))) {
		return errState
	}
	if ate, err := strconv.ParseInt(validade, 10, 64); err != nil || time.Now().Unix() > ate {
		return errState
	}
	return nil
}

// Conectar troca o code, lê o e-mail da conta e grava o token cifrado; a importação começa na próxima rodada.
func (m *Modulo) Conectar(ctx context.Context, tenantID pgtype.UUID, code string) error {
	if m.google == nil {
		return errDesligado
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoGoogle)
	defer cancelar()
	token, err := m.google.Trocar(ctx, code)
	if err != nil {
		return err
	}
	p, err := m.google.Pasta(ctx, token)
	if err != nil {
		return err
	}
	endereco, err := p.Endereco(ctx)
	if err != nil {
		return err
	}
	cifrado, err := m.cifra.Cifrar(token, tenantID.Bytes[:])
	if err != nil {
		return fmt.Errorf("cifrar token do drive: %w", err)
	}
	if err := db.New(m.pool).SalvarConta(ctx, db.SalvarContaParams{TenantID: tenantID, Endereco: endereco, TokenCifrado: cifrado}); err != nil {
		return fmt.Errorf("gravar conta do drive: %w", err)
	}
	slog.InfoContext(ctx, "drive conectado", "tenant_id", tenantID.String(), "endereco", "***@"+dominio(endereco))
	return nil
}
