package registros

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 094, Fase 2, item 8: o agente com o módulo historico real, a fotografia sintética e o modelo falso roteirizado.

const contarTudo = `{"entidade":"clickup_tarefa"}`

func (a *ambiente) contar(t *testing.T, quem sessao.Identidade, c historico.Consulta) historico.Contagem {
	t.Helper()
	c.Entidade = historico.EntidadeTarefa
	n, err := a.m.Contar(t.Context(), quem, c)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// mantida compara o corpo da resposta: o rodapé "Fontes:" é do código (rastreio.go) e vem depois.
func mantida(t *testing.T, got, quis string) {
	t.Helper()
	got, _, _ = strings.Cut(got, "\n\n"+TituloFontes+"\n")
	if got != quis {
		t.Fatalf("resposta certa trocada:\n%s\nquis:\n%s", got, quis)
	}
}

func trocada(t *testing.T, got string, rs []equipe.Registro, falha string) {
	t.Helper()
	if !strings.HasPrefix(got, FraseMontada) && got != FraseFalhaSemConsulta && got != FraseAmbiguo {
		t.Fatalf("resposta errada mantida: %s", got)
	}
	ult := rs[len(rs)-1]
	if ult.Motivo != MotivoTrocada || ult.Ferramenta != FerramentaConferir || !strings.Contains(string(ult.Parametros), falha) {
		t.Fatalf("auditoria da troca: %+v %s", ult, ult.Parametros)
	}
}

func TestIntegrado_ContagemTotalEAssinaturaEstavel(t *testing.T) {
	a := novoAmbiente(t)
	n := a.contar(t, a.admin, historico.Consulta{})
	if n.Total != len(tarefasSinteticas) {
		t.Fatalf("total %d", n.Total)
	}
	quis := fmt.Sprintf("São %d tarefas na fotografia %s, assinatura %s.", n.Total, n.Fotografia.Sha256[:12], n.Assinatura[:12])
	var assinaturas []string
	for range 2 {
		got, rs := a.perguntar(t, a.admin, "quantas tarefas históricas do ClickUp temos?", chamar(ContarRegistros.Nome, contarTudo), texto(quis))
		corpo, _, _ := strings.Cut(got, "\n\n"+TituloFontes) // o rastreio do modelo sai; o rodapé é do código
		mantida(t, corpo, fmt.Sprintf("São %d tarefas.", n.Total))
		assinaturas = append(assinaturas, rs[0].Assinatura)
	}
	if assinaturas[0] != assinaturas[1] || assinaturas[0] != n.Assinatura {
		t.Fatalf("assinatura mudou entre perguntas iguais: %v, módulo %s", assinaturas, n.Assinatura)
	}
}

func TestIntegrado_Agrupamentos(t *testing.T) {
	a := novoAmbiente(t)
	for _, por := range []string{"status", "responsavel", "mes_prazo"} {
		n := a.contar(t, a.admin, historico.Consulta{AgruparPor: por})
		linhas := []string{fmt.Sprintf("Total de %d tarefas, agrupadas por %s:", n.Total, por)}
		soma := 0
		for _, g := range n.Grupos {
			linhas = append(linhas, fmt.Sprintf("- %s: %d", g.Rotulo, g.Total))
			soma += g.Total
		}
		if por == "responsavel" {
			if !n.MultiValor || soma <= n.Total {
				t.Fatalf("responsável é multiValor e soma mais que o total: %+v", n)
			}
			linhas = append(linhas, "Uma tarefa com vários responsáveis conta em cada um.")
		} else if soma != n.Total {
			t.Fatalf("%s: grupos somam %d, total %d", por, soma, n.Total)
		}
		quis := strings.Join(linhas, "\n")
		got, _ := a.perguntar(t, a.admin, "tarefas por "+por, chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","agruparPor":"`+por+`"}`), texto(quis))
		mantida(t, got, quis)
	}
	meses := a.contar(t, a.admin, historico.Consulta{AgruparPor: "mes_prazo"})
	if g := meses.Grupos[0]; g.Chave == nil || *g.Chave != "2026-03" || g.Total != 5 {
		t.Fatalf("março de 2026 tem c01, c07, c09, c11 e c02: %+v", meses.Grupos)
	}
}

func TestIntegrado_FiltrosCombinados(t *testing.T) {
	a := novoAmbiente(t)
	entrada := `{"entidade":"clickup_tarefa","filtros":{"listas":["` + listaBP + `"],"status":["em andamento"],"prazo":{"de":"2026-03-01","ate":"2026-03-31"}}}`
	n := a.contar(t, a.admin, historico.Consulta{Filtros: historico.Filtros{Listas: []string{listaBP}, Status: []string{"em andamento"},
		Prazo: &historico.Intervalo{De: "2026-03-01", Ate: "2026-03-31"}}})
	if n.Total != 2 {
		t.Fatalf("c01 e c09 (c03 não tem prazo): %d", n.Total)
	}
	quis := fmt.Sprintf("Na lista %s, em andamento e com prazo em março de 2026, há %d tarefas.", listaBP, n.Total)
	got, _ := a.perguntar(t, a.admin, "quantas da "+listaBP+" em andamento vencem em março?", chamar(ContarRegistros.Nome, entrada), texto(quis))
	mantida(t, got, quis)
}

// paginar pede a próxima página com o cursor que a ferramenta devolveu até acabar.
func paginar(ids *[]string, total *int) passo {
	return func(res []ia.Resultado) ia.Resposta {
		entrada := `{"entidade":"clickup_tarefa","tamanho":5}`
		if len(res) == 1 {
			var p historico.Pagina
			_ = json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimPrefix(res[0].Conteudo, abreDado), fechaDado)), &p) // o modelo recebe o JSON marcado como dado
			for _, i := range p.Itens {
				*ids = append(*ids, i.IDExterno)
			}
			*total = p.Total
			if p.ProximoCursor == "" {
				return ia.Resposta{Texto: fmt.Sprintf("Listei as %d tarefas.", len(*ids))}
			}
			entrada = `{"entidade":"clickup_tarefa","tamanho":5,"cursor":"` + p.ProximoCursor + `"}`
		}
		return ia.Resposta{Chamadas: []ia.Chamada{{ID: "p", Nome: ListarRegistros.Nome, Entrada: json.RawMessage(entrada)}}}
	}
}

