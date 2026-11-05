package main

import (
	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Caixa, contatos, CPF, avisos, orquestrador e tempo real (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		v := d.usuarios.Validador()
		rotas := d.m.conversas.RotasCaixa(v, d.usuarios.Nomes)
		rotas = append(rotas, contato.Rotas(v, d.pool)...)
		rotas = append(rotas, contato.RotasCPF(v, d.pool, d.m.chaveCPF)...)
		rotas = append(rotas, conversa.RotasCPF(v, d.pool, d.m.chaveCPF)...)
		rotas = append(rotas, d.m.hub.Rotas(d.ctx, v)...)
		rotas = append(rotas, aviso.Rotas(v, d.pool)...)
		return append(rotas, orquestrador.New(d.pool, d.m.conversas).Rotas(v)...)
	})
}
