package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 102, cenário 13: a senha escrita no ClickUp não entra no NM.

// MascaraDeTeste é conhecimento.MascararCredenciais, ligada por clicknm_importar_mascara_test.go.
var MascaraDeTeste clickup.Mascara

func mascarado(c *clickup.Cliente) *clickup.Mascarado {
	m, err := clickup.NovoMascarado(c, MascaraDeTeste)
	if err != nil {
		panic(err)
	}
	return m
}

// senhaFicticia está em todo texto livre que o importador lê, depois de porSenhas.
const senhaFicticia = "Ficticia-123"

func (it *importacaoTeste) porSenhas() {
	for _, m := range [][3]string{
		{"tasks_9101_0.json", `"name":"Petição inicial — Silva"`, `"name":"Petição inicial — Silva senha: Ficticia-123"`},
		{"tasks_9101_0.json", `"description":"Redigir a petição\n"`, `"description":"Redigir a petição\nSenha: Ficticia-123\n"`},
		{"tasks_9101_0.json", `Redigir a petição inicial.\n\n- juntar procuração\n`, `Redigir a petição inicial.\n\n**Senha do PJe:**\nFicticia-123\n\n- juntar procuração\n`},
		{"tasks_9101_0.json", `"name":"Documentos"`, `"name":"Documentos senha: Ficticia-123"`},
		{"tasks_9101_0.json", `"name":"Procuração","orderindex":0`, `"name":"Procuração senha: Ficticia-123","orderindex":0`},
		{"tasks_9101_0.json", `"value":"0001234-56.2026.8.26.0100"`, `"value":"0001234-56.2026.8.26.0100 senha: Ficticia-123"`},
		{"tasks_9101_0.json", `"title":"procuracao.pdf"`, `"title":"senha - Ficticia-123.pdf"`},
		{"comments_t1.json", `"comment_text":"Cliente mandou a procuração hoje\n"`, `"comment_text":"Cliente mandou a procuração hoje\nsenha: Ficticia-123 token: Ficticia-123\n"`},
		{"replies_c1.json", `"comment_text":"Ótimo, obrigada\n"`, `"comment_text":"Ótimo, obrigada\nsenha: Ficticia-123\n"`},
		{"doc_pages_d1-100.json", `O cliente relata o atraso.`, `O cliente relata o atraso.\n\n**Senha:** Ficticia-123`},
		{"goal_g1.json", `"description":"Metas do ano"`, `"description":"Metas do ano senha: Ficticia-123"`},
		{"time_entries_9001.json", `"description":"Preparar audiência"`, `"description":"Preparar audiência senha: Ficticia-123"`},
		{"lists_folder_8001.json", `"name":"Processos"`, `"name":"Processos senha: Ficticia-123"`},
	} {
		it.s.Trocar(m[0], m[1], m[2])
	}
}

// semSenha procura a senha no banco inteiro do escritório e nos arquivos guardados.
func (it *importacaoTeste) semSenha(t *testing.T) {
	t.Helper()
	it.semNome(t, senhaFicticia)
	linhas, err := it.pool.Query(t.Context(), `SELECT id FROM midias WHERE tenant_id = $1`, it.e.tenant)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := pgx.CollectRows(linhas, pgx.RowTo[pgtype.UUID])
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		dados, err := it.w.arquivos.(*midia.Modulo).Ler(it.e.tenant, id, midia.MaximoUpload)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(dados), senhaFicticia) {
			t.Errorf("a mídia %s guarda a senha: %q", id, dados)
		}
	}
}

// credenciais são as do relatório como "tipo id tarefa", em ordem.
func credenciais(r relatorioImportacao) []string {
	var cs []string
	for _, c := range r.Credenciais {
		cs = append(cs, strings.TrimSpace(c.Tipo+" "+c.IDExterno+" "+c.TarefaIDExterno))
	}
	slices.Sort(cs)
	return cs
}

// comSenhaNasFixtures são os itens de porSenhas; o Doc só entra com o espaço aberto no NM.
var comSenhaNasFixtures = []string{"comentario c1 t1", "comentario c2 t1", "meta g1", "tarefa t1 t1", "tempo te1 t1"}

