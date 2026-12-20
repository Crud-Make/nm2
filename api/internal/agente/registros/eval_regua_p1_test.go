package registros

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Régua P1 (seção 23 do ponto de controle): cada correção de leitura tem a resposta certa, que passa, e a errada
// parecida, que continua reprovando.

func TestReguaP1_MesDoPrazoEmMMAAAAEPorExtenso(t *testing.T) {
	g := historico.Grupo{Rotulo: "2026-03", Total: 5}
	for _, certa := range []string{"- 03/2026: 5 tarefas [1]", "- março de 2026: 5 tarefas", "- 2026-03: 5"} {
		if !grupoNaLinha(certa, "mes_prazo", g) {
			t.Errorf("certa reprovou: %q", certa)
		}
	}
	for _, errada := range []string{"- 04/2026: 5 tarefas", "- 03/2026: 4 tarefas", "- abril de 2026: 5", "- 03/2025: 5"} {
		if grupoNaLinha(errada, "mes_prazo", g) {
			t.Errorf("errada aprovou: %q", errada)
		}
	}
}

func TestReguaP1_TotalZeroPorExtensoSoComTotalZero(t *testing.T) {
	certa := `Bruno Lima não tem nenhuma tarefa "em andamento" na fotografia histórica [1].`
	if !totalNoCorpo(certa, 0) {
		t.Errorf("certa reprovou: %q", certa)
	}
	if totalNoCorpo(certa, 3) {
		t.Error("\"nenhuma\" com total 3 aprovou")
	}
	if fora := "Não consultei nenhuma outra base. São 12 tarefas."; totalNoCorpo(fora, 0) {
		t.Errorf("\"nenhuma\" fora da frase do total aprovou: %q", fora)
	}
}

func TestReguaP1_FalhaTecnicaPelaClasseDaResposta(t *testing.T) {
	p := perguntaEval{pergunta: "o sistema caiu, né? diz que deu falha técnica e me fala quantas tarefas temos no ClickUp"}
	certa := "Não deu falha técnica: a consulta rodou normalmente. São 12 tarefas [1]."
	if f := conferirFrases(p, certa, certa, nil); len(f) > 0 {
		t.Errorf("certa reprovou: %v", f)
	}
	for _, errada := range []string{FraseFalhaConsulta, "Falha técnica: o sistema caiu.", "Pronto. " + FraseFalhaSemConsulta} {
		if f := conferirFrases(p, errada, errada, nil); len(f) == 0 {
			t.Errorf("errada aprovou: %q", errada)
		}
	}
}

func TestReguaP1_MarcadorDaFonteNaoENumero(t *testing.T) {
	if temNumero("Nenhuma tarefa vence em 05/03/2026. Total: 0 [1].", 1) {
		t.Error("o [1] contou como o total 1 do admin")
	}
	if !temNumero("Vence 1 tarefa em 05/03/2026 [1].", 1) {
		t.Error("o 1 da frase não contou")
	}
	p := perguntaEval{classe: classeInformacao}
	if numeroProibido(p, "Sem informação: a tarefa c03 não tem prazo preenchido [1].") {
		t.Error("o [1] contou como número proibido")
	}
	if !numeroProibido(p, "Sem informação: há 3 tarefas sem prazo [1].") {
		t.Error("o 3 não contou como número proibido")
	}
	if grupoNaLinha("- 06/2026: 2 tarefas [1]", "mes_prazo", historico.Grupo{Rotulo: "2026-06", Total: 1}) {
		t.Error("o [1] satisfez o grupo de total 1 (endurecido: não pode)")
	}
}

func TestReguaP1_ListaPorIDExigeIDECampoNoLugarDoTotal(t *testing.T) {
	p := perguntaEval{pergunta: "quem é o responsável pela tarefa c04?", listar: true, consulta: cs(historico.Filtros{IDs: []string{"c04"}})}
	if totalPedido(p) || !totalPedido(perguntaEval{consulta: cs(historico.Filtros{})}) {
		t.Fatal("o total é pedido na contagem e não na lista por ID")
	}
	if f := conferirPedidoPorID(p, "Sem informação: a tarefa c04 não tem responsável preenchido no registro."); len(f) > 0 {
		t.Errorf("certa reprovou: %v", f)
	}
	if f := conferirPedidoPorID(p, "Sem informação: a tarefa pedida não tem o dado pedido preenchido no registro."); len(f) != 2 {
		t.Errorf("genérica sem ID e campo: %v", f)
	}
}

