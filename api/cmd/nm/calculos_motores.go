package main

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/calculo"
	"github.com/Crud-Make/nm2/api/internal/calculo/alimentos"
	"github.com/Crud-Make/nm2/api/internal/calculo/civelatualizacao"
	"github.com/Crud-Make/nm2/api/internal/calculo/execucao"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/planilha"
	"github.com/Crud-Make/nm2/api/internal/calculo/prescricaopenal"
	"github.com/Crud-Make/nm2/api/internal/calculo/previdenciario"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
)

// motoresDeCalculo é o catálogo da spec 094, na ordem de exibição; cada etapa acrescenta o seu motor aqui.
var motoresDeCalculo = []motor.Motor{previdenciario.Novo(), alimentos.Novo(), civelatualizacao.Novo(), execucao.Novo(), prescricaopenal.Novo(), trabalhista.Novo()}

// servicoDeCalculos monta o serviço da spec 094 que as rotas e o Caco usam: motores, arquivos com o timbrado e o PDF
// das minutas, e o anexo na pasta do cliente. arq nil faz o anexar falhar com erro, nunca em silêncio.
func servicoDeCalculos(pool *pgxpool.Pool, m modulos, arq controladoria.Arquivos) *calculo.Servico {
	return calculo.NovoServico(pool, motoresDeCalculo, planilha.Novo(m.minutas, m.minutas), anexadorDeCalculo{pool: pool, arq: arq})
}
