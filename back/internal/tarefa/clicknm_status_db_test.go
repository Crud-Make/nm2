package tarefa

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-A1, itens 3 a 6, contra o Postgres: herança, ajuste com mapa, regras do 422 e templates.

func (c clicknm) quem() sessao.Identidade {
	return sessao.Identidade{TenantID: c.tenant, UsuarioID: c.usuario, Papel: sessao.Admin}
}

func uuidDe(t *testing.T, s string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := id.Scan(s); err != nil {
		t.Fatalf("uuid %q: %v", s, err)
	}
	return id
}

// statusPorNome devolve nome → id dos status em vigor no nó.
func statusPorNome(t *testing.T, pool *pgxpool.Pool, c clicknm, tipo string, id pgtype.UUID) map[string]string {
	t.Helper()
	cs, err := VerStatus(t.Context(), pool, c.quem(), tipo, id)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	for _, s := range cs.Itens {
		m[s.Nome] = s.ID
	}
	return m
}

// naEntrada cria a tarefa e a leva para a Entrada (primeiro status do grupo).
func naEntrada(t *testing.T, pool *pgxpool.Pool, c clicknm, p db.CriarTarefaParams) pgtype.UUID {
	t.Helper()
	q := db.New(pool)
	tf := criar(t, q, c.escritorio, p)
	if _, err := q.MoverTarefasSemListaParaEntrada(t.Context(), db.MoverTarefasSemListaParaEntradaParams{TenantID: c.tenant, ListaID: c.lista, TarefaID: tf.ID}); err != nil {
		t.Fatal(err)
	}
	return tf.ID
}

