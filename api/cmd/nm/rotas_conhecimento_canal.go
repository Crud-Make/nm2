package main

import "github.com/Crud-Make/nm2/api/internal/plataforma/rota"

// Spec 095: canal de conhecimento do Claude (decisão 034); handlers em internal/conhecimento.
func init() {
	registrar(func(d dependencias) []rota.Rota { return d.m.base.RotasCanal(d.usuarios.Validador()) })
}
