package tarefa

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// QA da 055-C contra o Postgres: relação e dono privados e voto com histórico.

func TestRelacaoComTarefaPrivadaNaoVazaParaQuemNaoEMembro(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	x, publica := tarefaNaEntrada(t, pool, c, Nova{}), tarefaNaEntrada(t, pool, c, Nova{})
	y, _ := tarefaPrivada(t, pool, c)
	relacao := campoDoEspaco(t, pool, c, "Ligadas", TipoCampoRelacao, `{}`, false)
	if _, err := PreencherCampo(t.Context(), pool, d, c.quem(), x, relacao, []byte(ids(publica, y))); err != nil {
		t.Fatal(err)
	}
	fora := atendenteNovo(t, pool, c.escritorio)
	f, err := VerTarefaCompleta(t.Context(), pool, fora, x)
	if err != nil {
		t.Fatal(err)
	}
	ficha, _ := json.Marshal(f.Campos)
	if strings.Contains(string(ficha), y.String()) || !strings.Contains(string(ficha), publica.String()) ||
		!strings.Contains(string(ficha), `{"semAcesso":true}`) {
		t.Fatalf("atendente fora do privado não vê o id na ficha: %s", ficha)
	}
	h := historicoDaAtividade(t, pool, fora, x)
	if strings.Contains(h, y.String()) || !strings.Contains(h, `{"semAcesso":true}`) {
		t.Fatalf("atendente fora do privado não vê o id na Atividade: %s", h)
	}
	if h := historicoDaAtividade(t, pool, c.quem(), x); !strings.Contains(h, y.String()) {
		t.Fatalf("o admin vê o privado e deve ler o id: %s", h)
	}
	// Quem não vê a tarefa privada não a tira ao regravar nem ao limpar, e a resposta não a mostra.
	v, err := PreencherCampo(t.Context(), pool, d, fora, x, relacao, []byte(ids(publica)))
	if err != nil || strings.Contains(string(v.Valor), y.String()) {
		t.Fatalf("resposta do PUT: %s %v", v.Valor, err)
	}
	if _, err := PreencherCampo(t.Context(), pool, d, fora, x, relacao, nil); err != nil {
		t.Fatal(err)
	}
	if g := valorDe(t, pool, c.escritorio, x, relacao); g != ids(y) {
		t.Fatalf("a tarefa privada saiu do valor: %s", g)
	}
}

func TestCamposDaListaSemIdDoDonoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	q := db.New(pool)
	espaco, _, _ := privado(t, pool, c)
	campo := novoCampo(t, q, c.escritorio, "Sigilo", db.CriarCampoParams{EspacoID: espaco}).ID
	acrescentar(t, q, c.escritorio, campo, c.lista)
	dono := func(cs []CampoEmVigor) DonoCampo {
		for _, x := range cs {
			if x.ID == campo.String() {
				return x.Dono
			}
		}
		t.Fatalf("o campo acrescentado não está em vigor: %+v", cs)
		return DonoCampo{}
	}
	cs, err := ListarCamposDaLista(t.Context(), pool, atendenteNovo(t, pool, c.escritorio), c.lista)
	if err != nil || dono(cs) != (DonoCampo{Tipo: NoEspaco}) {
		t.Fatalf("o dono privado saiu com id para quem não é membro: %+v %v", cs, err)
	}
	cs, err = ListarCamposDaLista(t.Context(), pool, c.quem(), c.lista)
	if err != nil || dono(cs).ID != espaco.String() {
		t.Fatalf("o admin deve ver o id do dono: %+v %v", cs, err)
	}
}

func TestVotoGravaHistoricoEPublicaEvento(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	tarefa := tarefaNaEntrada(t, pool, c, Nova{})
	votacao := campoDoEspaco(t, pool, c, "Prioridade do sócio", TipoCampoVotacao, `{}`, false)
	antes := contarEventos(t, pool, c.tenant, EventoAtualizada)
	for _, votar := range []bool{true, true, false, false} {
		if _, err := VotarCampo(t.Context(), pool, c.quem(), tarefa, votacao, votar); err != nil {
			t.Fatal(err)
		}
	}
	if n := historicoDoCampo(t, pool, c, tarefa, votacao); n != 2 {
		t.Fatalf("histórico do voto = %d, quero 2 (votar e tirar; repetir não grava)", n)
	}
	if n := contarEventos(t, pool, c.tenant, EventoAtualizada); n != antes+2 {
		t.Fatalf("tarefa.atualizada.v1 = %d, quero %d", n, antes+2)
	}
	h := historicoDaAtividade(t, pool, c.quem(), tarefa)
	if !strings.Contains(h, `"depois":["`+c.usuario.String()+`"]`) {
		t.Fatalf("o depois do voto é quem votou: %s", h)
	}
}
