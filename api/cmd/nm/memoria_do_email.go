package main

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaximoDoEmail corta o e-mail gigante (newsletter, cadeia longa) antes de indexar.
const corpoMaximoDoEmail = 100_000

// memoriaDoEmail guarda cada e-mail novo do Gmail como material da base de conhecimento: o acervo do chat interno
// passa a responder por ele. Não é ligado a nenhum agente de atendimento, então o cliente nunca recebe trecho de
// e-mail. O nome leva o id do Gmail: a leitura repetida bate no nome único e não duplica.
func memoriaDoEmail(pool *pgxpool.Pool, base *conhecimento.Servico) func(context.Context, pgtype.UUID, microsoft.Email) {
	sp, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		sp = time.FixedZone("-03", -3*60*60)
	}
	return func(ctx context.Context, tenant pgtype.UUID, e microsoft.Email) {
		if strings.TrimSpace(e.Texto) == "" && strings.TrimSpace(e.Assunto) == "" {
			return
		}
		// a fonte precisa de um autor (criada_por): o admin mais antigo do escritório
		var admin pgtype.UUID
		if err := pool.QueryRow(ctx, `SELECT id FROM usuarios WHERE tenant_id = $1 AND papel = 'admin' AND ativo
			ORDER BY criado_em LIMIT 1`, tenant).Scan(&admin); err != nil {
			slog.WarnContext(ctx, "memoria do e-mail: sem admin para assinar a fonte", "tenant_id", tenant.String(), "erro", err)
			return
		}
		quando := e.RecebidoEm.In(sp).Format("02/01/2006 15:04")
		nome := cortar(fmt.Sprintf("E-mail %s · %s", quando, cortar(e.Assunto, 60)), 100) + " · " + cortar(strings.TrimPrefix(e.ID, "gmail:"), 16)
		texto := cortar(fmt.Sprintf("E-mail recebido em %s\nDe: %s\nAssunto: %s\n\n%s", quando, e.Remetente, e.Assunto, e.Texto), corpoMaximoDoEmail)
		_, err := base.Criar(ctx, sessao.Identidade{TenantID: tenant, UsuarioID: admin}, nome, "documento", texto)
		if _, repetido := conhecimento.MotivoDaRecusa(err); err != nil && !repetido {
			slog.WarnContext(ctx, "memoria do e-mail: não guardou", "tenant_id", tenant.String(), "erro", err)
		}
	}
}

// cortar limita o texto a n caracteres.
func cortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