func conferirCredenciais(t *testing.T, r relatorioImportacao, mais ...string) {
	t.Helper()
	quer := append(slices.Clone(comSenhaNasFixtures), mais...)
	slices.Sort(quer)
	if cs := credenciais(r); !slices.Equal(cs, quer) || r.CredenciaisTotal != len(quer) {
		t.Fatalf("credenciais = %q, total %d; quer %q", cs, r.CredenciaisTotal, quer)
	}
	for _, c := range r.Credenciais {
		if c.Nome == "" || strings.Contains(c.Nome, senhaFicticia) {
			t.Errorf("nome de %s %s = %q", c.Tipo, c.IDExterno, c.Nome)
		}
	}
}

func (it *importacaoTeste) texto(t *testing.T, sql string) string {
	t.Helper()
	var s string
	if err := it.pool.QueryRow(t.Context(), sql, it.e.tenant).Scan(&s); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return s
}

// A senha não fica em nenhuma tabela nem arquivo, na prévia nem depois; o resto do texto fica igual, e rodar de novo não acha
// nada para atualizar.
func TestImportacaoNaoGuardaSenha(t *testing.T) {
	it := novaImportacaoTeste(t)
	anaNaEquipe(t, it)
	it.porSenhas()
	it.publico7001()
	it.executar(t, `UPDATE importacoes SET indexar_no_caco = true WHERE tenant_id = $1`)
	pasta := &pastaFalsaDocs{anexos: map[pgtype.UUID][]AnexoDaPasta{}, autorizar: true}
	it.w.ComPasta(pasta)
	it.rodarPrevia(t)
	it.semSenha(t)
	it.confirmar(t)
	_, r := it.rodarAteOFim(t)
	it.semSenha(t)
	conferirCredenciais(t, r)
	conferirTextosSemSenha(t, it)

	it.abrirNoNM(t) // o espaço nasce fechado: os Docs entram na rodada depois de o gestor abrir
	it.retomarImportacao(t, true)
	conferirItem(t, it.rodarPrevia(t), itemDaPrevia{Tipo: tipoMapaTarefa, SemMudanca: 4})
	it.confirmar(t)
	antes := it.historico(t)
	_, r = it.rodarAteOFim(t)
	it.semSenha(t)
	conferirCredenciais(t, r, "pagina_doc d1-101")
	if n := it.historico(t); n != antes || len(it.conflitos(t)) != 0 {
		t.Fatalf("a rodada repetida gravou %d linhas de histórico e %d conflitos; quer 0 e 0", n-antes, len(it.conflitos(t)))
	}
	fatos := slices.IndexFunc(pasta.memorias, func(m MemoriaDaPasta) bool { return m.Nome == "Petição inicial · Fatos.md" })
	if fatos < 0 || string(pasta.memorias[fatos].Dados) != "# Fatos\n\nO cliente relata o atraso.\n\nSenha: [CREDENCIAL_REMOVIDA]\n" {
		t.Fatalf("memória do Caco = %+v, quer a página sem a senha e com o resto igual", pasta.memorias)
	}
}

func conferirTextosSemSenha(t *testing.T, it *importacaoTeste) {
	t.Helper()
	const fora = "[CREDENCIAL_REMOVIDA]"
	for sql, quer := range map[string]string{
		`SELECT descricao FROM tarefas` + daT1: "Petição inicial — Silva senha: " + fora,
		`SELECT string_agg(b->>'texto', '|') FROM tarefas, jsonb_array_elements(descricao_rica->'blocos') b` + daT1: "Petição|Redigir a petição inicial.|Senha do PJe: " + fora +
			"|juntar procuração|calcular custas|art. 319 CPC",
		`SELECT string_agg(texto, '|' ORDER BY ordem) FROM checklist_itens WHERE tenant_id = $1`: "Procuração senha: " + fora + "|Comprovante de residência",
		`SELECT texto FROM tarefas_comentarios WHERE tenant_id = $1 AND texto LIKE '%Cliente%'`: "(do ClickUp: Bruno Lima) Cliente mandou a procuração hoje\nsenha: " + fora +
			" token: " + fora,
		`SELECT nome FROM tarefas_anexos WHERE tenant_id = $1`: "senha: " + fora + ".pdf",
	} {
		if s := it.texto(t, sql); s != quer {
			t.Errorf("%s\n= %q\nquer %q", sql, s, quer)
		}
	}
}

