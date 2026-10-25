package acao

import "context"

// Executar roda uma ação; erro devolvido é falha de infraestrutura (o motor tenta de novo).
func (e *Executor) Executar(ctx context.Context, c Contexto, a Config) (Resultado, error) {
	return Resultado{Status: Sucesso}, nil
}
