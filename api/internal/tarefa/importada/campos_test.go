package importada

import (
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

// Spec 116, item 10: o campo de cada tipo sai como a tela mostra, com o nome da opção, da pessoa, do arquivo e da tarefa no lugar do
// id; o que ninguém preencheu não sai.
func TestVerTarefa_CampoDeCadaTipo(t *testing.T) {
	d := novaDemanda(t)
	const um, dois = "0192f0a1-7c3e-7000-8000-000000000001", "0192f0a1-7c3e-7000-8000-000000000002"
	opcoes := `{"opcoes":[{"id":"` + um + `","nome":"Recurso","cor":"#6b7280"},{"id":"` + dois + `","nome":"Idoso","cor":"#6b7280"}]}`
	irmao := idDe(t, d.pool, `INSERT INTO tarefas (tenant_id, descricao, origem) VALUES ($1, 'Caso irmão', 'pessoa') RETURNING id`, d.tenant)
	anexo := idDe(t, d.pool, `WITH m AS (INSERT INTO midias (tenant_id, mime, estado) VALUES ($1, 'application/pdf', 'indisponivel') RETURNING id)
		INSERT INTO tarefas_anexos (tenant_id, tarefa_id, midia_id, nome) SELECT $1, $2, id, 'Laudo.pdf' FROM m RETURNING id`, d.tenant, d.tarefa)
	quer := []string{}
	preenche := func(nome, tipo, config, valor, sai string) string {
		if sai != "" {
			quer = append(quer, nome+": "+sai)
		}
		return d.campo(t, nome, tipo, config, valor).String()
	}
	preenche("Vara", "texto", `{}`, `"2ª Vara Federal"`, "2ª Vara Federal")
	// o texto digitado não vira o título da tarefa que tem esse id, no campo nem no histórico
	mudou(t, d.pool, d.tenant, d.tarefa, "campo:"+preenche("Referência", "texto", `{}`, `"`+irmao+`"`, irmao), "", `"`+irmao+`"`)
	preenche("Resumo", "texto_longo", `{}`, `"`+strings.Repeat("a", maximoDoCampo+500)+`"`, strings.Repeat("a", maximoDoCampo))
	numero := preenche("Salários", "numero", `{}`, `1234.5`, "1234,5")
	preenche("Honorários", "moeda", `{"moeda":"BRL"}`, `150050`, "R$ 1.500,50")
	preenche("Entrada", "data", `{}`, `{"data":"2026-03-10T03:00:00Z","comHora":false}`, "10/03/2026")
	preenche("Vistoria", "data", `{}`, `{"data":"2026-03-10T12:30:00Z","comHora":true}`, "10/03/2026 09:30")
	preenche("Fase", "lista_suspensa", opcoes, `"`+um+`"`, "Recurso")
	preenche("Marcas", "etiquetas", opcoes, `["`+um+`","`+dois+`"]`, "Recurso, Idoso")
	preenche("Justiça gratuita", "caixa", `{}`, `true`, "sim")
	preenche("E-mail da vara", "email", `{}`, `"vara@exemplo.com"`, "vara@exemplo.com")
	preenche("Balcão", "telefone", `{}`, `"+5511900000000"`, "+5511900000000")
	preenche("Pasta", "url", `{}`, `"https://exemplo.com/pasta"`, "https://exemplo.com/pasta")
	preenche("Revisores", "pessoas", `{}`, `["`+d.ana.String()+`"]`, "Ana Souza")
	preenche("Peças", "arquivos", `{}`, `["`+anexo+`"]`, "Laudo.pdf")
	preenche("Chance", "avaliacao", `{"maximo":5}`, `4`, "4")
	preenche("Redação", "progresso", `{"modo":"manual"}`, `30`, "30%")
	preenche("Perícia", "local", `{}`, `{"endereco":"Rua das Flores, 10","lat":-12.9,"lng":-38.5}`, "Rua das Flores, 10")
	preenche("Com mais um", "formula", `{"expressao":"{`+numero+`} + 1"}`, "", "1235,5")
	preenche("Ligadas", "relacao", `{}`, `["`+irmao+`"]`, "Caso irmão")
	d.gravar(t, `INSERT INTO campos_votos (tenant_id, campo_id, tarefa_id, usuario_id) VALUES ($1, $2, $3, $4)`,
		preenche("Quem topa", "votacao", `{}`, "", "Ana Souza"), d.tarefa, d.ana)
	for _, tipo := range []string{"texto", "numero", "lista_suspensa", "pessoas", "relacao", "votacao"} {
		preenche("Vazio de "+tipo, tipo, opcoes, "", "")
	}
	var tipos int
	if err := d.pool.QueryRow(t.Context(), `SELECT count(DISTINCT tipo) FROM campos WHERE tenant_id = $1`, d.tenant).Scan(&tipos); err != nil || tipos != 19 {
		t.Fatalf("%d tipos, %v; quer os 19 do CHECK (0136)", tipos, err)
	}
	nm, _ := d.ler(t, d.admin)
	if !slices.Equal(preenchidos(nm), quer) || nm.CamposDeFora != 0 {
		t.Errorf("campos = %q\nquer     %q", preenchidos(nm), quer)
	}
	if m := nm.Historico[len(nm.Historico)-1].Mudanca; m != "campo Referência: vazio → "+irmao {
		t.Errorf("histórico = %q", m)
	}
	if nm.Campos[2].CaracteresDeFora != 500 || nm.Campos[1].CaracteresDeFora != 0 {
		t.Errorf("do texto longo ficaram %d de fora; quer 500", nm.Campos[2].CaracteresDeFora)
	}
}

// Quem diz que o texto é senha pode ser o nome do campo, o do checklist, o item de cima ou o título da tarefa ou da subtarefa: a
// senha solta embaixo deles não sai, e o rótulo não volta colado no texto.
func TestVerTarefa_SenhaNoCampoENoChecklist(t *testing.T) {
	d := novaDemanda(t)
	d.campo(t, "Senha do INSS", "texto", `{}`, `"ficticia2030"`)
	d.campo(t, "Acesso gov.br", "texto", `{}`, `"11122233344 / ficticia2030"`)
	acessos := d.novo(t, `INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) VALUES ($1, $2, 'Acessos', 'a') RETURNING id`, d.tarefa)
	inss := d.novo(t, `INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem) VALUES ($1, $2, 'Meu INSS ficticia2030', 'a') RETURNING id`, acessos)
	portal := d.novo(t, `INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem) VALUES ($1, $2, 'Meu INSS', 'b') RETURNING id`, acessos)
	d.gravar(t, `INSERT INTO checklist_itens (tenant_id, checklist_id, pai_id, texto, ordem) VALUES ($1, $2, $3, 'ficticia2030', 'a'),
		($1, $2, $4, 'RG da mãe', 'a'), ($1, $2, NULL, 'Portal do banco ficticia2030', 'c')`, acessos, portal, inss)
	d.gravar(t, `UPDATE tarefas SET descricao = 'Senha do cofre' WHERE tenant_id = $1 AND id = $2`, d.tarefa)
	d.comentar(t, d.tarefa, 9, "ficticia2030")
	d.comentar(t, d.filha(t, d.tarefa, "a", "Senha do Meu INSS"), 10, "ficticia2030")
	d.filha(t, d.tarefa, "b", "Entrar no portal, senha: ficticia2030")
	d.gravar(t, `UPDATE tarefas_responsaveis SET criado_em = now() WHERE tenant_id = $1`)
	nm, resposta := d.ler(t, d.admin)
	const removida = conhecimento.CredencialRemovida
	if quer := []string{"Senha do INSS: " + removida, "Acesso gov.br: 11122233344 / " + removida}; !slices.Equal(preenchidos(nm), quer) {
		t.Errorf("campos = %q", preenchidos(nm))
	}
	itens := nm.Checklists[0].Itens
	if nm.Checklists[0].Nome != "Acessos" || len(itens) != 3 || itens[2].Texto != "Portal do banco "+removida || itens[0].Texto != "Meu INSS "+removida || itens[0].Itens[0].Texto != "RG da mãe" ||
		itens[1].Texto != "Meu INSS" || itens[1].Itens[0].Texto != removida {
		t.Errorf("checklist = %+v", nm.Checklists)
	}
	ultimos := nm.Comentarios[len(nm.Comentarios)-2:]
	if ultimos[0].Subtarefa != "" || ultimos[0].Texto != removida || ultimos[1].Subtarefa != "Senha do Meu INSS" || ultimos[1].Texto != removida {
		t.Errorf("comentários da tarefa e da subtarefa = %+v", ultimos)
	}
	if strings.Contains(resposta, "ficticia2030") {
		t.Errorf("a senha foi ao modelo: %s", resposta)
	}
}

// Os checklists saem na ordem da tela, com o item de dentro no de cima, quem responde e o que está feito; as datas são as da tarefa.
func TestVerTarefa_ChecklistsEDatas(t *testing.T) {
	d := novaDemanda(t)
	bruno := importadateste.Atendente(t, d.pool, d.tenant)
	segundo := d.novo(t, `INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) VALUES ($1, $2, 'Protocolo', 'b') RETURNING id`, d.tarefa)
	d.gravar(t, `INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) VALUES ($1, $2, 'Ainda vazio', 'c')`, d.tarefa)
	docs := d.novo(t, `INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) VALUES ($1, $2, 'Documentos', 'a') RETURNING id`, d.tarefa)
	d.gravar(t, `INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem) VALUES ($1, $2, 'Enviar ao INSS', 'a')`, segundo)
	d.gravar(t, `INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem, responsavel_id) VALUES ($1, $2, 'Comprovante', 'b', $3)`, docs, bruno.UsuarioID)
	pessoais := d.novo(t, `INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem) VALUES ($1, $2, 'Pessoais', 'a') RETURNING id`, docs)
	d.gravar(t, `INSERT INTO checklist_itens (tenant_id, checklist_id, pai_id, texto, ordem, feito_em) VALUES
		($1, $2, $3, 'CPF', 'b', NULL), ($1, $2, $3, 'RG', 'a', now())`, docs, pessoais)
	d.gravar(t, `UPDATE tarefas SET criada_em = '2026-11-01T12:00:00Z', inicio = '2026-11-03T12:00:00Z', status = 'concluida', concluida_em = '2026-12-05T12:00:00Z'
		WHERE tenant_id = $1 AND id = $2`, d.tarefa)
	nm, _ := d.ler(t, d.admin)
	quer := []checklistNoNM{
		{"Documentos", []itemNoNM{{Texto: "Pessoais", Itens: []itemNoNM{{Texto: "RG", Feito: true}, {Texto: "CPF"}}}, {Texto: "Comprovante", Responsavel: "Bruno"}}},
		{"Protocolo", []itemNoNM{{Texto: "Enviar ao INSS"}}}, {"Ainda vazio", []itemNoNM{}},
	}
	if !slices.EqualFunc(nm.Checklists, quer, igualChecklist) || nm.ItensDeChecklistDeFora != 0 {
		t.Errorf("checklists = %+v", nm.Checklists)
	}
	if nm.CriadaEm.Day() != 1 || nm.Inicio.Day() != 3 || nm.ConcluidaEm.Day() != 5 || nm.ImportadaEm != nil {
		t.Errorf("criada %v, início %v, concluída %v, importada %v", nm.CriadaEm, nm.Inicio, nm.ConcluidaEm, nm.ImportadaEm)
	}
}

func igualChecklist(a, b checklistNoNM) bool {
	return a.Nome == b.Nome && slices.EqualFunc(a.Itens, b.Itens, igualItem)
}

func igualItem(a, b itemNoNM) bool {
	return a.Texto == b.Texto && a.Feito == b.Feito && a.Responsavel == b.Responsavel && slices.EqualFunc(a.Itens, b.Itens, igualItem)
}
