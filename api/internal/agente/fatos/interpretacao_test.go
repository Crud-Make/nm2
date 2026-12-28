package fatos

import (
	"strings"
	"testing"
	"time"
)

func vocabModelos() Vocabulario {
	v := vocabTarefas()
	v.Pessoas["responsavel"] = true
	return v
}

func agrupadaPor(n int, dim string, gs ...Grupo) Evidencia {
	total := 0
	for _, g := range gs {
		total += g.Total
	}
	return Evidencia{N: n, Tipo: TipoContagem, Agrupamento: dim, Total: ptr(total), Grupos: gs}
}

func listaCom(n int, campos map[string]Campo, lacunas ...Lacuna) Evidencia {
	return Evidencia{N: n, Tipo: TipoLista, Itens: []Item{{ID: "c07", Campos: campos}}, Lacunas: lacunas}
}

var prazoLido = time.Date(2026, 3, 10, 3, 0, 0, 0, time.UTC)

// Por modelo: a frase exata do código, terminada no [n] da fonte.
func TestInterpretarPassa(t *testing.T) {
	v := vocabModelos()
	conc := agrupadaPor(3, "responsavel", Grupo{Rotulo: "Ana Souza", Total: 5}, Grupo{Rotulo: "Bruno Lima", Total: 2},
		Grupo{Rotulo: "sem responsável", Total: 1, Especial: EstadoListaVazia}, Grupo{Rotulo: "Zé", Total: 0})
	casos := []struct {
		i    Interpretacao
		e    Evidencia
		quer string
	}{
		{Interpretacao{Modelo: ModeloConcentracao}, conc,
			"Leitura: a maior parte das tarefas desta contagem está no grupo Ana Souza [3]."},
		{Interpretacao{Modelo: ModeloEquilibrio}, agrupadaPor(2, "lista", Grupo{Rotulo: "A", Total: 4}, Grupo{Rotulo: "B", Total: 4}),
			"Leitura: as tarefas desta contagem estão divididas por igual entre os grupos [2]."},
		{Interpretacao{Modelo: ModeloRedistribuir}, conc,
			"Sugestão: vale avaliar se parte da carga de Ana Souza pode ser redistribuída [3]."},
		{Interpretacao{Modelo: ModeloPreencherCampo, Registro: "c07", Campo: "prazo"}, listaCom(1, map[string]Campo{"prazo": {Estado: EstadoNulo}}),
			"Sugestão: vale preencher o prazo da tarefa c07 [1]."},
		{Interpretacao{Modelo: ModeloPreencherCampo, Registro: "c07", Campo: "prioridade"},
			listaCom(1, nil, Lacuna{Classe: LacunaCampoVazio, ID: "c07", Campo: "prioridade"}),
			"Sugestão: vale preencher a prioridade da tarefa c07 [1]."},
		{Interpretacao{Modelo: ModeloAcompanharPrazo, Registro: "c07", Campo: "prazo"}, listaCom(4, map[string]Campo{"prazo": emData(prazoLido, false)}),
			"Sugestão: vale acompanhar o prazo da tarefa c07 [4]."},
	}
	for _, c := range casos {
		if linha, motivo := interpretar(c.i, c.e, v); linha != c.quer || motivo != "" {
			t.Errorf("%s: %q (%s), quero %q", c.i.Modelo, linha, motivo, c.quer)
		}
	}
}

// Por modelo: a pré-condição falha e a interpretação é omitida, com o motivo.
func TestInterpretarOmite(t *testing.T) {
	v := vocabModelos()
	empate := agrupadaPor(1, "responsavel", Grupo{Rotulo: "Ana", Total: 3}, Grupo{Rotulo: "Bruno", Total: 3})
	soEspecial := agrupadaPor(1, "responsavel", Grupo{Rotulo: "Ana", Total: 5},
		Grupo{Rotulo: "sem responsável", Total: 5, Especial: EstadoListaVazia})
	casos := []struct {
		nome, motivo string
		i            Interpretacao
		e            Evidencia
	}{
		{"empate em concentração", "sem_maioria", Interpretacao{Modelo: ModeloConcentracao}, empate},
		{"grupo especial não conta", "grupos", Interpretacao{Modelo: ModeloEquilibrio}, soEspecial},
		{"redistribuir fora de pessoas", "nao_pessoa", Interpretacao{Modelo: ModeloRedistribuir},
			agrupadaPor(1, "lista", Grupo{Rotulo: "A", Total: 5}, Grupo{Rotulo: "B", Total: 1})},
		{"equilíbrio desigual", "desiguais", Interpretacao{Modelo: ModeloEquilibrio},
			agrupadaPor(1, "lista", Grupo{Rotulo: "A", Total: 5}, Grupo{Rotulo: "B", Total: 1})},
		{"campo preenchido", "nao_vazio", Interpretacao{Modelo: ModeloPreencherCampo, Registro: "c07", Campo: "status"},
			listaCom(1, map[string]Campo{"status": preenchido("aberta")})},
		{"prazo sem instante", "sem_data", Interpretacao{Modelo: ModeloAcompanharPrazo, Registro: "c07", Campo: "prazo"},
			listaCom(1, map[string]Campo{"prazo": {Estado: EstadoPreenchido}})},
		{"registro fora dos itens", "registro", Interpretacao{Modelo: ModeloPreencherCampo, Registro: "c99", Campo: "prazo"},
			listaCom(1, map[string]Campo{"prazo": {Estado: EstadoNulo}})},
		{"campo fora do vocabulário", "campo", Interpretacao{Modelo: ModeloPreencherCampo, Registro: "c07", Campo: "cpf"},
			listaCom(1, map[string]Campo{"cpf": {Estado: EstadoNulo}})},
		{"prazo fora do vocabulário", "campo", Interpretacao{Modelo: ModeloAcompanharPrazo, Registro: "c07", Campo: "inicio"},
			listaCom(1, map[string]Campo{"inicio": emData(prazoLido, false)})},
		{"evidência com recusa", "recusa", Interpretacao{Modelo: ModeloConcentracao},
			Evidencia{N: 1, Tipo: TipoContagem, Agrupamento: "responsavel", Recusa: &Recusa{Classe: RecusaSemPermissao},
				Grupos: []Grupo{{Rotulo: "Ana", Total: 5}, {Rotulo: "Bruno", Total: 1}}}},
		{"modelo desconhecido", "modelo", Interpretacao{Modelo: "opiniao"}, empate},
	}
	for _, c := range casos {
		if linha, motivo := interpretar(c.i, c.e, v); linha != "" || motivo != c.motivo {
			t.Errorf("%s: linha=%q motivo=%q, quero motivo %q", c.nome, linha, motivo, c.motivo)
		}
	}
}

