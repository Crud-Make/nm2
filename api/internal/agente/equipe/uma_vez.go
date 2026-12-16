package equipe

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Feitas guarda o resultado de cada escrita de ferramenta do pedido em andamento (o Orquestrador a liga por pedido):
// o job repetido devolve o que a primeira tentativa gravou, sem escrever de novo.
type Feitas interface {
	Buscar(ctx context.Context, chave string) (json.RawMessage, bool, error)
	Gravar(ctx context.Context, chave string, resultado json.RawMessage) error
}

type chaveFeitas struct{}

// ComFeitas liga as escritas das ferramentas ao pedido; sem ela, UmaVez só escreve.
func ComFeitas(ctx context.Context, f Feitas) context.Context {
	return context.WithValue(ctx, chaveFeitas{}, f)
}

// UmaVez roda a escrita da chamada uma vez por pedido, ferramenta e argumentos (JSON normalizado): na repetição devolve
// o resultado da primeira vez. Erro não é guardado, para a repetição tentar de novo.
func UmaVez[T any](ctx context.Context, c ia.Chamada, escrever func() (T, error)) (T, error) {
	f, ok := ctx.Value(chaveFeitas{}).(Feitas)
	if !ok {
		return escrever()
	}
	var out T
	chave, err := chaveDaChamada(c)
	if err != nil {
		return out, err
	}
	if salvo, achou, err := f.Buscar(ctx, chave); err != nil {
		return out, fmt.Errorf("buscar escrita feita: %w", err)
	} else if achou {
		return out, json.Unmarshal(salvo, &out)
	}
	if out, err = escrever(); err != nil {
		return out, err
	}
	b, err := json.Marshal(out)
	if err == nil {
		err = f.Gravar(ctx, chave, b)
	}
	if err != nil { // a escrita já foi feita: só a repetição fica sem proteção
		slog.ErrorContext(ctx, "agente_interno.uma_vez", "ferramenta", c.Nome, "erro", err)
	}
	return out, nil
}

// chaveDaChamada é ferramenta:sha256 dos argumentos com as chaves em ordem; o Orquestrador prefixa o pedido.
func chaveDaChamada(c ia.Chamada) (string, error) {
	var v any
	if err := json.Unmarshal(c.Entrada, &v); err != nil {
		return "", fmt.Errorf("normalizar argumentos: %w", err)
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("normalizar argumentos: %w", err)
	}
	h := sha256.Sum256(b)
	return c.Nome + ":" + hex.EncodeToString(h[:]), nil
}
