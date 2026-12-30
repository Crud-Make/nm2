package servidor

import (
	"context"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente"
	cacoproativo "github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/pesquisas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/producao"
)

// Rotas de api/cmd/nm que só pedem validador e banco: Ações do Caco, limite da voz, acervo, novidades e pasta
// da controladoria, consultas do agente interno e exportar a produção (sem exportador: o gate não gera arquivo).
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		v := b.usuarios.Validador()
		var todas []rota.Rota
		todas = append(todas, agente.RotasCaco(v, b.pool)...)
		todas = append(todas, cacoproativo.RotasLimiteVoz(v, b.pool)...)
		todas = append(todas, controladoria.RotasAcervo(v, b.pool, func(context.Context, sessao.Identidade) ([]string, error) { return nil, nil })...)
		todas = append(todas, controladoria.RotasNovidades(v, b.pool)...)
		todas = append(todas, controladoria.RotasPasta077(v, b.pool, b.midias, nil)...)
		todas = append(todas, orquestrador.RotasConsultas(v, b.pool)...)
		todas = append(todas, pesquisas.Rotas(v, b.pool, b.usuarios.Nomes)...)
		return append(todas, producao.RotasExportar(v, b.pool, nil)...)
	})
}