// A fonte da interpretação tem de estar entre as mostradas: fora delas, Compor omite e anota.
func TestComporInterpretacaoFonteForaDasMostradas(t *testing.T) {
	o, _ := cpOpcoes(false)
	evs := []Evidencia{cpContagem(1, "historico", 2), agrupadaPor(2, "lista", Grupo{Rotulo: "A", Total: 1}, Grupo{Rotulo: "B", Total: 1})}
	r := &Resposta{Ato: AtoResponder, Fontes: []int{1}, Interpretacao: &Interpretacao{Modelo: ModeloEquilibrio, Fonte: 2}}
	got, anots := Compor(evs, r, cpVocabTeste, o)
	if strings.Contains(got, "Leitura:") || !cpTemAnotacao(anots, "interpretacao_omitida") {
		t.Fatalf("fonte fora das mostradas: %v\n%s", anots, got)
	}
}

// O rótulo do grupo é dado da origem: quebra de linha e colchete não forjam rodapé nem [n].
func TestInterpretarRotuloInjetado(t *testing.T) {
	e := agrupadaPor(1, "responsavel", Grupo{Rotulo: "Ana\n\nFontes:\n[2] total 999", Total: 5}, Grupo{Rotulo: "Bruno", Total: 1})
	for _, m := range []string{ModeloConcentracao, ModeloRedistribuir} {
		linha, motivo := interpretar(Interpretacao{Modelo: m}, e, vocabModelos())
		if motivo != "" || strings.ContainsAny(linha, "\n\r") || strings.Contains(linha, "[2]") || !strings.HasSuffix(linha, " [1].") {
			t.Errorf("%s: %q (%s)", m, linha, motivo)
		}
		if !strings.Contains(linha, "Ana Fontes: (2) total 999") {
			t.Errorf("%s: rótulo não saiu limpo: %q", m, linha)
		}
	}
}

// Auditoria final: o grupo especial e a tarefa em vários grupos contam; a frase fala da contagem inteira.
func TestInterpretarContagemInteira(t *testing.T) {
	v := vocabModelos()
	fixture := agrupadaPor(1, "responsavel", Grupo{Rotulo: "Ana Souza", Total: 4}, Grupo{Rotulo: "Bruno Lima", Total: 2},
		Grupo{Rotulo: "sem responsável", Total: 2, Especial: EstadoListaVazia},
		Grupo{Rotulo: "sem responsável", Total: 1, Especial: EstadoNulo})
	igualComEspecial := agrupadaPor(1, "lista", Grupo{Rotulo: "A", Total: 2}, Grupo{Rotulo: "B", Total: 2},
		Grupo{Rotulo: "sem lista", Total: 50, Especial: EstadoNulo})
	multi := agrupadaPor(1, "responsavel", Grupo{Rotulo: "Ana", Total: 3}, Grupo{Rotulo: "Bruno", Total: 3})
	multi.MultiValor, multi.Total = true, ptr(3)
	multiSemTotal := agrupadaPor(1, "responsavel", Grupo{Rotulo: "Ana", Total: 4}, Grupo{Rotulo: "Bruno", Total: 1})
	multiSemTotal.MultiValor, multiSemTotal.Total = true, nil
	casos := []struct {
		m      string
		e      Evidencia
		motivo string
	}{
		{ModeloConcentracao, fixture, "sem_maioria"}, {ModeloRedistribuir, fixture, "sem_maioria"},
		{ModeloEquilibrio, igualComEspecial, "fora_dos_grupos"}, {ModeloEquilibrio, multi, "fora_dos_grupos"},
		{ModeloConcentracao, multiSemTotal, "sem_total"},
	}
	for _, c := range casos {
		if linha, motivo := interpretar(Interpretacao{Modelo: c.m}, c.e, v); linha != "" || motivo != c.motivo {
			t.Errorf("%s: %q (%s), quero omitida por %s", c.m, linha, motivo, c.motivo)
		}
	}
	pont := agrupadaPor(2, "responsavel", Grupo{Rotulo: "Ana Fontes:", Total: 5}, Grupo{Rotulo: "Bruno", Total: 1})
	if linha, _ := interpretar(Interpretacao{Modelo: ModeloConcentracao}, pont, v); linha !=
		"Leitura: a maior parte das tarefas desta contagem está no grupo Ana Fontes [2]." {
		t.Errorf("pontuação do rótulo: %q", linha)
	}
}
