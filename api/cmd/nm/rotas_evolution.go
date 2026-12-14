package main

import "github.com/Crud-Make/nm2/api/internal/plataforma/rota"

// WhatsApp por QR code pela Evolution API: Conexões e o webhook (spec 068, decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return d.e.ev.Rotas(d.usuarios.Validador(), d.fila)
	})
}
