package conexao

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/microsoft"
)

// Situações do login do Outlook (contrato).
const (
	LoginAguardando = "aguardando"
	LoginConectado  = "conectado"
	LoginVencido    = "vencido"
	LoginErro       = "erro"
)

// prazoLogin: o código da Microsoft vale ~15 min; esperar mais não adianta. prazoPedido limita só o pedido do código.
const (
	prazoLogin  = 15 * time.Minute
	prazoPedido = 15 * time.Second
	prazoGravar = 15 * time.Second
)

// ErroSemMicrosoft é o servidor sem MICROSOFT_CLIENT_ID: o login não pode começar (503).
var ErroSemMicrosoft = errors.New("login da Microsoft não configurado")

// ErroMicrosoftFora é o login da Microsoft que não respondeu ao pedir o código (503).
var ErroMicrosoftFora = errors.New("login da Microsoft fora do ar")

// Login é o que a tela mostra do login por código.
type Login struct {
	Situacao string
	Codigo   string
	Link     string
	Email    string
}

// loginOutlook é o login de um escritório. Vive só em memória: reiniciar o servidor perde o que estava
// aguardando, e a tela mostra "vencido, gerar outro". Um por escritório; novo login substitui o terminado.
type loginOutlook struct {
	Login
	expira time.Time
}

// IniciarOutlook pede o código à Microsoft e espera a pessoa entrar em segundo plano (goroutine, 15 min).
// Com um login ainda aguardando, devolve o mesmo código em vez de abrir outro.
func (m *Modulo) IniciarOutlook(ctx context.Context, tenantID pgtype.UUID) (Login, error) {
	if m.login == nil {
		return Login{}, ErroSemMicrosoft
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if l, ok := m.logins[tenantID]; ok && l.Situacao == LoginAguardando && m.agora().Before(l.expira) {
		return l.Login, nil
	}
	ctxPedido, cancelar := context.WithTimeout(ctx, prazoPedido)
	defer cancelar()
	codigo, err := m.login.IniciarLogin(ctxPedido)
	if err != nil {
		return Login{}, fmt.Errorf("%w: %w", ErroMicrosoftFora, err)
	}
	l := &loginOutlook{
		Login:  Login{Situacao: LoginAguardando, Codigo: codigo.CodigoUsuario, Link: codigo.Link},
		expira: m.agora().Add(prazoLogin),
	}
	m.logins[tenantID] = l
	// O pedido HTTP acaba antes da pessoa entrar: o contexto da espera não herda o cancelamento dele.
	go m.esperarOutlook(context.WithoutCancel(ctx), tenantID, l, codigo)
	return l.Login, nil
}

func (m *Modulo) esperarOutlook(ctx context.Context, tenantID pgtype.UUID, l *loginOutlook, codigo microsoft.Codigo) {
	ctx, cancelar := context.WithTimeout(ctx, prazoLogin)
	defer cancelar()
	tok, endereco, err := m.login.EsperarLogin(ctx, codigo)
	if err == nil {
		gravar, parar := context.WithTimeout(context.WithoutCancel(ctx), prazoGravar)
		defer parar()
		err = m.email.Conectar(gravar, tenantID, endereco, tok)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	switch {
	case err == nil:
		l.Situacao, l.Email = LoginConectado, endereco
		slog.InfoContext(ctx, "outlook conectado pela tela", "tenant_id", tenantID.String())
	case errors.Is(err, context.DeadlineExceeded):
		l.Situacao = LoginVencido
	default:
		l.Situacao = LoginErro
		slog.WarnContext(ctx, "login do outlook falhou", "tenant_id", tenantID.String(), "erro", err)
	}
}

// SituacaoOutlook devolve o login em andamento. Sem login na memória (servidor reiniciado), a caixa já ligada
// vale como conectado; senão a tela mostra "vencido" e oferece gerar outro código.
func (m *Modulo) SituacaoOutlook(ctx context.Context, tenantID pgtype.UUID) (Login, error) {
	m.mu.Lock()
	l, ok := m.logins[tenantID]
	if ok {
		copia := l.Login
		if copia.Situacao == LoginAguardando && !m.agora().Before(l.expira) {
			copia = Login{Situacao: LoginVencido}
		}
		m.mu.Unlock()
		return copia, nil
	}
	m.mu.Unlock()
	s, err := m.email.SituacaoEmail(ctx, tenantID)
	if err != nil {
		return Login{}, err
	}
	if s.Endereco != "" {
		return Login{Situacao: LoginConectado, Email: s.Endereco}, nil
	}
	return Login{Situacao: LoginVencido}, nil
}
