package servidor

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/bi"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Agentes, MinutoNM, base de conhecimento, BI, recrutamento e ligações (decisão 020).
func init() {
	registrar(func(t *testing.T, b baseDoGate) []rota.Rota {
		v, pool := b.usuarios.Validador(), b.pool
		agentes := agente.New(agente.Montagem{Pool: pool, TemChaveIA: func(context.Context) bool { return true }, CanalConectado: semCanal, Nomes: b.usuarios.Nomes})
		todas := agentes.Rotas(v)
		todas = append(todas, agentes.RotasRetorno(v, nil)...)
		todas = append(todas, agentes.RotasConsultaEquipe(v, nil)...)
		todas = append(todas, agentes.RotasRespostaPendente(v, nil)...)
		todas = append(todas, agentes.RotasConsultaAgente(v)...)
		todas = append(todas, agentes.RotasIdentidade(v)...)
		arquivos, err := minutas.NovoArquivos(pool, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		todas = append(todas, minutas.New(pool, nil, arquivos).Rotas(v)...)
		todas = append(todas, arquivos.Rotas(v, nil)...)
		todas = append(todas, arquivos.RotasBiblioteca(v, nil)...)
		base, err := conhecimento.New(pool, nil, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		todas = append(todas, base.Rotas(v)...)
		todas = append(todas, biDoGate(pool).Rotas(v)...)
		todas = append(todas, rotasRecrutamento(t, pool, b.cifra, v)...)
		return append(todas, rotasLigacao(t, pool, b.cifra, v)...)
	})
}

// biDoGate tem o teto estourado: a leitura do BI nunca chega ao provedor no gate.
func biDoGate(pool *pgxpool.Pool) *bi.Modulo {
	return bi.New(pool, nil, bi.Teto{Estourado: func(context.Context, pgtype.UUID) bool { return true }})
}

// semCanal: o gate não conecta WhatsApp nem Instagram.
func semCanal(context.Context, pgtype.UUID) (bool, error) { return false, nil }