// O job que cai e retoma do cursor lê a tarefa de novo e não conta a senha dela duas vezes.
func TestCredencialUmaVezNoJobRetomado(t *testing.T) {
	it := novaImportacaoTeste(t)
	anaNaEquipe(t, it)
	it.porSenhas()
	it.pularPrevia(t)
	i := slices.IndexFunc(it.w.fases, func(f faseImportacao) bool { return f.nome == faseComentarios })
	rodar, caiu := it.w.fases[i].rodar, false
	it.w.fases[i].rodar = func(ctx context.Context, e *execucao) (bool, error) {
		feito, err := rodar(ctx, e)
		if !caiu && err == nil {
			caiu = true
			return false, errors.New("caiu")
		}
		return feito, err
	}
	if err := it.rodar(t, 1); err == nil {
		t.Fatal("o job devia cair na fase de comentários")
	}
	_, r := it.rodarAteOFim(t)
	conferirCredenciais(t, r)
}

// Passa de 500, só conta; a chave dos que passaram vai e volta pelo cursor.
func TestCredencialAlemDoTeto(t *testing.T) {
	r := novoRelatorio()
	for range 2 {
		for i := range maxListaRelatorio + 2 {
			r.retirou(credencialRetirada{Tipo: tipoPreviaComentario, IDExterno: strconv.Itoa(i)})
		}
	}
	if r.CredenciaisTotal != maxListaRelatorio+2 || len(r.Credenciais) != maxListaRelatorio || len(r.credenciaisAlem) != 2 {
		t.Fatalf("total %d, lista %d, além %d", r.CredenciaisTotal, len(r.Credenciais), len(r.credenciaisAlem))
	}
}

// Sem a máscara, ou com uma que não tira nada, a importação falha antes de ler o ClickUp.
func TestImportacaoSemMascaraRecusa(t *testing.T) {
	for nome, m := range map[string]clickup.Mascara{"ausente": nil, "que não tira nada": func(s string) string { return s }} {
		t.Run(nome, func(t *testing.T) {
			it := novaImportacaoTeste(t)
			it.w.mascara = m
			if err := it.rodar(t, 1); err != nil {
				t.Fatal(err)
			}
			if l, _ := it.estado(t); l.Estado != "falhou" || l.Motivo.String != motivoFalha || it.s.Pedidos() != 0 {
				t.Fatalf("estado %s, motivo %q, %d pedidos ao ClickUp; quer falhou, falha e 0", l.Estado, l.Motivo.String, it.s.Pedidos())
			}
		})
	}
}

// importacaoAntiga deixa no NM o que a versão sem máscara gravava: a senha em claro.
func importacaoAntiga(t *testing.T) *importacaoTeste {
	t.Helper()
	it := novaImportacaoTeste(t)
	anaNaEquipe(t, it)
	it.porSenhas()
	it.w.mascara = func(s string) string { return strings.ReplaceAll(s, "senha: x", "senha: [fora]") }
	it.rodarAteOFim(t)
	if ts := it.tabelasCom(t, senhaFicticia); !slices.Contains(ts, "tarefas") || !slices.Contains(ts, "tarefas_comentarios") {
		t.Fatalf("a senha em claro está em %v; o teste precisa dela na tarefa e no comentário", ts)
	}
	it.w.mascara = MascaraDeTeste
	// as linhas de histórico daquela rodada não são reescritas: o teste olha só as novas
	it.executar(t, `DELETE FROM tarefas_historico WHERE tenant_id = $1`)
	it.retomarImportacao(t, true)
	return it
}

