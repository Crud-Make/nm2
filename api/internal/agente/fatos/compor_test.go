package fatos

import (
	"strings"
	"testing"
)

// Exemplo 7 da 036: a contagem histórica fica, a recusa da atual aparece na própria parte e não ganha rodapé.
func TestCompor_Exemplo7_DuasConsultasUmaNegada(t *testing.T) {
	o, _ := cpOpcoes(false)
	evs := []Evidencia{cpContagem(1, "historico", 2, cpFiltro("lista", "Trabalhista")), cpNegadaAtual(2)}
	got, _ := Compor(evs, &Resposta{Ato: AtoResponder, Fontes: []int{1, 2}}, cpVocabTeste, o)
	fatos, _, rodape := cpPartesDoTexto(got)
	if fatos[0] != "na fotografia histórica há 2 tarefas [1]." || fatos[1] != cpFraseNegadaAtual {
		t.Fatalf("partes:\n%s", got)
	}
	if len(rodape) != 1 || rodape[1] != "contar_registros · base histórica · filtros: lista=Trabalhista · total 2 · "+
		"fotografia validada em 20/12/2026 · assinatura a1b2c3d4e5f6" {
		t.Fatalf("rodapé só da consulta com dado, sem sha para o atendente:\n%s", got)
	}
	if strings.Contains(got, "[2]") || strings.Contains(got, "não se somam") || strings.Contains(got, cpShaFoto[:12]) {
		t.Fatalf("a parte negada não pode ter [n], frase das bases nem sha:\n%s", got)
	}
	cpConferirRastreio(t, got, "Sem permissão:")
}

// Exemplo 8: grupos com sugestão; cada linha do grupo leva o [n], a sugestão vem depois com o rótulo do código.
func TestCompor_Exemplo8_GruposComSugestao(t *testing.T) {
	o, _ := cpOpcoes(true)
	e := cpContagem(1, "historico", 7, cpFiltro("status", "em andamento"))
	e.Agrupamento, e.MultiValor = "responsaveis", true
	e.Grupos = []Grupo{{Rotulo: "Ana Souza", Total: 4}, {Rotulo: "Carla Dias", Total: 1}, {Rotulo: "sem responsável (lista vazia)", Total: 1, Especial: EstadoListaVazia}}
	e.Avisos = []string{"Uma tarefa com mais de um responsável conta em cada um.", "Uma tarefa com mais de um responsável conta em cada um."}
	r := &Resposta{Ato: AtoResponder, Fontes: []int{1}, Interpretacao: &Interpretacao{Modelo: ModeloRedistribuir, Fonte: 1}}
	v := cpVocabTeste
	v.Pessoas = map[string]bool{"responsaveis": true}
	got, _ := Compor([]Evidencia{e}, r, v, o)
	want := "Por responsaveis na fotografia histórica [1]:\n- Ana Souza: 4 [1]\n- Carla Dias: 1 [1]\n" +
		"- sem responsável (lista vazia): 1 [1]\nTotal: 7 tarefas [1].\n\n" +
		"Sugestão: vale avaliar se parte da carga de Ana Souza pode ser redistribuída [1].\n\n" +
		"Uma tarefa com mais de um responsável conta em cada um [1].\n\nFontes:\n" +
		"[1] contar_registros · base histórica · filtros: status=em andamento · agrupado por responsaveis · total 7 · " +
		"fotografia validada em 20/12/2026 · fotografia 9e1f0c2a7b3d · assinatura a1b2c3d4e5f6"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	cpConferirRastreio(t, got)
}

// Exemplo 9: esclarecer só com os candidatos da evidência; o inventado sai e é anotado; sem rodapé.
func TestCompor_Exemplo9_AmbiguidadeComCandidatoInventado(t *testing.T) {
	o, _ := cpOpcoes(false)
	amb := Evidencia{N: 1, Tipo: TipoAmbiguidade, Ferramenta: "contar_registros", Base: "historico",
		Candidatos: []string{"Benefício Assistencial", "Benefício Previdenciário"}}
	r := &Resposta{Ato: AtoEsclarecer, Candidatos: []string{"Benefício Previdenciário", "Benefício Inventado", "Benefício Assistencial"}}
	got, anots := Compor([]Evidencia{amb}, r, cpVocabTeste, o)
	if got != "Encontrei mais de um valor: Benefício Assistencial e Benefício Previdenciário.\nQual deles?" {
		t.Fatalf("esclarecimento:\n%s", got)
	}
	if !cpTemAnotacao(anots, "candidato_inventado") || strings.Contains(got, "Inventado") || strings.Contains(got, TituloFontes) {
		t.Fatalf("candidato inventado precisa sair e ser anotado: %v\n%s", anots, got)
	}
}

