package main

import (
	"github.com/Crud-Make/nm2/api/internal/instagram"
	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/whatsapp"
)

// Webhooks da Meta, login e usuários, e o envio pelos canais (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		wa := whatsapp.New(d.pool, d.fila, []byte(d.cfg.MetaAppSecret))
		ig := instagram.New(d.pool, d.fila, []byte(d.cfg.InstagramAppSecret), meta.HashToken(d.cfg.InstagramVerifyToken))
		rotas := append(append(wa.Rotas(), ig.Rotas()...), d.usuarios.Rotas()...)
		return append(rotas, d.e.rotas(d.m.conversas, d.usuarios.Validador())...)
	})
}
