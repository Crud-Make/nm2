package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/orquestrador"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
)

// Contatos, CPF, tempo real, avisos e orquestrador (decisão 020).
func init() {
	registrar(func(t *testing.T, b baseDoGate) []rota.Rota {
		v := b.usuarios.Validador()
		todas := contato.Rotas(v, b.pool)
		todas = append(todas, contato.RotasCPF(v, b.pool, b.chaveCPF)...)
		todas = append(todas, conversa.RotasCPF(v, b.pool, b.chaveCPF)...)
		todas = append(todas, b.hub.Rotas(t.Context(), v)...)
		todas = append(todas, aviso.Rotas(v, b.pool)...)
		return append(todas, orquestrador.New(b.pool, b.conversas).Rotas(v)...)
	})
}
