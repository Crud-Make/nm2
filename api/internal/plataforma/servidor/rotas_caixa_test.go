package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/proposta"
)

// Contatos, CPF, tempo real, avisos e propostas (decisão 020).
func init() {
	registrar(func(t *testing.T, b baseDoGate) []rota.Rota {
		v := b.usuarios.Validador()
		todas := contato.Rotas(v, b.pool)
		todas = append(todas, contato.RotasCPF(v, b.pool, b.chaveCPF)...)
		todas = append(todas, conversa.RotasCPF(v, b.pool, b.chaveCPF)...)
		todas = append(todas, b.hub.Rotas(t.Context(), v)...)
		todas = append(todas, aviso.Rotas(v, b.pool)...)
		return append(todas, proposta.New(b.pool, b.conversas).Rotas(v)...)
	})
}