func lugarDe(t *testing.T, pool *pgxpool.Pool, c clicknm, id pgtype.UUID) db.TravarLugarTarefaRow {
	t.Helper()
	l, err := db.New(pool).TravarLugarTarefa(t.Context(), db.TravarLugarTarefaParams{TenantID: c.tenant, ID: id})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func regra(t *testing.T, err error, titulo string) {
	t.Helper()
	if e, ok := errors.AsType[*ErrRegraClickNM](err); !ok || e.Titulo != titulo {
		t.Fatalf("esperado 422 %q, veio %v", titulo, err)
	}
}

// conferirDono exige que o nó mostre os status de quem é esperado (herdado quando o dono é outro nó).
func conferirDono(t *testing.T, pool *pgxpool.Pool, c clicknm, tipo string, id pgtype.UUID, donoTipo string, dono pgtype.UUID, nomes ...string) {
	t.Helper()
	cs, err := VerStatus(t.Context(), pool, c.quem(), tipo, id)
	if err != nil || cs.Herdado != (donoTipo != tipo) || cs.DonoTipo != donoTipo || cs.DonoID != dono.String() || len(cs.Itens) != len(nomes) {
		t.Fatalf("%s: esperado dono %s %s com %v, veio %+v %v", tipo, donoTipo, dono, nomes, cs, err)
	}
	for i, s := range cs.Itens {
		if s.Nome != nomes[i] {
			t.Fatalf("%s[%d] = %s, esperado %s", tipo, i, s.Nome, nomes[i])
		}
	}
}

func proprios(status []EntradaStatus, mapa ...ItemMapa) PedidoStatus {
	sim := true
	return PedidoStatus{Proprios: &sim, Status: status, Mapa: mapa}
}

func novaLista(t *testing.T, pool *pgxpool.Pool, c clicknm, pasta pgtype.UUID, ordem string) pgtype.UUID {
	t.Helper()
	id, err := db.New(pool).CriarLista(t.Context(), db.CriarListaParams{TenantID: c.tenant, EspacoID: c.espaco, PastaID: pasta, Nome: "Lista " + ordem, Ordem: ordem})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestStatusHerdaDoEspacoEDaPastaPropria(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	simples := []string{"A fazer", "Em andamento", "Concluído"}
	conferirDono(t, pool, c, noLista, c.lista, noEspaco, c.espaco, simples...)
	pasta, err := db.New(pool).CriarPasta(ctx, db.CriarPastaParams{TenantID: c.tenant, EspacoID: c.espaco, Nome: "Casos", Ordem: "a"})
	if err != nil {
		t.Fatal(err)
	}
	lista := novaLista(t, pool, c, pasta, "a1")
	conferirDono(t, pool, c, noLista, lista, noEspaco, c.espaco, simples...)
	conferirDono(t, pool, c, noPasta, pasta, noEspaco, c.espaco, simples...)
	novos := []EntradaStatus{{Nome: "Novo", Cor: "#aabbcc", Grupo: GrupoNaoIniciado}, {Nome: "Feito", Cor: "#112233", Grupo: GrupoFechado}}
	if _, err := AjustarStatus(ctx, pool, c.quem(), noPasta, pasta, proprios(novos)); err != nil {
		t.Fatal(err)
	}
	conferirDono(t, pool, c, noPasta, pasta, noPasta, pasta, "Novo", "Feito")
	conferirDono(t, pool, c, noLista, lista, noPasta, pasta, "Novo", "Feito")
	conferirDono(t, pool, c, noLista, c.lista, noEspaco, c.espaco, simples...)
}

func TestAjustarStatusExigeMapaELevaAsTarefas(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	st := statusPorNome(t, pool, c, noEspaco, c.espaco)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	if _, err := MudarLugar(ctx, pool, c.quem(), tarefa, uuidDe(t, st["Em andamento"]), pgtype.UUID{}); err != nil {
		t.Fatal(err)
	}
	ficam := []EntradaStatus{{ID: st["A fazer"], Nome: "A fazer", Cor: "#aabbcc", Grupo: GrupoNaoIniciado},
		{ID: st["Concluído"], Nome: "Concluído", Cor: "#112233", Grupo: GrupoFechado}}
	_, err := AjustarStatus(ctx, pool, c.quem(), noEspaco, c.espaco, proprios(ficam))
	e, ok := errors.AsType[*ErrRegraClickNM](err)
	if !ok || e.Titulo != tituloMapaFaltando || !slices.Equal(e.Faltam, []string{st["Em andamento"]}) {
		t.Fatalf("esperado 422 com faltam [%s], veio %v", st["Em andamento"], err)
	}
	w := httptest.NewRecorder()
	falharClickNM(w, httptest.NewRequestWithContext(ctx, http.MethodPut, "/", nil), "ajustar status", err)
	var corpo struct {
		Faltam []string `json:"faltam"`
	}
	if w.Code != http.StatusUnprocessableEntity || json.Unmarshal(w.Body.Bytes(), &corpo) != nil || !slices.Equal(corpo.Faltam, e.Faltam) {
		t.Fatalf("422 sem faltam: %d %s", w.Code, w.Body.String())
	}
	if l := lugarDe(t, pool, c, tarefa); l.StatusID.String() != st["Em andamento"] {
		t.Fatalf("o 422 não podia mexer na tarefa: %v", l.StatusID)
	}
	mapa := ItemMapa{DeStatusID: st["Em andamento"], ParaStatusID: st["A fazer"]}
	cs, err := AjustarStatus(ctx, pool, c.quem(), noEspaco, c.espaco, proprios(ficam, mapa))
	if err != nil || len(cs.Itens) != 2 {
		t.Fatalf("ajuste com mapa: %+v %v", cs, err)
	}
	if l := lugarDe(t, pool, c, tarefa); l.StatusID.String() != st["A fazer"] || l.ListaID != c.lista {
		t.Fatalf("a tarefa da lista herdeira devia ir para A fazer: %+v", l)
	}
	if tf, err := Ver(ctx, pool, c.tenant, tarefa); err != nil || tf.Status != "pendente" {
		t.Fatalf("o status da 045 devia seguir o grupo: %+v %v", tf, err)
	}
}

func TestAjustarStatusRegrasDo422(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	nao := false
	_, err := AjustarStatus(ctx, pool, c.quem(), noEspaco, c.espaco, PedidoStatus{Proprios: &nao})
	regra(t, err, tituloEspacoHerda)
	semFechado := []EntradaStatus{{Nome: "A fazer", Cor: "#aabbcc", Grupo: GrupoNaoIniciado}, {Nome: "Indo", Cor: "#aabbcc", Grupo: GrupoAtivo}}
	_, err = AjustarStatus(ctx, pool, c.quem(), noLista, c.lista, proprios(semFechado))
	regra(t, err, tituloConjuntoStatus)
	repetido := []EntradaStatus{{Nome: "A fazer", Cor: "#aabbcc", Grupo: GrupoNaoIniciado}, {Nome: "a FAZER", Cor: "#aabbcc", Grupo: GrupoFechado}}
	_, err = AjustarStatus(ctx, pool, c.quem(), noLista, c.lista, proprios(repetido))
	regra(t, err, tituloNomeStatus)
	if cs, err := VerStatus(ctx, pool, c.quem(), noLista, c.lista); err != nil || !cs.Herdado || len(cs.Itens) != 3 {
		t.Fatalf("os 422 não podiam mudar a lista: %+v %v", cs, err)
	}
}

func TestModelosSemeiamUmaVezENomeRepetido(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	e := novoEscritorio(t, pool)
	var ids [2][]string
	for i := range 2 {
		ms, err := ListarModelos(ctx, pool, e.tenant)
		if err != nil || len(ms) != 4 {
			t.Fatalf("chamada %d: %d templates, esperado 4 (%v)", i+1, len(ms), err)
		}
		for _, m := range ms {
			if !m.DeFabrica || len(m.Itens) == 0 {
				t.Fatalf("template de fábrica incompleto: %+v", m)
			}
			ids[i] = append(ids[i], m.ID)
		}
	}
	if !slices.Equal(ids[0], ids[1]) {
		t.Fatalf("a segunda leitura semeou de novo: %v %v", ids[0], ids[1])
	}
	m, err := SalvarModelo(ctx, pool, c.quem(), "Meu fluxo", noEspaco, c.espaco, pgtype.UUID{})
	if err != nil || m.DeFabrica || len(m.Itens) != 3 {
		t.Fatalf("salvar template: %+v %v", m, err)
	}
	_, err = SalvarModelo(ctx, pool, c.quem(), "Meu fluxo", noEspaco, c.espaco, pgtype.UUID{})
	regra(t, err, tituloModeloRepetido)
	_, err = SalvarModelo(ctx, pool, c.quem(), "Simples", noEspaco, c.espaco, pgtype.UUID{})
	regra(t, err, tituloModeloRepetido)
}
