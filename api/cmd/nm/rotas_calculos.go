package main

import (
	"github.com/Crud-Make/nm2/api/internal/calculo"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Cálculos da spec 094 (catálogo, calcular, ver, listar, exportar e anexar), decisão 020. O mesmo Servico atende o Caco.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		var arq controladoria.Arquivos // nil de verdade quando a mídia não subiu, para o anexar falhar com erro
		if d.e.midias != nil {
			arq = d.e.midias
		}
		s := calculo.NovoServico(d.pool, motoresDeCalculo, geradorProvisorio{}, anexadorDeCalculo{pool: d.pool, arq: arq})
		return calculo.RotasCalculos(d.usuarios.Validador(), s)
	})
}
