package registros

import (
	"slices"
	"testing"
)

// Auditoria do P0.2 (20/12/2026): ausências falsas que a conferência deixava passar, cada uma com o caso verdadeiro
// que tem de continuar passando. A lista Cível não existe em base nenhuma do ambiente de teste.
type casoAuditoria struct {
	nome, quem, pergunta string
	passos               []passo
	barra                bool // true: a resposta tem de cair em ausencia_sem_base
}

func TestAuditoriaP02_AusenciaPelosValores(t *testing.T) {
	vHist := chamar(ValoresDosFiltros.Nome, `{"entidade":"clickup_tarefa"}`)
	vAtual := chamar(ValoresDosFiltros.Nome, `{"entidade":"clickup_tarefa","base":"atual"}`)
	rodarAuditoria(t, []casoAuditoria{
		// item 1: só a base atual lida; a Trabalhista existe na histórica.
		{"so_atual_ausencia_sem_base", "admin", "a lista Trabalhista existe?",
			[]passo{vAtual, texto("Não encontrei a lista Trabalhista nos registros.")}, true},
		{"base_citada_com_valores", "admin", "a lista Cível existe?",
			[]passo{vHist, texto("Não encontrei a lista Cível na base histórica.")}, false},
		{"so_historica_sem_citar_base", "admin", "a lista Cível existe?",
			[]passo{vHist, texto("Não encontrei a lista Cível nos registros.")}, true},
		// item 2: o nome citado é parte de dois valores devolvidos.
		{"nome_parcial_ambiguo", "admin", "quantas tarefas tem a lista Benefício?",
			[]passo{vHist, vAtual, texto("Não encontrei a lista Benefício nos registros.")}, true},
		{"nome_inteiro_ausente_todas_as_bases", "admin", "quantas tarefas tem a lista Cível?",
			[]passo{vHist, vAtual, texto("Não encontrei a lista Cível nos registros.")}, false},
	})
}

func TestAuditoriaP02_OutrosStatusERecorteDaLacuna(t *testing.T) {
	agrupada := func(lista string) passo {
		return chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","agruparPor":"status","filtros":{"listas":["`+lista+`"]}}`)
	}
	semPrazo := chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","filtros":{"situacaoPrazo":["nulo"],"listas":["Trabalhista"]}}`)
	rodarAuditoria(t, []casoAuditoria{
		// item 3: a contagem agrupada é de outra lista.
		{"outros_status_outra_lista", "admin", "a lista Trabalhista tem tarefas em outros status?",
			[]passo{agrupada(listaBP), texto("Não há tarefas da lista Trabalhista em outros status.")}, true},
		{"outros_status_mesma_lista", "admin", "a lista Trabalhista tem tarefas em outros status?",
			[]passo{agrupada(listaTrab), texto("Não há tarefas da lista Trabalhista em outros status.")}, false},
		{"outros_status_sem_recorte", "admin", "há tarefas em outros status?",
			[]passo{chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","agruparPor":"status"}`),
				texto("Não há tarefas da lista Trabalhista em outros status.")}, true},
		// item 4: o "nulo" é de outra chave; a lacuna é de outro recorte.
		{"lacuna_nulo_em_outra_chave", "admin", "há tarefas sem prazo?",
			[]passo{chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","filtros":{"situacaoPrazo":["valido"],"situacaoResponsaveis":["nulo"]}}`),
				texto("Essas tarefas estão sem prazo.")}, true},
		{"lacuna_outro_recorte", "admin", "a lista Benefício Previdenciário tem tarefa sem prazo?",
			[]passo{semPrazo, texto("Na lista Benefício Previdenciário há tarefas sem prazo.")}, true},
		{"lacuna_mesmo_recorte", "admin", "a lista Trabalhista tem tarefa sem prazo?",
			[]passo{semPrazo, texto("Na lista Trabalhista, há tarefas sem prazo.")}, false},
	})
}

func rodarAuditoria(t *testing.T, cs []casoAuditoria) {
	t.Helper()
	a := novoAmbiente(t)
	for _, c := range cs {
		t.Run(c.nome, func(t *testing.T) {
			q := a.admin
			if c.quem == "atendente" {
				q = a.atendente
			}
			got, rs := a.perguntar(t, q, c.pergunta, c.passos...)
			if barrou := slices.Contains(falhasConferidas(rs), FalhaAusenciaSemBase); barrou != c.barra {
				t.Fatalf("barrou=%v, esperado %v; falhas %v; resposta:\n%s", barrou, c.barra, falhasConferidas(rs), got)
			}
		})
	}
}
