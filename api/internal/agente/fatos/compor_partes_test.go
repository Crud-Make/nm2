package fatos

import (
	"strings"
	"testing"
)

func cpRastreioNegado(n int, ferramenta string) Evidencia {
	return cpRecusa(n, "historico", ferramenta, RecusaSemPermissao, cpFraseRastreio, true)
}

// 45#44 (atendente): contagem e rastreio negado por papel. A contagem histórica é de outra ferramenta de consulta e não
// revela o sha: fica; a recusa por papel aparece mesmo que o modelo não a escolha; o sha nunca sai.
func TestCompor_45_44_ContagemFicaComRastreioNegadoPorPapel(t *testing.T) {
	o, _ := cpOpcoes(false)
	evs := []Evidencia{cpContagem(1, "historico", 8), cpRastreioNegado(2, "rastrear_fotografia")}
	for _, fontes := range [][]int{{1, 2}, {1}} {
		got, anots := Compor(evs, &Resposta{Ato: AtoResponder, Fontes: fontes}, cpVocabTeste, o)
		fatos, _, rodape := cpPartesDoTexto(got)
		if len(fatos) != 2 || fatos[0] != "na fotografia histórica há 8 tarefas [1]." || fatos[1] != cpFraseRastreio {
			t.Fatalf("fontes %v:\n%s", fontes, got)
		}
		if len(rodape) != 1 || strings.Contains(got, cpShaFoto[:6]) {
			t.Fatalf("sem sha e sem rodapé da recusa:\n%s", got)
		}
		if len(fontes) == 1 && !cpTemAnotacao(anots, "recusa_por_papel_mantida") {
			t.Fatalf("recusa por papel não escolhida precisa ficar e ser anotada: %v", anots)
		}
		cpConferirRastreio(t, got, "Sem permissão:")
	}
}

// Recusa por papel sem provar independência (mesma ferramenta, ferramenta desconhecida ou parte de rastreio): o
// pedido inteiro vira só a recusa.
func TestCompor_RecusaPorPapelSemIndependenciaVenceOPedido(t *testing.T) {
	o, _ := cpOpcoes(false)
	rastreio := cpContagem(1, "historico", 8)
	rastreio.Tipo, rastreio.Ferramenta = TipoRastreio, "rastrear_fotografia"
	casos := map[string][]Evidencia{
		"mesma ferramenta":       {cpContagem(1, "historico", 8), cpRastreioNegado(2, "contar_registros")},
		"ferramenta da recusa ?": {cpContagem(1, "historico", 8), cpRastreioNegado(2, "")},
		"parte é rastreio":       {rastreio, cpRastreioNegado(2, "reconciliar_fotografia")},
	}
	for nome, evs := range casos {
		got, anots := Compor(evs, &Resposta{Ato: AtoResponder, Fontes: []int{1, 2}}, cpVocabTeste, o)
		if got != cpFraseRastreio || !cpTemAnotacao(anots, "parte_dependente_da_recusa_por_papel") {
			t.Fatalf("%s: só a recusa: %v\n%s", nome, anots, got)
		}
	}
}

// Sem permissão numa base: a parte da mesma base sai (nem número, nem "não há"); sem base na recusa, sai tudo.
func TestCompor_SemPermissaoTiraAParteDaBaseNegada(t *testing.T) {
	o, _ := cpOpcoes(false)
	vazio := cpLista(3, "atual")
	vazio.Lacunas = []Lacuna{{Classe: LacunaValorInexistente, Campo: "lista", Valor: "Trabalhista"}}
	evs := []Evidencia{cpContagem(1, "historico", 2), cpNegadaAtual(2), vazio}
	got, anots := Compor(evs, &Resposta{Ato: AtoResponder, Fontes: []int{1, 2, 3}}, cpVocabTeste, o)
	if strings.Contains(got, "[3]") || strings.Contains(got, "Sem informação") || !cpTemAnotacao(anots, "parte_da_base_negada") {
		t.Fatalf("parte da base negada vazou: %v\n%s", anots, got)
	}
	semBase := cpRecusa(2, "", "contar_registros", RecusaSemPermissao, cpFraseNegadaAtual, false)
	got, anots = Compor([]Evidencia{cpContagem(1, "historico", 2), semBase}, &Resposta{Ato: AtoResponder, Fontes: []int{1}}, cpVocabTeste, o)
	if got != cpFraseNegadaAtual || !cpTemAnotacao(anots, "parte_sem_independencia_provada") {
		t.Fatalf("sem base na recusa, vence a recusa: %v\n%s", anots, got)
	}
}

