package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/financeiro"
	"github.com/Crud-Make/nm2/api/internal/funil"
	"github.com/Crud-Make/nm2/api/internal/marketing"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Empresarial (specs 036 a 041): financeiro, funil, marketing, painel e chat (decisão 020).
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		v, pool := b.usuarios.Validador(), b.pool
		todas := financeiro.Rotas(v, pool)
		todas = append(todas, funil.Rotas(v, pool, nil)...)
		todas = append(todas, funil.RotasParecer(v, funil.NovoParecerista(pool, nil, funil.Teto{}, nil))...)
		todas = append(todas, marketing.Rotas(v, pool)...)
		todas = append(todas, painel.Rotas(v, pool, b.usuarios.Nomes)...)
		todas = append(todas, painel.RotasLembretes(v, pool)...)
		todas = append(todas, chat.Rotas(v, pool, b.usuarios.Nomes)...)
		return append(todas, chat.RotasPainel(v, pool, b.usuarios.Nomes, b.usuarios.IDsDaEquipe, b.hub)...)
	})
}
