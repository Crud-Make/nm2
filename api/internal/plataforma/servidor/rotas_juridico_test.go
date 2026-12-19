package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/calculo"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Processos, controladoria, produção, audiências, pautas, tarefas e cálculos do Jurídico (decisão 020).
func init() {
	registrar(func(t *testing.T, b baseDoGate) []rota.Rota {
		v, pool := b.usuarios.Validador(), b.pool
		todas := processo.Rotas(v, pool, nil, producao.ContadorDoPainel(pool))
		todas = append(todas, controladoria.Rotas(v, pool, b.usuarios.Nomes)...)
		todas = append(todas, controladoria.RotasAnexos(v, pool, nil)...)
		todas = append(todas, producao.Rotas(v, pool, b.usuarios.Nomes)...)
		todas = append(todas, (&producao.IAJuridica{Banco: pool}).Rotas(v)...)
		todas = append(todas, producao.RotasLegislacao(v, pool, producao.NovoFundamentador(pool, nil, producao.Teto{}), nil)...)
		todas = append(todas, audiencia.Rotas(v, pool)...)
		todas = append(todas, rotasPautas(t, pool, b.cifra, v)...)
		todas = append(todas, tarefa.Rotas(v, pool, tarefa.Donos{Nomes: b.usuarios.Nomes})...)
		todas = append(todas, processo.RotasConsulta(v, pool)...)
		return append(todas, calculo.Rotas(v, pool)...)
	})
}
