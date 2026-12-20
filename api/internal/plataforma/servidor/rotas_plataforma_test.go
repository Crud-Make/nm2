package servidor

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/custos"
	"github.com/Crud-Make/nm2/api/internal/listas"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/reuniaovenda"
)

// Custos, listas, configurações gerais, caixas do Outlook, resumo do dia, Bom dia e reuniões de venda, como os
// api/cmd/nm/rotas_*.go correspondentes. Sem modelo de IA: o gate não chega a chamar a Anthropic.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		v, pool := b.usuarios.Validador(), b.pool
		todas := custos.Rotas(v, pool, 0)
		todas = append(todas, listas.Rotas(v, pool)...)
		todas = append(todas, b.usuarios.RotasConfiguracoes(b.midias)...)
		todas = append(todas, processo.RotasCaixas(v, pool)...)
		todas = append(todas, (&painel.Resumidor{Banco: pool, Nomes: b.usuarios.Nomes}).Rotas(v)...)
		todas = append(todas, (&painel.Caco{Fontes: fontesDoGate{}, Guarda: painel.GuardaNoBanco{Banco: pool}, Nomes: b.usuarios.Nomes}).Rotas(v)...)
		return append(todas, reuniaovenda.Rotas(v, pool, &reuniaovenda.Analisador{Banco: pool}, "")...)
	})
}

// fontesDoGate fica no lugar do fontesBomDia de api/cmd/nm (pacote main, que o teste não importa). Sem Fontes, a
// primeira leitura do Bom dia com sessão válida (a rajada do gate) chamava Contar num nil e derrubava o binário.
type fontesDoGate struct{}

func (fontesDoGate) Contar(context.Context, pgtype.UUID, time.Time) (painel.Contagem, error) {
	return painel.Contagem{}, nil
}

func (fontesDoGate) Registros(context.Context, pgtype.UUID, string, time.Time) ([]painel.RegistroSituacao, error) {
	return []painel.RegistroSituacao{}, nil
}
