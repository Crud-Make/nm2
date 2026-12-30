package acervo

import (
	"context"
	"errors"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// HistoricoDoClienteBase lê o que o NM tem de um cliente pelo nome, CPF ou CNJ, com a visão de quem pede e já mascarado
// (spec 115, item 14b); devolve ErrClienteNaoEncontrado quando nenhuma pasta bate. Os homônimos voltam no resultado.
type HistoricoDoClienteBase func(ctx context.Context, quem sessao.Identidade, cliente string) (any, error)

// ErrClienteNaoEncontrado é o termo que não bate com nenhuma pasta do escritório.
var ErrClienteNaoEncontrado = errors.New("acervo: cliente não encontrado")
