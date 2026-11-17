package main

import "github.com/Crud-Make/nm2/api/internal/plataforma/rota"

// Login rápido (spec 058): entrega o LOGIN_RAPIDO_EMAIL ao usuario pelo registro (decisão 020), sem editar o main.go.
// Não registra rota: o POST /v1/sessao continua no usuario.Rotas.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		d.usuarios.UsarLoginRapido(d.cfg.LoginRapidoEmail)
		return nil
	})
}
