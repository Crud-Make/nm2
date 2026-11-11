package servidor

import (
	"net/http"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/automacao"
	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/captacao"
	"github.com/Crud-Make/nm2/back/internal/conexao"
	"github.com/Crud-Make/nm2/back/internal/instagram"
	"github.com/Crud-Make/nm2/back/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

// Agenda, conexões, Central de chaves, automações e captação (decisão 020).
func init() {
	registrar(func(t *testing.T, b baseDoGate) []rota.Rota {
		v, pool := b.usuarios.Validador(), b.pool
		todas := b.agenda.Rotas(v)
		// Sem Meta nem Microsoft: o gate não chega a conferir token nem a abrir login.
		cx := conexao.New(conexao.Dependencias{
			WhatsApp:  b.wa,
			Instagram: instagram.NovoEnvio(pool, b.cifra, http.DefaultClient, "https://gate.invalid"),
			Conversas: b.conversas, Email: processo.New(pool, b.cifra, nil), Agenda: b.agenda,
		})
		todas = append(todas, cx.Rotas(v)...)
		todas = append(todas, chaves.New(pool, b.cifra, nil, http.DefaultClient).Rotas(v)...)
		automacoes, err := automacao.New(pool, acao.New(pool, b.conversas), b.usuarios.Nomes)
		if err != nil {
			t.Fatal(err)
		}
		todas = append(todas, automacoes.Rotas(v)...)
		return append(todas, captacao.New(pool, b.cifra, "https://gate.invalid", nil).Rotas(v)...)
	})
}
