package main

import (
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/producao"
)

// Word e PDF da Produção Jurídica (spec 090, item 5): o .docx com timbrado e o soffice vêm das minutas.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		var e producao.Exportador
		if d.m.minutas != nil {
			e = d.m.minutas
		}
		return producao.RotasExportar(d.usuarios.Validador(), d.pool, e)
	})
}
