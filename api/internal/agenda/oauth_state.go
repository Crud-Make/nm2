package agenda

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const validadeState = 10 * time.Minute

// assinar liga o state à sessão: HMAC(sessão, validade). Outra sessão ou o prazo vencido o invalida.
func (m *Modulo) assinar(sessaoID pgtype.UUID) string {
	validade := strconv.FormatInt(m.agora().Add(validadeState).Unix(), 10)
	return validade + "." + m.mac(sessaoID, validade)
}

func (m *Modulo) mac(sessaoID pgtype.UUID, validade string) string {
	h := hmac.New(sha256.New, m.chave)
	h.Write(sessaoID.Bytes[:])
	h.Write([]byte(validade))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

func (m *Modulo) conferir(sessaoID pgtype.UUID, state string) error {
	validade, mac, ok := strings.Cut(state, ".")
	if !ok || !hmac.Equal([]byte(mac), []byte(m.mac(sessaoID, validade))) {
		return ErrStateInvalido
	}
	ate, err := strconv.ParseInt(validade, 10, 64)
	if err != nil || m.agora().Unix() > ate {
		return ErrStateInvalido
	}
	return nil
}

// URLConexao é para onde o admin vai autorizar no Google.
func (m *Modulo) URLConexao(quem sessao.Identidade) string {
	return m.google.URLAutorizacao(m.assinar(quem.SessaoID))
}

// ConcluirConexao confere o state, troca o code e grava o token cifrado com o tenant como dado associado.
func (m *Modulo) ConcluirConexao(ctx context.Context, quem sessao.Identidade, state, code string) error {
	if err := m.conferir(quem.SessaoID, state); err != nil {
		return err
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoGoogle)
	defer cancelar()
	token, err := m.google.Trocar(ctx, code)
	if err != nil {
		return fmt.Errorf("trocar code: %w", err)
	}
	cifrado, err := m.cifra.Cifrar(token, quem.TenantID.Bytes[:])
	if err != nil {
		return fmt.Errorf("cifrar token: %w", err)
	}
	err = db.New(m.pool).ConectarAgenda(ctx, db.ConectarAgendaParams{TenantID: quem.TenantID, TokenCifrado: cifrado, ConectadaPor: quem.UsuarioID})
	if err != nil {
		return fmt.Errorf("gravar agenda: %w", err)
	}
	slog.InfoContext(ctx, "agenda.conectada.v1", "tenant", quem.TenantID.String())
	return nil
}
