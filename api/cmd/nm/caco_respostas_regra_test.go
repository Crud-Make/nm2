package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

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

// A regra que a direção aprovou é material oficial e chega ao modelo também fora do acervo (spec 117). O documento comum com o mesmo
// texto, sem a marca da direção, só vale no acervo.
func TestRegraAprovadaChegaForaDoAcervo(t *testing.T) {
	pool := testebanco.Pool(t)
	direcao := escritorioFicticio(t, pool)[quemDirecao]
	base := materialIndexado(t, pool, embedderIgual{}, direcao, nil)
	if err := base.AnotarCorrecao(t.Context(), direcao, conhecimento.Sugestao{Pergunta: "Quanto custa o serviço alfa?", Resposta: "R$ 123,00."}); err != nil {
		t.Fatal(err)
	}
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `SELECT id FROM fontes_conhecimento WHERE tenant_id = $1 AND nome = $2`, direcao.TenantID, conhecimento.FonteCorrecoes).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := base.Indexar(t.Context(), direcao.TenantID, id); err != nil {
		t.Fatal(err)
	}
	quem := atendente(t, pool, direcao.TenantID)
	if p := perguntarAoCaco(t, pool, base, quem, "financeiro"); !strings.Contains(p, "R$ 123,00.") {
		t.Error("a regra aprovada não chegou ao modelo da área")
	}
	gravarTeste(t, pool, "UPDATE fontes_conhecimento SET tipo = 'documento' WHERE id = $1", id)
	if p := perguntarAoCaco(t, pool, base, quem, "financeiro"); strings.Contains(p, "R$ 123,00.") {
		t.Error("documento sem a marca da direção chegou à área")
	}
}

// A base montada como na produção leva junto a memória da avaliação que ensinou a regra; a de outra avaliação fica (spec 116, item 28).
func TestRegraQueSaiLevaAMemoriaDaAvaliacao(t *testing.T) {
	pool := testebanco.Pool(t)
	direcao, base := escritorioFicticio(t, pool)[quemDirecao], modulosDaProducao(t, configDeTeste(t), pool).base
	for _, x := range []struct{ pergunta, resposta string }{{"Qual o prazo de retorno?", "48 horas."}, {"Quem assina?", "O sócio."}} {
		msg := novoID(t, pool, `INSERT INTO caco_memorias (tenant_id, tipo, texto, origem_mensagem_id) VALUES ($1, 'correcao', $2, uuidv7())
			RETURNING origem_mensagem_id`, direcao.TenantID, "Resposta certa: "+x.resposta)
		if err := base.AnotarCorrecao(t.Context(), direcao, conhecimento.Sugestao{Pergunta: x.pergunta, Resposta: x.resposta, Mensagem: msg}); err != nil {
			t.Fatal(err)
		}
	}
	if err := base.AnotarCorrecao(t.Context(), direcao, conhecimento.Sugestao{Pergunta: "Em quanto tempo respondemos?", Resposta: "24 horas.",
		Substitui: "Qual o prazo de retorno?"}); err != nil {
		t.Fatal(err)
	}
	var lembra string
	if err := pool.QueryRow(t.Context(), `SELECT string_agg(texto, ' ') FROM caco_memorias WHERE tenant_id = $1 AND esquecida_em IS NULL`, direcao.TenantID).Scan(&lembra); err != nil {
		t.Fatal(err)
	}
	if lembra != "Resposta certa: O sócio." {
		t.Errorf("o escritório lembra %q", lembra)
	}
}
