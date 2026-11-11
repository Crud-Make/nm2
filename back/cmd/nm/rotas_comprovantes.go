package main

import (
	"github.com/Crud-Make/nm2/back/internal/financeiro"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
)

// Comprovantes a confirmar (spec 038-D, itens 25 a 27), registrados à parte (decisão 020); a imagem sai pelo módulo midia.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return financeiro.RotasComprovantes(d.usuarios.Validador(), d.pool, d.e.midias)
	})
}