// Recusa não escolhida sai quando outra parte respondeu; sem parte que respondeu, a principal (permissão) sai.
func TestCompor_RecusaNaoEscolhidaERecusaPrincipal(t *testing.T) {
	o, _ := cpOpcoes(false)
	falha := cpRecusa(2, "atual", "contar_registros", RecusaFalhaTecnica, cpFraseFalha, false)
	got, anots := Compor([]Evidencia{cpContagem(1, "historico", 2), falha}, &Resposta{Ato: AtoResponder, Fontes: []int{1}}, cpVocabTeste, o)
	if strings.Contains(got, "Falha técnica") || !cpTemAnotacao(anots, "recusa_nao_escolhida") {
		t.Fatalf("recusa não escolhida: %v\n%s", anots, got)
	}
	evs := []Evidencia{falha, cpNegadaAtual(3)}
	got, _ = Compor(evs, &Resposta{Ato: AtoResponder, Fontes: []int{9}}, cpVocabTeste, o)
	if !strings.HasPrefix(got, cpFraseFalha[:len(cpFraseFalha)-1]) || !strings.Contains(got, cpFraseNegadaAtual) {
		t.Fatalf("fallback mostra as duas recusas:\n%s", got)
	}
	got, _ = Compor(evs, &Resposta{Ato: AtoResponder, Fontes: []int{1}}, cpVocabTeste, Opcoes{Formatar: func(Evidencia, []string) []Fato { return nil }})
	if got != "" {
		t.Fatalf("sem fato, nada:\n%s", got)
	}
}

// Falha técnica sempre diz a base, mesmo que a frase do domínio não diga.
func TestCompor_FalhaTecnicaComABase(t *testing.T) {
	o, _ := cpOpcoes(false)
	falha := cpRecusa(1, "atual", "contar_registros", RecusaFalhaTecnica, cpFraseFalha, false)
	falha.Recusa.Escopo = ""
	got, _ := Compor([]Evidencia{falha}, &Resposta{Ato: AtoRecusar, Fontes: []int{1}}, cpVocabTeste, o)
	if got != "Falha técnica: a consulta não respondeu; tente de novo (na base atual)." {
		t.Fatalf("falha com a base:\n%s", got)
	}
}

// r nil, fonte inexistente, fonte repetida e ato inválido: descarta, anota e cai no fallback em ordem de N.
func TestCompor_FallbackEFonteInexistente(t *testing.T) {
	o, _ := cpOpcoes(true)
	evs := []Evidencia{cpContagem(2, "atual", 1), cpContagem(1, "historico", 12)}
	semR, anots := Compor(evs, nil, cpVocabTeste, o)
	if !strings.HasPrefix(semR, "na fotografia histórica há 12 tarefas [1].\nna base atual há 1 tarefa") || !cpTemAnotacao(anots, "fallback") {
		t.Fatalf("fallback na ordem de N: %v\n%s", anots, semR)
	}
	cpConferirRastreio(t, semR)
	got, anots := Compor(evs, &Resposta{Ato: "inventado", Fontes: []int{7, 2, 2}}, cpVocabTeste, o)
	for _, m := range []string{"fonte_inexistente", "fonte_repetida", "ato_invalido"} {
		if !cpTemAnotacao(anots, m) {
			t.Fatalf("falta anotar %s: %v", m, anots)
		}
	}
	if strings.Contains(got, "[1]") || strings.Contains(got, "[7]") || !strings.Contains(got, "[2]") {
		t.Fatalf("só a fonte válida:\n%s", got)
	}
	got, anots = Compor(evs, &Resposta{Ato: AtoResponder, Fontes: []int{7}, Interpretacao: &Interpretacao{Modelo: ModeloEquilibrio, Fonte: 7}}, cpVocabTeste, o)
	if got != semR || !cpTemAnotacao(anots, "fallback") {
		t.Fatalf("nenhuma fonte válida é o fallback, sem interpretação:\n%s", got)
	}
}