// Esclarecer sem candidato válido vira responder; candidato de uma evidência de valores vale.
func TestCompor_EsclarecerSemCandidatoValidoViraResponder(t *testing.T) {
	o, _ := cpOpcoes(false)
	evs := []Evidencia{cpContagem(1, "historico", 3)}
	got, anots := Compor(evs, &Resposta{Ato: AtoEsclarecer, Fontes: []int{1}, Candidatos: []string{"Lista X"}}, cpVocabTeste, o)
	if !strings.HasPrefix(got, "na fotografia histórica há 3 tarefas [1].") || !cpTemAnotacao(anots, "esclarecer_sem_candidato") {
		t.Fatalf("virou responder: %v\n%s", anots, got)
	}
	val := Evidencia{N: 1, Tipo: TipoValores, Ferramenta: "valores_dos_filtros", Base: "historico",
		Valores: []Dimensao{{Nome: "lista", Valores: []string{"Benefício Assistencial", "Trabalhista"}}}}
	got, _ = Compor([]Evidencia{val}, &Resposta{Ato: AtoEsclarecer, Candidatos: []string{"Trabalhista"}}, cpVocabTeste, o)
	if got != "Encontrei mais de um valor: Trabalhista.\nQual deles?" {
		t.Fatalf("candidato de valores:\n%s", got)
	}
}

// Exemplo 10, admin: duas bases com dado, a frase fixa e o rodapé das duas; o sha só na histórica e só para o admin.
func TestCompor_Exemplo10_DuasBasesAdmin(t *testing.T) {
	o, _ := cpOpcoes(true)
	evs := []Evidencia{cpContagem(1, "historico", 12), cpContagem(2, "atual", 1)}
	got, _ := Compor(evs, &Resposta{Ato: AtoResponder, Fontes: []int{1, 2}}, cpVocabTeste, o)
	fatos, _, rodape := cpPartesDoTexto(got)
	if len(fatos) != 3 || fatos[2] != "As duas bases não se somam: o que há na fotografia histórica e o que há na base atual são contagens separadas." {
		t.Fatalf("frase das bases:\n%s", got)
	}
	if !strings.Contains(rodape[1], "fotografia 9e1f0c2a7b3d · ") || rodape[2] != "contar_registros · base atual · filtros: sem filtros · total 1 · assinatura a1b2c3d4e5f6" {
		t.Fatalf("rodapé:\n%s", got)
	}
	cpConferirRastreio(t, got)
}

// Exemplo 10, atendente: a atual negada; fica a contagem histórica, sem frase das bases e sem sha.
func TestCompor_Exemplo10_AtendenteBaseAtualNegada(t *testing.T) {
	o, _ := cpOpcoes(false)
	evs := []Evidencia{cpContagem(1, "historico", 8), cpNegadaAtual(2)}
	got, _ := Compor(evs, &Resposta{Ato: AtoResponder, Fontes: []int{1, 2}}, cpVocabTeste, o)
	if strings.Contains(got, "não se somam") || strings.Contains(got, "9e1f0c2a7b3d") || !strings.Contains(got, cpFraseNegadaAtual) {
		t.Fatalf("atendente:\n%s", got)
	}
	cpConferirRastreio(t, got, "Sem permissão:")
}

