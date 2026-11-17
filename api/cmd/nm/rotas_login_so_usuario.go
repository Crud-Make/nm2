package main

import "github.com/Crud-Make/nm2/api/internal/plataforma/rota"

// Login só com o usuário (spec 058, parte B): entrega o LOGIN_SO_USUARIO ao usuario pelo registro (decisão 020), sem editar o main.go.
// Não registra rota: o POST /v1/sessao continua no usuario.Rotas.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		d.usuarios.UsarLoginSoUsuario(d.cfg.LoginSoUsuario)
		return nil
	})
}
