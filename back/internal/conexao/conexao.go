// Package conexao junta, para a tela Conexões (spec 007), a situação do WhatsApp, do Instagram, do Outlook e do
// Google Agenda. Não tem tabela: cada módulo dono responde pela sua situação (decisão 003).
package conexao

import (
	"context"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agenda"
	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/back/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

// Canal é o WhatsApp ou o Instagram: quem lê a situação e troca o token (módulos whatsapp e instagram).
type Canal interface {
	Situacao(ctx context.Context, tenantID pgtype.UUID) (meta.Situacao, error)
	TrocarToken(ctx context.Context, tenantID pgtype.UUID, token string) error
}

// Conversas diz quando chegou a última mensagem de um canal (módulo conversa).
type Conversas interface {
	UltimaEntrada(ctx context.Context, tenantID pgtype.UUID, canal string) (time.Time, error)
}

// Email é a caixa do Outlook (módulo processo).
type Email interface {
	SituacaoEmail(ctx context.Context, tenantID pgtype.UUID) (processo.SituacaoEmail, error)
	Conectar(ctx context.Context, tenantID pgtype.UUID, endereco string, tok microsoft.Token) error
}

// Agenda é o Google Agenda (módulo agenda).
type Agenda interface {
	VerAgenda(ctx context.Context, tenantID pgtype.UUID) (agenda.Estado, error)
}

// LoginMicrosoft é o login por código; nil quando falta MICROSOFT_CLIENT_ID (as rotas do Outlook dão 503).
type LoginMicrosoft interface {
	IniciarLogin(ctx context.Context) (microsoft.Codigo, error)
	EsperarLogin(ctx context.Context, codigo microsoft.Codigo) (microsoft.Token, string, error)
}

// Modulo é a porta pública das Conexões.
type Modulo struct {
	whatsapp  Canal
	instagram Canal
	conversas Conversas
	email     Email
	agenda    Agenda
	login     LoginMicrosoft
	agora     func() time.Time

	mu     sync.Mutex
	logins map[pgtype.UUID]*loginOutlook // login do Outlook em andamento ou terminado, por escritório (só em memória)
}

// Dependencias é tudo de que o módulo precisa; o main liga os módulos donos.
type Dependencias struct {
	WhatsApp, Instagram Canal
	Conversas           Conversas
	Email               Email
	Agenda              Agenda
	Login               LoginMicrosoft
}

// New monta o módulo.
func New(d Dependencias) *Modulo {
	return &Modulo{
		whatsapp: d.WhatsApp, instagram: d.Instagram, conversas: d.Conversas, email: d.Email, agenda: d.Agenda,
		login: d.Login, agora: time.Now, logins: map[pgtype.UUID]*loginOutlook{},
	}
}
