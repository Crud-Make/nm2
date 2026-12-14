package chat

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// maxCorpoMencao é o começo do texto que vai no corpo do aviso (spec 070, item 10).
const maxCorpoMencao = 120

// mencao é o aviso a abrir na mesma transação da mensagem: título e corpo prontos, sem nada no log.
type mencao struct {
	titulo, corpo string
}

// mencaoDe monta o aviso de menção quando a mensagem marca alguém além do autor; nil sem ninguém a avisar. A Central é
// do escritório, então o título diz quem marcou e quem foi marcado, como o tarefa_mencao.
func mencaoDe(ctx context.Context, b Banco, nomes Nomes, quem sessao.Identidade, conversa pgtype.UUID, pr preparo) (*mencao, error) {
	marcados := make([]string, 0, len(pr.p.Mencionados))
	for _, id := range pr.p.Mencionados {
		if id != quem.UsuarioID {
			marcados = append(marcados, pr.nomes[id])
		}
	}
	if len(marcados) == 0 {
		return nil, nil
	}
	slices.Sort(marcados)
	c, err := Ver(ctx, b, nomes, quem, conversa)
	if err != nil {
		return nil, fmt.Errorf("conversa da menção: %w", err)
	}
	onde := c.Nome
	if c.Tipo == "direta" {
		onde = "uma conversa direta"
	}
	return &mencao{titulo: pr.autor + " marcou " + strings.Join(marcados, ", ") + " em " + onde,
		corpo: comecoDoTexto(pr.p.Texto)}, nil
}

// avisarMencao troca o aviso aberto da conversa pelo da menção nova.
func avisarMencao(ctx context.Context, tx pgx.Tx, tenant, conversa pgtype.UUID, m *mencao) error {
	if m == nil {
		return nil
	}
	err := aviso.Trocar(ctx, tx, aviso.Novo{TenantID: tenant, Tipo: aviso.ChatMencao, Gravidade: aviso.Informacao,
		Titulo: m.titulo, Corpo: m.corpo, RefTipo: "chat_conversa", RefID: conversa})
	return embrulhar("avisar menção", err)
}

// comecoDoTexto corta o texto em maxCorpoMencao runas, entre aspas.
func comecoDoTexto(texto string) string {
	r := []rune(strings.TrimSpace(texto))
	if len(r) > maxCorpoMencao {
		return "“" + strings.TrimSpace(string(r[:maxCorpoMencao])) + "…”"
	}
	return "“" + string(r) + "”"
}
