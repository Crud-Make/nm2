package agente

import (
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// emParalelo roda f duas vezes ao mesmo tempo, cada uma na sua conexão do pool, e devolve os dois erros.
func emParalelo(f func(i int) error) [2]error {
	var errs [2]error
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { errs[i] = f(i) })
	}
	wg.Wait()
	return errs
}

// umVenceOutroBloqueado confere que uma chamada passou e a outra recebeu um dos motivos aceitos.
func umVenceOutroBloqueado(t *testing.T, errs [2]error, motivos ...string) {
	t.Helper()
	venceu := 0
	for _, err := range errs {
		if err == nil {
			venceu++
			continue
		}
		b, ok := errors.AsType[*ErroBloqueio](err)
		if !ok || (b.Motivo != motivos[0] && (len(motivos) < 2 || b.Motivo != motivos[1])) {
			t.Errorf("perdedor = %v, quero um de %v", err, motivos)
		}
	}
	if venceu != 1 {
		t.Errorf("venceram %d, quero 1: %v", venceu, errs)
	}
}

func preparar(t *testing.T) (ambiente, pgtype.UUID) {
	t.Helper()
	a := novoAmbiente(t)
	a.canais[a.tenantA] = true
	return a, novoUsuario(t, a.pool, a.tenantA, "Admin A")
}

// Decisão 003: dois publicando ao mesmo tempo, a linha do agente travada; só um publica.
func TestPublicarAoMesmoTempo(t *testing.T) {
	a, u := preparar(t)
	if _, err := a.m.SalvarRascunho(t.Context(), a.tenantA, u, PapelAtendimento, instrucoesNovas, nil); err != nil {
		t.Fatal(err)
	}
	errs := emParalelo(func(int) error {
		_, err := a.m.Publicar(t.Context(), a.tenantA, u, PapelAtendimento)
		return err
	})
	umVenceOutroBloqueado(t, errs, MotivoSemRascunho, MotivoIgual)
	if vs := a.versoes(t, "admin-a", PapelAtendimento); len(vs) != 2 || vs[0].Status != "publicada" || vs[1].Status != "superada" {
		t.Errorf("histórico = %+v", vs)
	}
}

// Dois revertendo para a mesma versão: o segundo vê a cópia já publicada (igual) e desfaz a sua.
func TestReverterAoMesmoTempo(t *testing.T) {
	a, u := preparar(t)
	if _, err := a.m.SalvarRascunho(t.Context(), a.tenantA, u, PapelAtendimento, instrucoesNovas, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := a.m.Publicar(t.Context(), a.tenantA, u, PapelAtendimento); err != nil {
		t.Fatal(err)
	}
	errs := emParalelo(func(int) error {
		_, err := a.m.Reverter(t.Context(), a.tenantA, u, PapelAtendimento, 1)
		return err
	})
	umVenceOutroBloqueado(t, errs, MotivoIgual)
	g := a.listar(t, "admin-a")[PapelAtendimento]
	if g.VersaoPublicada != 3 || g.Rascunho != nil || len(a.versoes(t, "admin-a", PapelAtendimento)) != 3 {
		t.Errorf("depois dos dois reverter = %+v", g)
	}
}

// Dois salvando ao mesmo tempo: um rascunho só, com o texto inteiro de um deles (o último a gravar).
func TestSalvarAoMesmoTempo(t *testing.T) {
	a, u := preparar(t)
	textos := [2]string{instrucoesNovas + " Primeiro.", instrucoesNovas + " Segundo."}
	errs := emParalelo(func(i int) error {
		_, err := a.m.SalvarRascunho(t.Context(), a.tenantA, u, PapelAtendimento, textos[i], nil)
		return err
	})
	if errs[0] != nil || errs[1] != nil {
		t.Fatalf("salvar = %v", errs)
	}
	vs := a.versoes(t, "admin-a", PapelAtendimento)
	if len(vs) != 2 || vs[0].Numero != 2 || vs[0].Status != StatusRascunho {
		t.Fatalf("versões = %+v, quero a 1 e um rascunho só", vs)
	}
	if vs[0].Instrucoes != textos[0] && vs[0].Instrucoes != textos[1] {
		t.Errorf("rascunho = %q, quero o texto de um dos dois, inteiro", vs[0].Instrucoes)
	}
}
