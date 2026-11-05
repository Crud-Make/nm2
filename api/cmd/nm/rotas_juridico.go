package main

import (
	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/calculo"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Processos, controladoria, audiências, tarefas e cálculos do Jurídico; a Produção fica em ia_juridica.go (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		v := d.usuarios.Validador()
		rotas := processo.Rotas(v, d.pool, d.fila, producao.ContadorDoPainel(d.pool))
		rotas = append(rotas, processo.RotasConsulta(v, d.pool)...)
		rotas = append(rotas, controladoria.Rotas(v, d.pool, d.usuarios.Nomes)...)
		rotas = append(rotas, controladoria.RotasAnexos(v, d.pool, d.e.midias)...)
		rotas = append(rotas, audiencia.Rotas(v, d.pool)...)
		rotas = append(rotas, d.m.pautas.Rotas(v)...)
		rotas = append(rotas, tarefa.Rotas(v, d.pool, tarefa.Donos{Nomes: d.usuarios.Nomes})...)
		return append(rotas, calculo.Rotas(v, d.pool)...)
	})
}
