package chaves

import (
	"context"
	"fmt"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Remover tira a chave da tela: volta a valer a do .env, ou fica faltando (cenário 7). Sem linha, só devolve o estado.
func (m *Modulo) Remover(ctx context.Context, quem sessao.Identidade, p Provedor) (Estado, error) {
	apagadas, err := m.fonte.banco.RemoverChave(ctx, string(p))
	if err != nil {
		return Estado{}, fmt.Errorf("remover chave: %w", err)
	}
	m.fonte.invalidar(p)
	e := m.estadoDe(ctx, p)
	if apagadas > 0 {
		registrar(ctx, quem, p, e.Origem)
	}
	return e, nil
}