func TestIntegrado_PaginacaoAteOFim(t *testing.T) {
	a := novoAmbiente(t)
	var ids []string
	var total int
	p := paginar(&ids, &total)
	got, _ := a.perguntar(t, a.admin, "liste todas as tarefas do ClickUp", p, p, p, p)
	vistos := map[string]bool{}
	for _, id := range ids {
		vistos[id] = true
	}
	if len(ids) != total || len(vistos) != total || total != len(tarefasSinteticas) {
		t.Fatalf("páginas somam %d (%d distintos), total %d", len(ids), len(vistos), total)
	}
	mantida(t, got, fmt.Sprintf("Listei as %d tarefas.", total))
}

func TestIntegrado_PermissaoAtendenteVeMenos(t *testing.T) {
	a := novoAmbiente(t)
	adm, at := a.contar(t, a.admin, historico.Consulta{}), a.contar(t, a.atendente, historico.Consulta{})
	if at.Total != 8 || adm.Total != 12 {
		t.Fatalf("atendente %d, admin %d", at.Total, adm.Total)
	}
	quis := fmt.Sprintf("Você pode ver %d tarefas.", at.Total)
	got, rs := a.perguntar(t, a.atendente, "quantas tarefas temos?", chamar(ContarRegistros.Nome, contarTudo), texto(quis))
	mantida(t, got, quis)
	if *rs[0].Total != 8 {
		t.Fatalf("auditoria do atendente: %d", *rs[0].Total)
	}
	got, rs = a.perguntar(t, a.atendente, "quantas tarefas temos?", chamar(ContarRegistros.Nome, contarTudo), texto("O escritório tem 12 tarefas."))
	trocada(t, got, rs, FalhaNumero)
	if !strings.Contains(got, "Total: 8 registros") || strings.Contains(got, "12 ") {
		t.Fatalf("o número citado ao atendente tem de ser o dele: %s", got)
	}
}

func TestIntegrado_ReconciliacaoSoAdmin(t *testing.T) {
	a := novoAmbiente(t)
	entrada := `{"fotografiaId":"` + a.foto.String() + `"}`
	_, rs := a.perguntar(t, a.admin, "reconcilie a fotografia", chamar(ReconciliarFotografia.Nome, entrada), texto("Reconciliação feita."))
	if rs[0].Resultado != equipe.ResultadoOk || rs[0].Itens == 0 {
		t.Fatalf("admin reconcilia: %+v", rs[0])
	}
	_, rs = a.perguntar(t, a.atendente, "reconcilie a fotografia", chamar(ReconciliarFotografia.Nome, entrada), texto("Isso é só da direção."))
	if rs[0].Resultado != equipe.ResultadoNegada || rs[0].Motivo != equipe.MotivoSemAcesso {
		t.Fatalf("atendente negado: %+v", rs)
	}
}