// A interpretação é a frase do código, com o [n] da fonte; pré-condição falha ou sem fato de consulta, sai.
func TestCompor_Interpretacao(t *testing.T) {
	o, _ := cpOpcoes(false)
	agrupada := cpContagem(1, "historico", 4)
	agrupada.Agrupamento = "lista"
	agrupada.Grupos = []Grupo{{Rotulo: "A", Total: 2}, {Rotulo: "B", Total: 2}}
	evs := []Evidencia{agrupada, cpNegadaAtual(2)}
	v := cpVocabTeste
	v.Feminino = map[string]bool{"tarefa": true}
	r := &Resposta{Ato: AtoResponder, Fontes: []int{1}, Interpretacao: &Interpretacao{Modelo: ModeloEquilibrio, Fonte: 1}}
	got, _ := Compor(evs, r, v, o)
	if _, corpo, _ := cpPartesDoTexto(got); corpo != "Leitura: as tarefas desta contagem estão divididas por igual entre os grupos [1]." {
		t.Fatalf("leitura:\n%s", got)
	}
	r.Interpretacao.Modelo = ModeloConcentracao
	if got, anots := Compor(evs, r, v, o); strings.Contains(got, "Leitura:") || !cpTemAnotacao(anots, "interpretacao_omitida") {
		t.Fatalf("empate não é concentração: %v\n%s", anots, got)
	}
	r = &Resposta{Ato: AtoRecusar, Fontes: []int{2}, Interpretacao: &Interpretacao{Modelo: ModeloEquilibrio, Fonte: 2}}
	if got, anots := Compor(evs, r, cpVocabTeste, o); got != cpFraseNegadaAtual || !cpTemAnotacao(anots, "interpretacao_removida") {
		t.Fatalf("sem fato de consulta, sem interpretação: %v\n%s", anots, got)
	}
}

// Mesma entrada, mesmo texto e mesmas anotações; evidência com N repetido fica só com a primeira.
func TestCompor_Determinismo(t *testing.T) {
	o, _ := cpOpcoes(true)
	evs := []Evidencia{cpContagem(1, "historico", 2, cpFiltro("status", "b", "a"), cpFiltro("lista", "L")), cpNegadaAtual(2), cpContagem(1, "atual", 5)}
	r := &Resposta{Ato: AtoResponder, Fontes: []int{2, 1}}
	primeiro, a1 := Compor(evs, r, cpVocabTeste, o)
	for range 50 {
		if got, a := Compor(evs, r, cpVocabTeste, o); got != primeiro || len(a) != len(a1) {
			t.Fatalf("variou:\n%s\n---\n%s", primeiro, got)
		}
	}
	if !cpTemAnotacao(a1, "evidencia_repetida") || strings.Contains(primeiro, "há 5") || !strings.Contains(primeiro, "filtros: lista=L; status=b, a") {
		t.Fatalf("N repetido ou filtros:\n%s", primeiro)
	}
	if got, anots := Compor(nil, r, cpVocabTeste, o); got != "" || !cpTemAnotacao(anots, "nada_a_compor") {
		t.Fatalf("sem evidência: %q", got)
	}
}
