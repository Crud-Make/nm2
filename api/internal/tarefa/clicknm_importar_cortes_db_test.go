package tarefa

import (
	"slices"
	"testing"
)

// Spec 102, cenários 22 e 23: o que entra pela metade (pessoa do campo sem par, texto cortado) aparece no relatório.

// Do campo de pessoas entra quem tem par, e quem não está na equipe vai ao relatório como o responsável.
func TestCampoDePessoasApontaQuemNaoTemPar(t *testing.T) {
	it := novaImportacaoTeste(t)
	comEquipe(t, it)
	it.s.Trocar(paginaT1, `"name":"Revisor","type":"users","type_config":{},"date_created":"1730000000000","hide_from_guests":false,"value":[`,
		`"name":"Revisor","type":"users","type_config":{},"date_created":"1730000000000","hide_from_guests":false,"value":[{"id":104,"username":"Davi Externo","email":"davi@fora.test"},`)
	_, r := it.rodarAteOFim(t)
	if !slices.Contains(r.PessoasSemPar, pessoaSemPar{Nome: "Davi Externo", Email: "davi@fora.test"}) {
		t.Errorf("sem par = %+v, quer o Davi do campo de pessoas", r.PessoasSemPar)
	}
	if n := it.contar(t, `SELECT count(*) FROM tarefas_campos_valores v JOIN importacoes_mapa m ON m.id_interno = v.campo_id AND m.tenant_id = v.tenant_id
		WHERE v.tenant_id = $1 AND m.id_externo = 'cf-pessoas' AND v.valor = (SELECT jsonb_build_array(id) FROM usuarios
			WHERE tenant_id = $1 AND email = 'bruno@escritorio.test')`); n != 1 {
		t.Error("o campo devia ter só o Bruno")
	}
}
