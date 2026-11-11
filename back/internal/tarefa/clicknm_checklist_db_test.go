package tarefa

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 055-B, parte B1: checklist de um nível com ordem, duplicar, tags e tipos com teto, tempo em status e o 401.

func TestChecklistUmNivelOrdemEFeito(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	tf := novaB1(t, pool, c, Nova{Descricao: "Contestação"})
	id := uuidDe(t, tf.ID)
	ck, err := CriarChecklist(t.Context(), pool, c.quem(), id, " Passos ", []string{"Ler", "Escrever"})
	if err != nil {
		t.Fatal(err)
	}
	if ck.Nome != "Passos" || len(ck.Itens) != 2 || ck.Itens[0].Texto != "Ler" || ck.Itens[0].Ordem >= ck.Itens[1].Ordem {
		t.Fatalf("checklist = %+v", ck)
	}
	ckID, ler := uuidDe(t, ck.ID), uuidDe(t, ck.Itens[0].ID)
	filho, err := CriarItem(t.Context(), pool, c.quem(), ckID, NovoItem{Texto: "Inicial", PaiID: ler})
	if err != nil || filho.PaiID != ck.Itens[0].ID {
		t.Fatalf("item filho = %+v %v", filho, err)
	}
	_, err = CriarItem(t.Context(), pool, c.quem(), ckID, NovoItem{Texto: "Neto", PaiID: uuidDe(t, filho.ID)})
	regra(t, err, tituloNivelItem)
	// o item que tem filho não desce para debaixo de outro
	_, err = EditarItem(t.Context(), pool, c.quem(), ler, EdicaoItem{MudarPai: true, PaiID: uuidDe(t, ck.Itens[1].ID)})
	regra(t, err, tituloNivelItem)
	primeiro, err := EditarItem(t.Context(), pool, c.quem(), uuidDe(t, ck.Itens[1].ID), EdicaoItem{Posicao: &Posicao{}, Feito: ptr(true)})
	if err != nil || !primeiro.Feito || primeiro.FeitoPor == nil || primeiro.FeitoPor.Nome != "Dra. Ana" || primeiro.Ordem >= ck.Itens[0].Ordem {
		t.Errorf("mover para o início e marcar feito = %+v %v", primeiro, err)
	}
	conferirFichaDoChecklist(t, pool, c, id)
	if err := ApagarChecklist(t.Context(), pool, c.quem(), ckID); err != nil {
		t.Fatal(err)
	}
	if _, err := EditarItem(t.Context(), pool, c.quem(), ler, EdicaoItem{Feito: ptr(true)}); !errors.Is(err, ErrChecklistNaoEncontrado) {
		t.Errorf("item do checklist apagado = %v, quero 404", err)
	}
}

func conferirFichaDoChecklist(t *testing.T, pool *pgxpool.Pool, c clicknm, id pgtype.UUID) {
	t.Helper()
	f, err := VerTarefaCompleta(t.Context(), pool, c.quem(), id)
	if err != nil || len(f.Checklists) != 1 || f.Checklist.Total != 3 || f.Checklist.Feitos != 1 || f.Checklists[0].Itens[0].Texto != "Escrever" {
		t.Errorf("ficha = %+v %+v %v", f.Checklist, f.Checklists, err)
	}
}

