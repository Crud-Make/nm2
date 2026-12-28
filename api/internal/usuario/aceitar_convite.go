package usuario

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

// errConviteMorto cobre vencido, usado e desconhecido: a resposta não diz qual (spec 040, item 9).
var errConviteMorto = errors.New("convite vencido, usado ou desconhecido")

const msgConviteMorto = "Este convite não vale mais. Peça outro ao administrador."

// tamanhoMaxToken corta token absurdo antes do hash; o de verdade tem 43 caracteres.
const tamanhoMaxToken = 128

type pedidoAceite struct {
	Token string `json:"token"`
	Senha string `json:"senha"`
}

// contaNova é quem o aceite criou, já com a sessão aberta.
type contaNova struct {
	token     string
	tenantID  pgtype.UUID
	usuarioID pgtype.UUID
}

// aceitarConvite responde POST /v1/convites/aceitar: cria a conta, gasta o convite e abre a sessão (spec 002).
func (m *Modulo) aceitarConvite(w http.ResponseWriter, r *http.Request) {
	var p pedidoAceite
	if !lerJSON(w, r, &p) {
		return
	}
	c, err := m.aceitar(r.Context(), p.Token, p.Senha, ipDe(r))
	switch {
	case errors.Is(err, errConviteMorto):
		sessao.Problema(w, http.StatusGone, msgConviteMorto)
	case errors.Is(err, ErrSenhaFraca):
		sessao.Problema(w, http.StatusUnprocessableEntity, "A senha precisa ter de 8 a 128 caracteres e ser diferente do email")
	case errors.Is(err, ErrEmailEmUso):
		sessao.Problema(w, http.StatusConflict, "Já existe uma conta com esse email")
	case err != nil:
		slog.ErrorContext(r.Context(), "convite: aceitar", "erro", err) // sem token nem e-mail no log
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	default:
		sessao.GravarCookie(w, c.token, prazoSessao)
		m.responderEu(r.Context(), w, c.tenantID, c.usuarioID)
	}
}

// aceitar acha o convite pelo SHA-256 do token (a busca por hash dispensa comparar o token em si) e só então
// gasta o argon2; a conta, o uso do convite e a sessão nascem numa transação só.
func (m *Modulo) aceitar(ctx context.Context, token, senha, ip string) (contaNova, error) {
	var c contaNova
	if token == "" || len(token) > tamanhoMaxToken {
		return c, errConviteMorto
	}
	hash := sessao.HashToken(token)
	email, err := db.New(m.pool).ConviteValido(ctx, hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, errConviteMorto
	}
	if err != nil {
		return c, fmt.Errorf("ler convite: %w", err)
	}
	if senhaFraca(senha, email) {
		return c, ErrSenhaFraca
	}
	senhaHash, err := m.gerarHashLimitado(ctx, senha)
	if err != nil {
		return c, err
	}
	c.token = novoToken()
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		return gastarConvite(ctx, db.New(tx), hash, senhaHash, ip, &c)
	})
	return c, err
}

// gastarConvite marca o convite usado, cria o usuário e a sessão; qualquer falha desfaz as três.
func gastarConvite(ctx context.Context, q *db.Queries, hash []byte, senhaHash, ip string, c *contaNova) error {
	conv, err := q.UsarConvite(ctx, hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return errConviteMorto // outro aceite levou antes ou venceu no meio
	}
	if err != nil {
		return fmt.Errorf("usar convite: %w", err)
	}
	c.tenantID = conv.TenantID
	c.usuarioID, err = q.CriarUsuario(ctx, db.CriarUsuarioParams{
		TenantID: conv.TenantID, Email: conv.Email, Nome: conv.Nome, Papel: conv.Papel, SenhaHash: senhaHash,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrEmailEmUso // a conta nasceu por outro caminho depois do convite
	}
	if err != nil {
		return fmt.Errorf("criar usuário do convite: %w", err)
	}
	_, err = q.CriarSessao(ctx, db.CriarSessaoParams{
		TenantID: conv.TenantID, UsuarioID: c.usuarioID, SenhaHash: senhaHash, TokenHash: sessao.HashToken(c.token), Ip: ip,
	})
	if err != nil {
		return fmt.Errorf("criar sessão do convite: %w", err)
	}
	return nil
}

// gerarHashLimitado divide com o login a vaga do argon2, para o aceite em rajada não esgotar a memória.
func (m *Modulo) gerarHashLimitado(ctx context.Context, senha string) (string, error) {
	select {
	case m.argon <- struct{}{}:
	case <-ctx.Done():
		return "", fmt.Errorf("esperar vez do argon2: %w", ctx.Err())
	}
	defer func() { <-m.argon }()
	return gerarHash(senha), nil
}
