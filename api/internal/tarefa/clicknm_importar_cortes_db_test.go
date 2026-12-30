package tarefa

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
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

// comprido é um texto de n caracteres, sem espaço nas pontas.
func comprido(n int) string { return strings.Repeat("palavra ", n/8+1)[:n-1] + "x" }

// cortados são as linhas do relatório de quem entrou cortado, como "tipo id tarefa limite", em ordem.
func cortados(r *relatorioImportacao) []string {
	var ls []string
	for _, f := range r.Falhas {
		var limite int
		if _, err := fmt.Sscanf(f.Motivo, "entrou cortado em %d caracteres: o texto inteiro está no ClickUp", &limite); err == nil {
			ls = append(ls, strings.Join([]string{f.Tipo, f.IDExterno, f.TarefaIDExterno, fmt.Sprint(limite)}, " "))
		}
	}
	slices.Sort(ls)
	return ls
}

// Cada texto maior que o limite do NM entra cortado e tem a linha dele no relatório, com a tarefa quando há uma, em toda rodada
// enquanto continuar assim; nada disso segura o marco nem conta como fora.
func TestTextoCortadoApareceNoRelatorio(t *testing.T) {
	it := novaImportacaoTeste(t)
	comEquipe(t, it)
	for _, c := range []struct {
		fixture, de, para string
	}{
		{"tasks_9101_1.json", `"name":"Reunião com o cliente Silva"`, `"name":"` + comprido(501) + `"`},
		{paginaT1, `"name":"Documentos"`, `"name":"` + comprido(201) + `"`},
		{paginaT1, `"name":"Procuração"`, `"name":"` + comprido(501) + `"`},
		{paginaT1, `"value":"0001234-56.2026.8.26.0100"`, `"value":"` + comprido(2001) + `"`},
		{paginaT1, `"title":"procuracao.pdf"`, `"title":"` + comprido(200) + `.pdf"`},
		{"comments_t1.json", `"comment_text":"Cliente mandou a procuração hoje\n"`, `"comment_text":"` + comprido(10001) + `"`},
		{"replies_c1.json", `"comment_text":"Ótimo, obrigada\n"`, `"comment_text":"` + comprido(9990) + `"`}, // passa com o "(do ClickUp: Nome)"
		{"custom_items_9001.json", `"name":"Cálculo"`, `"name":"` + comprido(41) + `"`},
		{"folders_7001.json", `"status":"novo"`, `"status":"` + comprido(41) + `"`},
		{"fields_9101.json", `"name":"1ª Vara Cível"`, `"name":"` + comprido(61) + `"`},
		{"goals_9001.json", `"name":"Operação"`, `"name":"` + comprido(81) + `"`},
		{"goal_g1.json", `"name":"Faturamento 2026"`, `"name":"` + comprido(121) + `"`},
		{"goal_g1.json", `"description":"Metas do ano"`, `"description":"` + comprido(2001) + `"`},
		{"goal_g1.json", `"name":"Processos novos"`, `"name":"` + comprido(121) + `"`},
		{"goal_g1.json", `"unit":"processos"`, `"unit":"` + comprido(21) + `"`},
		{"time_entries_9001.json", `"description":"Preparar audiência"`, `"description":"` + comprido(1001) + `"`},
		{"time_entries_9001.json", `"name":"audiencia"`, `"name":"` + comprido(41) + `"`},
	} {
		it.s.Trocar(c.fixture, c.de, c.para)
	}
	sempre := []string{"anexo a1 t1 200", "checklist ck1 t1 200", "comentario c1 t1 10000", "comentario c2 t1 10000", "item_checklist ck1-i1 t1 500",
		"meta g1  120", "meta g1  2000", "meta_alvo kr1  120", "meta_alvo kr1  20", "meta_pasta gf1  80", "opcao op-1  60",
		"status p8001_nv  40", "tarefa t2 t2 500", "tempo te1 t1 1000", "tempo te1 t1 40", "valor t1/cf-texto t1 2000"}
	for rodada := range 3 {
		if rodada > 0 {
			it.retomar(t)
		}
		l, r := it.rodarAteOFim(t)
		quero := slices.Clone(sempre)
		if rodada == 0 {
			quero = slices.Insert(quero, len(quero)-1, "tipo_tarefa 1300  40") // o tipo só é lido quando é novo
		}
		if ls := cortados(&r); !slices.Equal(ls, quero) || !l.SincronizadaAte.Valid {
			t.Fatalf("rodada %d, marco %v: cortados =\n%s\nquer\n%s", rodada, l.SincronizadaAte.Valid, strings.Join(ls, "\n"), strings.Join(quero, "\n"))
		}
		cs, err := verCobertura(t.Context(), it.pool, it.e.tenant, it.id)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cs {
			if fora := map[string]int64{"anexo": 1, "campo": 1, "doc": 3, "meta_alvo": 1, "tempo": 3}[c.Tipo]; rodada == 0 && c.Fora != fora {
				t.Errorf("%s fora = %d, quer %d: o que entrou cortado não conta", c.Tipo, c.Fora, fora)
			}
		}
	}
	for sql, quero := range map[string]string{
		`SELECT texto FROM tarefas_comentarios c JOIN importacoes_mapa m ON m.id_interno = c.id WHERE c.tenant_id = $1 AND m.id_externo = 'c1'`:                         comprido(10001)[:10000],
		`SELECT valor #>> '{}' FROM tarefas_campos_valores v JOIN importacoes_mapa m ON m.id_interno = v.campo_id WHERE v.tenant_id = $1 AND m.id_externo = 'cf-texto'`: comprido(2001)[:2000],
		`SELECT descricao FROM tarefas WHERE tenant_id = $1 AND chave_origem = 't2'`:                                                                                    comprido(501)[:500],
	} {
		if s := it.texto(t, sql); s != quero {
			t.Errorf("%s\n= %d caracteres, quer o começo com %d", sql, len(s), len(quero))
		}
	}
}

// O nome comprido da página perde o fim, mas não o ".md", que diz à memória do Caco o tipo do arquivo.
func TestNomeDePaginaDeDocCortado(t *testing.T) {
	srv := clickupteste.Novo(t)
	_, nova, p := fasesDeDocs(t, srv)
	srv.Trocar("doc_pages_d1-100.json", `"name": "Fatos"`, `"name": "`+comprido(200)+`"`)
	for rodada := range 2 {
		e := nova()
		rodarFase(t, e, faseDocs, importarDocs)
		if ls := cortados(e.relatorio); !slices.Equal(ls, []string{"pagina_doc d1-101  197"}) {
			t.Fatalf("rodada %d: cortados = %q, quer a página d1-101", rodada, ls)
		}
	}
	if n := p.memorias[0].Nome; len([]rune(n)) != nomeAnexoMax || !strings.HasSuffix(n, ".md") {
		t.Errorf("nome na memória = %q, quer %d caracteres com .md", n, nomeAnexoMax)
	}
}

// O valor do tamanho do limite passa na conferência do campo, e o de um caractere a mais, não: limiteDoValor é o mesmo.
func TestLimiteDoValorEODaConferencia(t *testing.T) {
	for tipo, limite := range limiteDoValor {
		for n, quero := range map[int]bool{limite: true, limite + 1: false} {
			if _, ok := conferidores[tipo](ConfigCampo{}, []byte(`"`+comprido(n)+`"`)); ok != quero {
				t.Errorf("%s com %d caracteres = %v, quer %v", tipo, n, ok, quero)
			}
		}
	}
}