func TestDuplicarCopiaChecklistsESubtarefas(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	st := statusPorNome(t, pool, c, noLista, c.lista)
	orig := novaB1(t, pool, c, Nova{Descricao: "Recurso", ResponsavelID: c.usuario,
		NovaClickNM: NovaClickNM{ListaID: c.lista, StatusID: uuidDe(t, st["Em andamento"])}})
	id := uuidDe(t, orig.ID)
	novaB1(t, pool, c, Nova{Descricao: "Filha", NovaClickNM: NovaClickNM{TarefaPaiID: id}})
	ck, err := CriarChecklist(t.Context(), pool, c.quem(), id, "Passos", []string{"Um"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := EditarItem(t.Context(), pool, c.quem(), uuidDe(t, ck.Itens[0].ID), EdicaoItem{Feito: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	chave := "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c11"
	cp, err := DuplicarTarefa(t.Context(), pool, c.quem(), id, true, true, chave)
	if err != nil || cp.Descricao != "Recurso (cópia)" || cp.StatusID != st["A fazer"] || cp.Subtarefas.Total != 1 ||
		cp.Checklist.Total != 1 || cp.Checklist.Feitos != 0 || len(cp.Responsaveis) != 1 {
		t.Fatalf("cópia = %+v %v", cp, err)
	}
	de, err := DuplicarTarefa(t.Context(), pool, c.quem(), id, true, true, chave)
	if err != nil || de.ID != cp.ID {
		t.Errorf("repetir a chave = %s %v, quero a mesma cópia %s", de.ID, err, cp.ID)
	}
	if n := len([]rune(nomeDaCopia(strings.Repeat("a", 500)))); n != 500 {
		t.Errorf("nome da cópia com 500 = %d caracteres", n)
	}
}

func TestTagsETiposTetoRepetidoETenant(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	g := gestorDe(c.escritorio)
	if _, err := CriarTag(t.Context(), pool, g, c.espaco, "Prazo", "#00ff00"); err != nil {
		t.Fatal(err)
	}
	var conflito *errConflito
	if _, err := CriarTag(t.Context(), pool, g, c.espaco, "PRAZO", "#00ff00"); !errors.As(err, &conflito) {
		t.Errorf("tag repetida = %v, quero 409", err)
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO tags_tarefa (tenant_id, espaco_id, nome, cor)
		SELECT $1, $2, 't' || g, '#000000' FROM generate_series(2, 500) g`, c.tenant, c.espaco); err != nil {
		t.Fatal(err)
	}
	_, err := CriarTag(t.Context(), pool, g, c.espaco, "Mais uma", "#000000")
	regra(t, err, tituloTetoTags)
	for i := range maxTipos {
		if _, err := CriarTipo(t.Context(), pool, g, "Tipo "+string(rune('A'+i)), nil); err != nil {
			t.Fatal(err)
		}
	}
	_, err = CriarTipo(t.Context(), pool, g, "Vinte e um", nil)
	regra(t, err, tituloTetoTipos)
	b := novoClickNM(t, pool)
	doB := gestorDe(b.escritorio)
	if _, err := ListarTags(t.Context(), pool, doB, c.espaco); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Errorf("tags do espaço de A pelo B = %v, quero 404", err)
	}
	tipos, err := ListarTipos(t.Context(), pool, b.tenant)
	if err != nil || len(tipos) != 0 {
		t.Errorf("tipos do B = %v %v, quero nenhum", tipos, err)
	}
	if err := ApagarTipo(t.Context(), pool, b.tenant, uuidDe(t, listarUmTipo(t, pool, c))); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Errorf("apagar tipo de A pelo B = %v, quero 404", err)
	}
}

func listarUmTipo(t *testing.T, pool *pgxpool.Pool, c clicknm) string {
	t.Helper()
	ts, err := ListarTipos(t.Context(), pool, c.tenant)
	if err != nil || len(ts) == 0 {
		t.Fatal(err)
	}
	return ts[0].ID
}

func TestTempoEmStatusSomaAsJanelas(t *testing.T) {
	a, b := "0192b6a0-0000-7000-8000-00000000000a", "0192b6a0-0000-7000-8000-00000000000b"
	t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	linhas := []struct {
		antes, depois string
		em            time.Time
	}{{a, b, t0.Add(time.Hour)}, {b, a, t0.Add(3 * time.Hour)}}
	tf := Tarefa{StatusID: a, CriadaEm: t0}
	got := somarJanelas(tf, len(linhas), func(i int) (string, string, time.Time) {
		return linhas[i].antes, linhas[i].depois, linhas[i].em
	}, t0.Add(4*time.Hour))
	if len(got) != 2 || got[0].StatusID != a || got[0].Segundos != 2*3600 || got[1].Segundos != 2*3600 {
		t.Errorf("tempo em status = %+v, quero A 2 h e B 2 h", got)
	}
}

func TestRotasDaTarefaCompleta401(t *testing.T) {
	pool := testebanco.Pool(t)
	h := servidor.New(pool, "teste", RotasClickNMTarefa(sessoesFalsas{}, pool, equipeDoPool(pool))...)
	zero := "00000000-0000-0000-0000-000000000000"
	for _, rt := range RotasClickNMTarefa(sessoesFalsas{}, pool, equipeDoPool(pool)) {
		r := httptest.NewRequestWithContext(t.Context(), rt.Metodo, strings.ReplaceAll(rt.Caminho, "{id}", zero), strings.NewReader(`{}`))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", rt.Metodo, rt.Caminho, w.Code)
		}
	}
}