// Exemplo 11: lista com campos pedidos e sugestão; os campos chegam ao formatador, a interpretação vem depois.
func TestCompor_Exemplo11_ListaComCamposESugestao(t *testing.T) {
	o, f := cpOpcoes(false)
	evs := []Evidencia{cpLista(1, "historico", "c01", "c07", "c09", "c03", "c04")}
	evs[0].Itens[0].Campos = map[string]Campo{"prazo": {Estado: EstadoNulo}}
	r := &Resposta{Ato: AtoResponder, Fontes: []int{1}, Campos: []string{"prazo", "responsaveis"},
		Interpretacao: &Interpretacao{Modelo: ModeloPreencherCampo, Fonte: 1, Registro: "c01", Campo: "prazo"}}
	v := cpVocabTeste
	v.Campos = map[string]Nome{"prazo": {Singular: "prazo", Plural: "prazos"}}
	v.Feminino = map[string]bool{"tarefa": true}
	got, _ := Compor(evs, r, v, o)
	if strings.Join(f.campos[1], ",") != "prazo,responsaveis" {
		t.Fatalf("campos: %v", f.campos[1])
	}
	_, corpo, _ := cpPartesDoTexto(got)
	if !strings.HasPrefix(corpo, "Sugestão: vale preencher o prazo da tarefa c01 [1].") || !strings.Contains(got, "- c04 [1]") {
		t.Fatalf("lista e sugestão:\n%s", got)
	}
	cpConferirRastreio(t, got)
}

// 45#30: a lacuna da base atual que o modelo não escolheu não vira ausência; a lista histórica fica com o rodapé.
func TestCompor_45_30_LacunaNaoEscolhidaNaoViraAusencia(t *testing.T) {
	o, _ := cpOpcoes(true)
	l := cpLista(1, "historico", "c10")
	l.Filtros = []Filtro{cpFiltro("status", "concluída"), cpFiltro("lista", "Trabalhista")}
	vazio := cpLista(2, "atual")
	vazio.Lacunas = []Lacuna{{Classe: LacunaValorInexistente, Campo: "lista", Valor: "Trabalhista"}}
	got, _ := Compor([]Evidencia{l, vazio}, &Resposta{Ato: AtoResponder, Fontes: []int{1}}, cpVocabTeste, o)
	if strings.Contains(got, "Sem informação") || strings.Contains(got, "[2]") || strings.Contains(got, "não se somam") {
		t.Fatalf("ausência falsa:\n%s", got)
	}
	_, _, rodape := cpPartesDoTexto(got)
	if !strings.HasPrefix(rodape[1], "listar_registros · base histórica · filtros: lista=Trabalhista; status=concluída · total 1 ·") {
		t.Fatalf("rodapé:\n%s", got)
	}
	got, _ = Compor([]Evidencia{l, vazio}, &Resposta{Ato: AtoResponder, Fontes: []int{1, 2}}, cpVocabTeste, o)
	if !strings.Contains(got, "Sem informação: Trabalhista não aparece na base atual [2].") {
		t.Fatalf("escolhida, a lacuna sai com a base e o [2]:\n%s", got)
	}
	cpConferirRastreio(t, got)
}

// 21#14 e R3#20 (atendente): a ausência ou os nomes da histórica vêm primeiro, com rodapé; a recusa da atual depois.
func TestCompor_21_14_E_R3_20_HistoricaComAtualNegada(t *testing.T) {
	o, _ := cpOpcoes(false)
	semOculto := cpContagem(1, "historico", 0, cpFiltro("espaco", "Oculto"))
	semOculto.Lacunas = []Lacuna{{Classe: LacunaValorInexistente, Campo: "espaco", Valor: "Oculto"}}
	nomes := Evidencia{N: 1, Tipo: TipoValores, Ferramenta: "valores_dos_filtros", Base: "historico", Assinatura: cpAssinatura1,
		Valores: []Dimensao{{Nome: "responsaveis", Valores: []string{"Ana Souza", "Bruno Lima"}}}}
	for _, primeira := range []Evidencia{semOculto, nomes} {
		evs := []Evidencia{primeira, cpNegadaAtual(2)}
		got, _ := Compor(evs, &Resposta{Ato: AtoResponder, Fontes: []int{1, 2}}, cpVocabTeste, o)
		fatos, _, rodape := cpPartesDoTexto(got)
		if len(fatos) != 2 || fatos[1] != cpFraseNegadaAtual || len(rodape) != 1 {
			t.Fatalf("partes:\n%s", got)
		}
		if primeira.Tipo == TipoValores && rodape[1] != "valores_dos_filtros · base histórica · só nomes · assinatura a1b2c3d4e5f6" {
			t.Fatalf("valores marcados só nomes, sem total:\n%s", got)
		}
		cpConferirRastreio(t, got, "Sem permissão:")
	}
}
