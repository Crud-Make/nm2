package tarefa

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// tokenDoPedido é o token que uma rota usa: o digitado no corpo ou, sem ele, o cadastrado pelo administrador.
type tokenDoPedido struct {
	texto      string
	cadastrado bool
}

// tokenOpcionalValido aceita o corpo sem token; o presente segue a regra do contrato (vazio é 400).
func tokenOpcionalValido(t *string) bool { return t == nil || tokenValido(*t) }

// escolherToken decifra o cadastrado quando o corpo não traz token; sem cadastro é errSemCadastro (422 sem_token).
func (im Importacoes) escolherToken(ctx context.Context, tenant pgtype.UUID, corpo *string) (tokenDoPedido, error) {
	if corpo != nil {
		return tokenDoPedido{texto: strings.TrimSpace(*corpo)}, nil
	}
	l, err := db.New(im.Banco).TokenDaConexaoClickUp(ctx, tenant)
	if errors.Is(err, pgx.ErrNoRows) {
		return tokenDoPedido{}, errSemCadastro
	}
	if err != nil {
		return tokenDoPedido{}, fmt.Errorf("buscar token do ClickUp: %w", err)
	}
	return im.decifrarCadastrado(ctx, tenant, l.TokenCifrado)
}

// decifrarCadastrado: o que não decifra (CHAVE_CIFRA trocada) vale como sem cadastro, para o administrador cadastrar de novo.
func (im Importacoes) decifrarCadastrado(ctx context.Context, tenant pgtype.UUID, cifrado []byte) (tokenDoPedido, error) {
	texto, err := im.Cifra.Decifrar(cifrado, tenant.Bytes[:])
	if err != nil {
		slog.ErrorContext(ctx, "clicknm: o token cadastrado do ClickUp não decifra", "tenant_id", tenant.String(), "erro", err)
		return tokenDoPedido{}, errSemCadastro
	}
	return tokenDoPedido{texto: string(texto), cadastrado: true}, nil
}

// tokenParaRetomar: o digitado; sem ele, o cadastrado se a importação está sem token ou se ele foi cadastrado depois
// dela (o novo vale mais). nil = segue com o que a importação guarda.
func (im Importacoes) tokenParaRetomar(ctx context.Context, tenant pgtype.UUID, atual Importacao, corpo *string) (*tokenDoPedido, error) {
	if corpo == nil && atual.TemToken {
		l, err := db.New(im.Banco).TokenDaConexaoClickUp(ctx, tenant)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !l.CadastradaEm.Time.After(atual.CriadaEm)) {
			return nil, nil
		}
		if err != nil {
			return nil, fmt.Errorf("buscar token do ClickUp: %w", err)
		}
	}
	t, err := im.escolherToken(ctx, tenant, corpo)
	return &t, err
}

// cifradoParaGuardar devolve, na transação, o que a importação guarda: o digitado cifrado, ou a cópia do cadastrado,
// relido com trava para não ressuscitar um token removido no meio do caminho.
func (im Importacoes) cifradoParaGuardar(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, t tokenDoPedido) ([]byte, error) {
	if t.cadastrado {
		cifrado, err := db.New(tx).TravarTokenDaConexaoClickUp(ctx, tenant)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errSemCadastro
		}
		if err != nil {
			return nil, fmt.Errorf("copiar token do ClickUp: %w", err)
		}
		return cifrado, nil
	}
	cifrado, err := im.Cifra.Cifrar([]byte(t.texto), tenant.Bytes[:])
	if err != nil {
		return nil, fmt.Errorf("cifrar token: %w", err)
	}
	return cifrado, nil
}
