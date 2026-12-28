package tarefa

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// resumoPedidoPor gera o resumo pelo admin (que vê tudo) e devolve o que foi para a IA.
func resumoPedidoPor(t *testing.T, s *cenarioConsulta, painel pgtype.UUID) string {
	t.Helper()
	falso := iateste.Novo(iateste.Texto("Resumo."))
	if _, err := GerarResumoPainel(t.Context(), s.pool, Donos{}, ResumoIA{Modelo: falso}, s.c.quem(), painel); err != nil {
		t.Fatal(err)
	}
	return falso.Pedidos()[0].Mensagens[0].Texto
}

// O resumo é um por painel e quem lê pode não ver o espaço privado: o do escritório sai sem ele, mesmo gerado pelo
// admin; o de um nó do espaço privado (só membros abrem) e o painel privado do criador saem inteiros.
func TestResumoPainelSemEspacoPrivadoQuandoOutrosLeem(t *testing.T) {
	s := novoCenarioConsulta(t)
	s.exec(t, `UPDATE tarefas SET prazo = $2 WHERE id = $1`, s.tarefas["Privada"], diaSP(-1))
	q := db.New(s.pool)
	casos := []struct {
		nome         string
		p            db.CriarVisualizacaoParams
		alfa, sigilo bool
	}{
		{"escritório", db.CriarVisualizacaoParams{}, true, false},
		{"espaço aberto", db.CriarVisualizacaoParams{EspacoID: s.c.espaco}, true, false},
		{"espaço privado", db.CriarVisualizacaoParams{EspacoID: s.privEspaco}, false, true},
		{"lista do espaço privado", db.CriarVisualizacaoParams{ListaID: s.listaPriv}, false, true},
		{"privado do criador", db.CriarVisualizacaoParams{Privada: true}, true, true},
	}
	for _, c := range casos {
		c.p.Tipo = tipoPainel
		enviado := resumoPedidoPor(t, s, novaVisualizacao(t, q, s.c.escritorio, c.nome, c.p).ID)
		if strings.Contains(enviado, "Alfa") != c.alfa || strings.Contains(enviado, "Privada") != c.sigilo {
			t.Errorf("%s: quero aberta=%v privada=%v, foi %s", c.nome, c.alfa, c.sigilo, enviado)
		}
	}
}

// O filtro "eu" do painel do escritório continua sendo quem gera, mesmo sem ver o espaço privado.
func TestResumoPainelDoEscritorioMantemOFiltroEu(t *testing.T) {
	s := novoCenarioConsulta(t)
	painel := novaVisualizacao(t, db.New(s.pool), s.c.escritorio, "Meu", db.CriarVisualizacaoParams{Tipo: tipoPainel,
		Config: []byte("{" + strings.Replace(filtroCard("responsavel", "e", `"eu"`), `,"filtro"`, `"filtroGlobal"`, 1) + "}")})
	if enviado := resumoPedidoPor(t, s, painel.ID); !strings.Contains(enviado, "Alfa") {
		t.Fatalf("o filtro eu perdeu a tarefa de quem gerou: %s", enviado)
	}
}

// O painel privado do criador aberto para a equipe perde o resumo, que pode citar tarefa de espaço privado.
func TestAbrirPainelPrivadoApagaOResumo(t *testing.T) {
	s := novoCenarioConsulta(t)
	painel := novaVisualizacao(t, db.New(s.pool), s.c.escritorio, "Meu", db.CriarVisualizacaoParams{Tipo: tipoPainel, Privada: true}).ID
	resumoPedidoPor(t, s, painel)
	renomear, abrir := EdicaoVisualizacao{Nome: ptr("Nosso")}, EdicaoVisualizacao{Privada: ptr(false)}
	for _, passo := range []struct {
		e    EdicaoVisualizacao
		fica bool
	}{{renomear, true}, {abrir, false}} {
		if _, err := EditarVisualizacao(t.Context(), s.pool, Donos{}, s.c.quem(), painel, passo.e); err != nil {
			t.Fatal(err)
		}
		if r, err := LerResumoPainel(t.Context(), s.pool, Donos{}, s.c.quem(), painel); err != nil || (r != nil) != passo.fica {
			t.Fatalf("resumo depois de %+v = %+v %v, quero guardado=%v", passo.e, r, err, passo.fica)
		}
	}
}
