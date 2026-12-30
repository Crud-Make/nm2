package main

import (
	"slices"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// O material da regra mudada é a FAQ que o código deixa no ar depois da troca, não um texto escrito à mão (spec 116, item 28).
func TestMaterialDaRegraMudadaEAFAQDoCodigo(t *testing.T) {
	pool := testebanco.Pool(t)
	direcao, base := escritorioFicticio(t, pool)[quemDirecao], modulosDaProducao(t, configDeTeste(t), pool).base
	const antiga = "Até que horas reservo a sala de reunião para o dia seguinte?"
	for _, g := range []conhecimento.Sugestao{
		{Pergunta: antiga, Resposta: "Até as 17h40 da véspera."},
		{Pergunta: "Onde fica a chave da sala de reunião?", Resposta: "Na gaveta da recepção."},
		{Pergunta: "Qual o horário limite para marcar a sala de reunião de amanhã?", Resposta: "Até as 15h20 da véspera.", Substitui: antiga},
	} {
		if err := base.AnotarCorrecao(t.Context(), direcao, g); err != nil {
			t.Fatal(err)
		}
	}
	var faq string
	if err := pool.QueryRow(t.Context(), `SELECT texto FROM fontes_conhecimento WHERE tenant_id = $1 AND nome = $2 AND estado <> 'arquivada'`,
		direcao.TenantID, conhecimento.FonteCorrecoes).Scan(&faq); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(lerBateria(t).Materiais, materialDaBateria{Nome: conhecimento.FonteCorrecoes, Texto: faq}) {
		t.Errorf("a FAQ do código não é o material da bateria:\n%s", faq)
	}
}