// A tarefa importada antes da máscara, sem edição da equipe, é corrigida quando relida, sem conflito e sem a senha no "antes"
// do histórico. O nome do anexo já copiado e a página de Doc que não mudou no ClickUp não são regravados.
func TestTarefaAntigaComSenhaECorrigida(t *testing.T) {
	it := importacaoAntiga(t)
	conferirItem(t, it.rodarPrevia(t), itemDaPrevia{Tipo: tipoMapaTarefa, AAtualizar: 1, SemMudanca: 3})
	it.confirmar(t)
	it.rodarAteOFim(t)
	if ts := it.tabelasCom(t, senhaFicticia); !slices.Equal(ts, []string{"midias", "tarefas_anexos"}) {
		t.Fatalf("a senha continua em %v; quer só o nome do anexo antigo", ts)
	}
	if n := len(it.conflitos(t)); n != 0 {
		t.Fatalf("%d conflitos; quer 0", n)
	}
}

// Na tarefa antiga só o título diz que a palavra sozinha da descrição é a senha: ela não vai ao "antes" do histórico.
func TestSemCredencialComOTituloPorContexto(t *testing.T) {
	rica := func(texto string) []byte {
		return []byte(`{"blocos":[{"id":"b1","tipo":"paragrafo","texto":"` + texto + `"}]}`)
	}
	antiga := semCredencial(mascarado(nil), db.Tarefa{Descricao: "Senha do INSS", DescricaoRica: rica(senhaFicticia)})
	outra := semCredencial(mascarado(nil), db.Tarefa{Descricao: "Protocolo", DescricaoRica: rica("Recibo 2024")})
	if strings.Contains(string(antiga.DescricaoRica), senhaFicticia) || string(outra.DescricaoRica) != string(rica("Recibo 2024")) {
		t.Fatalf("antes = %s e %s", antiga.DescricaoRica, outra.DescricaoRica)
	}
}

// Editada pela equipe, a tarefa antiga vira conflito, e a senha não aparece em nenhum dos dois lados.
func TestConflitoNaoMostraSenha(t *testing.T) {
	it := importacaoAntiga(t)
	it.executar(t, `UPDATE tarefas SET descricao = descricao || ', Senha do INSS (equipe)', descricao_rica = jsonb_set(descricao_rica, '{blocos,0,texto}', '"`+senhaFicticia+`"')`+daT1)
	it.executar(t, `UPDATE checklists SET nome = 'Senha do INSS' WHERE tenant_id = $1`) // só o nome dela diz que o item é a senha
	it.executar(t, `UPDATE checklist_itens SET texto = CASE WHEN texto LIKE 'Comprovante%' THEN '`+senhaFicticia+`' ELSE texto || ' (equipe)' END WHERE tenant_id = $1`)
	it.executar(t, `WITH l AS (INSERT INTO listas (tenant_id, espaco_id, nome, cor, ordem) SELECT tenant_id, espaco_id, 'Do NM senha: `+senhaFicticia+`', '#123456', 'z'
		FROM listas WHERE id = (SELECT lista_id FROM tarefas`+daT1+`) RETURNING id) UPDATE tarefas SET lista_id = (SELECT id FROM l)`+daT1)
	it.executar(t, `UPDATE tarefas_campos_valores SET valor = to_jsonb((valor #>> '{}') || ' (equipe)') WHERE tenant_id = $1 AND valor::text LIKE '%`+senhaFicticia+`%'`)
	it.rodarAteOFim(t)
	c, ok := it.conflitos(t)["t1"]
	if !ok {
		t.Fatal("a tarefa editada dos dois lados não virou conflito")
	}
	for _, campo := range []string{campoTitulo, campoDescricao, campoLista, campoChecklists, campoPersonaliz} {
		if c.campo(campo) == nil {
			t.Errorf("o conflito não traz %s: %+v", campo, c.campos)
		}
	}
	bruto, _ := json.Marshal(c.campos)
	if s := string(bruto); strings.Contains(s, senhaFicticia) || !strings.Contains(s, "(equipe)") {
		t.Fatalf("conflito = %s", s)
	}
}
