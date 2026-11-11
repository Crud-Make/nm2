package tarefa

import (
	"testing"

	"github.com/Crud-Make/nm2/back/internal/tarefa/clickup/clickupteste"
)

// Spec 055-K, fase campos: o campo do workspace do ClickUp (cf-texto, nas listas 9101 do espaço 7001 e 9201 do 7002)
// vira do escritório e é acrescentado às duas listas; o que só aparece no 7001 fica no espaço. Rodar de novo não
// duplica nem troca o dono, e o valor da tarefa da lista do outro espaço é gravado.
func TestImportarCampoDoWorkspaceViraDoEscritorio(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.ComDoisEspacos()
	anaNaEquipe(t, it)
	if err := it.rodar(t, 1); err != nil {
		t.Fatal(err)
	}
	conferirCampoDoWorkspace(t, it)
	campos := it.contar(t, `SELECT count(*) FROM campos WHERE tenant_id = $1`)

	it.retomar(t)
	if err := it.rodar(t, 1); err != nil {
		t.Fatal(err)
	}
	conferirCampoDoWorkspace(t, it)
	if n := it.contar(t, `SELECT count(*) FROM campos WHERE tenant_id = $1`); n != campos {
		t.Fatalf("segunda rodada: %d campos, antes %d", n, campos)
	}
}

func conferirCampoDoWorkspace(t *testing.T, it *importacaoTeste) {
	t.Helper()
	if l, _ := it.estado(t); l.Estado != "concluida" {
		t.Fatalf("estado = %s, quer concluida", l.Estado)
	}
	const doMapa = `(SELECT id_interno FROM importacoes_mapa WHERE tenant_id = $1 AND fonte = 'clickup' AND tipo = '`
	campo := doMapa + `campo' AND id_externo = 'cf-texto')`
	if n := it.contar(t, `SELECT count(*) FROM campos WHERE tenant_id = $1 AND id = `+campo+`
		AND espaco_id IS NULL AND pasta_id IS NULL AND lista_id IS NULL`); n != 1 {
		t.Fatal("cf-texto não ficou do escritório")
	}
	if n := it.contar(t, `SELECT count(*) FROM campos_listas WHERE tenant_id = $1 AND campo_id = `+campo+`
		AND lista_id IN (`+doMapa+`lista' AND id_externo IN ('`+clickupteste.ListaID+`', '`+clickupteste.ListaDoEspacoDois+`')))`); n != 2 {
		t.Fatalf("cf-texto acrescentado a %d listas, quer 2", n)
	}
	if n := it.contar(t, `SELECT count(*) FROM campos_listas WHERE tenant_id = $1`); n != 2 {
		t.Fatalf("campos_listas = %d, quer só os 2 do cf-texto (o campo de um espaço só fica herdado)", n)
	}
	espaco := doMapa + `espaco' AND id_externo = '` + clickupteste.EspacoID + `')`
	if n := it.contar(t, `SELECT count(*) FROM campos WHERE tenant_id = $1 AND espaco_id = `+espaco+`
		AND id = `+doMapa+`campo' AND id_externo = 'cf-numero')`); n != 1 {
		t.Fatal("cf-numero, só do espaço 7001, saiu do espaço")
	}
	if n := it.contar(t, `SELECT count(*) FROM tarefas_campos_valores WHERE tenant_id = $1 AND campo_id = `+campo+`
		AND tarefa_id = `+doMapa+`tarefa' AND id_externo = 't5') AND valor = '"0009999-00.2026.8.26.0100"'::jsonb`); n != 1 {
		t.Fatal("o valor de cf-texto na tarefa t5 (lista do outro espaço) não foi gravado")
	}
}
