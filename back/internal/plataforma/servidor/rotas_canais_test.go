package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/back/internal/captacao/webhook"
	"github.com/Crud-Make/nm2/back/internal/instagram"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/whatsapp"
)

// Webhooks da Meta, usuários, caixa, envio, mídia, templates e números (decisão 020).
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		segredo := []byte("segredo-do-gate")
		v := b.usuarios.Validador()
		todas := append(whatsapp.New(b.pool, nil, segredo).Rotas(), instagram.New(b.pool, nil, segredo, nil).Rotas()...)
		todas = append(todas, b.usuarios.Rotas()...)
		todas = append(todas, b.conversas.RotasCaixa(v, b.usuarios.Nomes)...)
		todas = append(todas, b.conversas.RotasEnvio(v, nil)...)
		todas = append(todas, b.midias.Rotas(v)...)
		todas = append(todas, b.templates.Rotas(v)...)
		todas = append(todas, b.wa.Rotas(v)...)
		todas = append(todas, b.conversas.RotasEnvioTemplate(v, b.templates)...)
		return append(todas, webhook.New(b.pool, b.cifra, nil).Rotas(v)...)
	})
}