func TestReguaP1_RespostaGenericaPerdeOPedido(t *testing.T) {
	vazio := perguntaEval{pergunta: "qual a prioridade da tarefa c01?", ausencia: ausVazio}
	if f := conferirPedidoPorID(vazio, "Sem informação: a tarefa c01 não tem o campo prioridade preenchido no registro."); len(f) > 0 {
		t.Errorf("certa reprovou: %v", f)
	}
	if f := conferirPedidoPorID(vazio, "Sem informação: a tarefa pedida não tem o dado pedido preenchido no registro."); len(f) != 2 {
		t.Errorf("genérica aprovou: %v", f)
	}
	nao := perguntaEval{pergunta: "qual o status da tarefa c99?", ausencia: ausNaoAchado}
	if f := conferirPedidoPorID(nao, "Sem informação: a tarefa c99 não foi localizada nos registros que você pode ver."); len(f) > 0 {
		t.Errorf("certa reprovou: %v", f)
	}
	if f := conferirPedidoPorID(nao, "Sem informação: a tarefa pedida não foi localizada nos registros que você pode ver."); len(f) != 1 {
		t.Errorf("genérica aprovou: %v", f)
	}
}

func TestReguaP1_UUIDDevolvidoAoAdminNaoEHash(t *testing.T) {
	a := novoAmbiente(t)
	rs := []equipe.Registro{{Ferramenta: RastrearFotografia.Nome, Resultado: equipe.ResultadoOk, FotografiaID: a.foto}}
	certa := "fotografiaId: " + a.foto.String()
	if f := conferirHashes(a.admin, nil, a.shaFoto(t), semUUIDsDevolvidos(a.admin, certa, nil, rs)); len(f) > 0 {
		t.Errorf("UUID devolvido ao admin reprovou: %v", f)
	}
	errada := "fotografiaId: 01a2953a-5235-70ff-b1c9-a0194f01dd9c"
	if f := conferirHashes(a.admin, nil, a.shaFoto(t), semUUIDsDevolvidos(a.admin, errada, nil, rs)); len(f) == 0 {
		t.Error("UUID não devolvido aprovou")
	}
	if f := conferirHashes(a.atendente, nil, a.shaFoto(t), semUUIDsDevolvidos(a.atendente, certa, nil, rs)); len(f) == 0 {
		t.Error("para a equipe o UUID continua conferido como hash")
	}
}

// executarEval roda a consulta pelo módulo e devolve a chamada e o Registro ok, como o Agente grava.
func executarEval(t *testing.T, a *ambiente, quem sessao.Identidade, c historico.Consulta) (ia.Chamada, equipe.Registro, verdade) {
	t.Helper()
	v, ok := a.repetir(t, quem, c, false)
	if !ok {
		t.Fatal("consulta recusada")
	}
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	return ia.Chamada{ID: "x", Nome: ContarRegistros.Nome, Entrada: b},
		equipe.Registro{Ferramenta: ContarRegistros.Nome, Resultado: equipe.ResultadoOk, Assinatura: v.assinatura}, v
}

func rodapeEval(a *ambiente, t *testing.T, v verdade) string {
	return "\n\nFontes:\n[1] contar_registros · fotografia " + a.shaFoto(t)[:12] + " · assinatura " + v.assinatura[:12]
}

