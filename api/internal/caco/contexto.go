package caco

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// MaxPorSecao corta cada seção do contexto para o texto do modelo ficar curto (spec 078).
const MaxPorSecao = 15

// Fontes são as leituras dos módulos donos, já em linhas de texto; a ligação fica em cmd/nm/caco_contexto.go.
// Emails pode ser nil (Gmail desligado) e devolve nil, nil quando o tenant não conectou.
type Fontes struct {
	Prazos     func(ctx context.Context, tenant pgtype.UUID, ate time.Time) ([]string, error)
	Atrasadas  func(ctx context.Context, quem sessao.Identidade) ([]string, error)
	Reunioes   func(ctx context.Context, tenant pgtype.UUID, de, ate time.Time) ([]string, error)
	Pendencias func(ctx context.Context, tenant pgtype.UUID) ([]string, error)
	Emails     func(ctx context.Context, tenant pgtype.UUID, desde time.Time) ([]string, error)
	Memorias   func(ctx context.Context, a Alvo) ([]string, error)
}

var fusoSP = func() *time.Location {
	l, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.FixedZone("BRT", -3*3600)
	}
	return l
}()

// Contexto monta o texto da rodada; uma fonte que falha vira aviso no log e a rodada segue com as outras.
// Vazio é escritório sem nada pendente: a rodada pula sem chamar o modelo (spec 101, cenário 14).
func (f Fontes) Contexto(ctx context.Context, a Alvo, agora time.Time) (string, error) {
	hoje := agora.In(fusoSP)
	ini := time.Date(hoje.Year(), hoje.Month(), hoje.Day(), 0, 0, 0, 0, fusoSP)
	secoes := []struct {
		titulo string
		ler    func() ([]string, error)
	}{
		{"Prazos dos próximos 3 dias", func() ([]string, error) { return f.Prazos(ctx, a.Tenant, ini.AddDate(0, 0, 4)) }},
		{"Tarefas atrasadas", func() ([]string, error) { return f.Atrasadas(ctx, a.Leitor()) }},
		{"Reuniões de hoje", func() ([]string, error) { return f.Reunioes(ctx, a.Tenant, ini, ini.AddDate(0, 0, 1)) }},
		{"Pendências abertas das pastas", func() ([]string, error) { return f.Pendencias(ctx, a.Tenant) }},
		{"E-mails não lidos desde a última rodada", func() ([]string, error) {
			// a caixa do escritório é da administração, como em Conexões e no agente de E-mail; a rodada avisa um admin
			if f.Emails == nil || a.Papel != "" && !a.Papel.Alcanca(sessao.Admin) {
				return nil, nil
			}
			return f.Emails(ctx, a.Tenant, agora.Add(-Intervalo))
		}},
		{"Pendências e combinados que você lembra", func() ([]string, error) { return f.Memorias(ctx, a) }},
	}
	var b strings.Builder
	for _, s := range secoes {
		linhas, err := s.ler()
		if err != nil {
			slog.WarnContext(ctx, "caco.contexto.fonte", "tenant_id", a.Tenant.String(), "secao", s.titulo, "erro", err)
			continue
		}
		if len(linhas) == 0 {
			continue
		}
		if len(linhas) > MaxPorSecao {
			linhas = linhas[:MaxPorSecao]
		}
		b.WriteString("## " + s.titulo + "\n- " + strings.Join(linhas, "\n- ") + "\n\n")
	}
	return strings.TrimSpace(b.String()), nil
}
