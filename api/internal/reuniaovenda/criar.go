package reuniaovenda

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Nova é o corpo de criarReuniaoVenda.
type Nova struct {
	Titulo      string     `json:"titulo"`
	Inicio      *time.Time `json:"inicio"`
	LinkReuniao *string    `json:"linkReuniao"`
}

// Criar grava a reunião do contato do tenant; contato de outro tenant é ErrNaoEncontrada.
func Criar(ctx context.Context, b Banco, quem sessao.Identidade, contato pgtype.UUID, n Nova) (Reuniao, error) {
	n.Titulo = strings.TrimSpace(n.Titulo)
	if n.Titulo == "" || len([]rune(n.Titulo)) > 200 ||
		(n.LinkReuniao != nil && (!strings.HasPrefix(*n.LinkReuniao, "https://") || len(*n.LinkReuniao) > 500)) {
		return Reuniao{}, ErrInvalido
	}
	r, err := ler(b.QueryRow(ctx, `INSERT INTO reunioes_venda (tenant_id, contato_id, titulo, inicio, link_reuniao, criado_por)
		SELECT $1, c.id, $3, $4, $5, $6 FROM contatos c WHERE c.tenant_id = $1 AND c.id = $2
		RETURNING `+colunas, quem.TenantID, contato, n.Titulo, n.Inicio, n.LinkReuniao, quem.UsuarioID))
	if err != nil && !errors.Is(err, ErrNaoEncontrada) {
		return r, fmt.Errorf("criar reunião de venda: %w", err)
	}
	return r, err
}