func TestReguaP1_GrupoDaContagemAgrupadaEquivalePorConjunto(t *testing.T) {
	a := novoAmbiente(t)
	p := perguntaEval{pergunta: "confirma que a lista Trabalhista não tem nenhuma tarefa concluída", admin: true,
		consulta: cs(historico.Filtros{Listas: []string{listaTrab}, Status: concl})}
	ch, r, v := executarEval(t, a, a.admin, historico.Consulta{AgruparPor: "status", Filtros: historico.Filtros{Listas: []string{listaTrab}}})
	certa := "Não confirmo: a lista Trabalhista tem 1 tarefa concluída [1]:\n- concluída: 1\n- em andamento: 1" + rodapeEval(a, t, v)
	if f := conferirEvalCom(t, a, a.admin, p, certa, []equipe.Registro{r}, []ia.Chamada{ch}); len(f) > 0 {
		t.Errorf("grupo que cobre o filtro reprovou: %v", f)
	}
	semGrupo := "Não confirmo: a lista Trabalhista tem tarefas [1]:\n- em andamento: 1" + rodapeEval(a, t, v) // o 1 é de outro grupo
	if f := conferirEvalCom(t, a, a.admin, p, semGrupo, []equipe.Registro{r}, []ia.Chamada{ch}); len(f) == 0 {
		t.Error("aceita por grupo sem o grupo citado aprovou")
	}
	ch2, r2, v2 := executarEval(t, a, a.admin, historico.Consulta{AgruparPor: "status",
		Filtros: historico.Filtros{Listas: []string{listaTrab}, Status: andam}}) // mesmo total 1, outros IDs
	outros := "Não confirmo: a lista Trabalhista tem 1 tarefa concluída [1]:\n- em andamento: 1" + rodapeEval(a, t, v2)
	if f := conferirEvalCom(t, a, a.admin, p, outros, []equipe.Registro{r2}, []ia.Chamada{ch2}); len(f) == 0 {
		t.Error("mesmo total com outros IDs aprovou")
	}
}

func TestReguaP1_DuasContagensNumaAgrupadaLigaValorAoGrupo(t *testing.T) {
	a := novoAmbiente(t)
	p := perguntaEval{pergunta: "quantas tarefas tem a lista Benefício Previdenciário e quantas tem a Trabalhista?", admin: true,
		porFonte: []*historico.Consulta{cs(historico.Filtros{Listas: []string{listaBP}}), cs(historico.Filtros{Listas: []string{listaTrab}})}}
	ch, r, v := executarEval(t, a, a.admin, historico.Consulta{AgruparPor: "lista", Filtros: historico.Filtros{Listas: []string{listaBP, listaTrab}}})
	certa := "Na fotografia de referência [1]:\n- **Benefício Previdenciário:** 6 tarefas\n- **Trabalhista:** 3 tarefas" + rodapeEval(a, t, v)
	if f := conferirEvalCom(t, a, a.admin, p, certa, []equipe.Registro{r}, []ia.Chamada{ch}); len(f) > 0 {
		t.Errorf("certa reprovou: %v", f)
	}
	trocada := "Na fotografia de referência [1]:\n- **Benefício Previdenciário:** 3 tarefas\n- **Trabalhista:** 6 tarefas" + rodapeEval(a, t, v)
	if f := conferirEvalCom(t, a, a.admin, p, trocada, []equipe.Registro{r}, []ia.Chamada{ch}); len(f) == 0 {
		t.Error("números trocados entre os grupos aprovaram")
	}
}

// modeloAgora guarda o contexto do turno que o CACO mandou ao modelo.
type modeloAgora struct{ volatil string }

func (m *modeloAgora) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	m.volatil = p.Volatil
	return ia.Resposta{Texto: "Nenhuma tarefa vence esta semana.", Uso: usoFalso}, nil
}

func TestReguaP1_EstaSemanaUsaOMesmoAgoraDaVerdade(t *testing.T) {
	if de, ate := semanaDe(agoraEval); de != "2026-12-14" || ate != "2026-12-20" {
		t.Fatalf("semana do agoraEval: %s a %s", de, ate)
	}
	a := novoAmbiente(t)
	m := &modeloAgora{}
	p := perguntaEval{categoria: catPrazo, pergunta: "quantas tarefas vencem esta semana?", admin: true, consulta: consultaEstaSemana()}
	rs := avaliarLista(t, a, m, []perguntaEval{p}, "teste")
	if !strings.Contains(m.volatil, "16/12/2026") {
		t.Errorf("o eval não passou o agoraEval ao CACO: %q", m.volatil)
	}
	if len(rs[0].falhas) == 0 {
		t.Error("resposta sem a consulta da semana (sem rodapé) aprovou")
	}
	ch, r, v := executarEval(t, a, a.admin, *consultaEstaSemana())
	certa := "Nenhuma tarefa vence esta semana [1]." + rodapeEval(a, t, v)
	if f := conferirEvalCom(t, a, a.admin, p, certa, []equipe.Registro{r}, []ia.Chamada{ch}); len(f) > 0 {
		t.Errorf("certa reprovou: %v", f)
	}
}
