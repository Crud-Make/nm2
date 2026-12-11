package main

import "github.com/Crud-Make/nm2/api/internal/plataforma/rota"

// Agentes, MinutoNM, base de conhecimento, recrutamento, ligações e Central de chaves (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		v := d.usuarios.Validador()
		rotas := d.m.agentes.Rotas(v)
		rotas = append(rotas, d.m.agentes.RotasRetorno(v, d.fila)...)
		rotas = append(rotas, d.m.agentes.RotasConsultaEquipe(v, d.fila)...)
		rotas = append(rotas, d.m.agentes.RotasRespostaPendente(v, d.fila)...)
		rotas = append(rotas, d.m.agentes.RotasConsultaAgente(v)...)
		rotas = append(rotas, d.m.minutas.Rotas(v)...)
		rotas = append(rotas, d.m.arquivos.Rotas(v, d.fila)...)
		rotas = append(rotas, d.m.arquivos.RotasBiblioteca(v, d.fila)...)
		rotas = append(rotas, travarCerebro(d, d.m.base.Rotas(v))...)
		rotas = append(rotas, d.m.recrutamento.Rotas(v)...)
		rotas = append(rotas, d.m.ligacoes.Rotas(v)...)
		return append(rotas, d.m.chaves.Rotas(v)...)
	})
}
