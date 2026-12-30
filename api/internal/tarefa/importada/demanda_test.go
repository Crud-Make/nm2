package importada

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

// demanda é o cenário da spec 116: a tarefa "Protocolar o BPC", da Ana, no espaço aberto Cível, com os dois comentários e a mudança
// que a tarefaDoNM grava. O que cada teste olha é pendurado nela.
type demanda struct {
	pool                *pgxpool.Pool
	tenant, ana, tarefa pgtype.UUID
	admin               sessao.Identidade
}

func novaDemanda(t *testing.T) demanda {
	t.Helper()
	d := demanda{pool: testebanco.Pool(t)}
	d.tenant, d.ana = importadateste.EscritorioDoClickUp(t, d.pool)
	d.admin = sessao.Identidade{TenantID: d.tenant, UsuarioID: d.ana, Papel: sessao.Admin}
	d.tarefa = tarefaDoNM(t, d.pool, d.tenant, d.ana, "Cível", "Protocolar o BPC")
	return d
}

// gravar roda o SQL com o tenant em $1.
func (d demanda) gravar(t *testing.T, sql string, args ...any) {
	t.Helper()
	importadateste.Gravar(t, d.pool, sql, append([]any{d.tenant}, args...)...)
}

// novo roda o SQL com o tenant em $1 e devolve o id.
func (d demanda) novo(t *testing.T, sql string, args ...any) (id pgtype.UUID) {
	t.Helper()
	if err := d.pool.QueryRow(t.Context(), sql, append([]any{d.tenant}, args...)...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// filha cria a subtarefa na lista e no status da tarefa de cima; ordem é a da tela.
func (d demanda) filha(t *testing.T, pai pgtype.UUID, ordem, titulo string) pgtype.UUID {
	t.Helper()
	return d.novo(t, `INSERT INTO tarefas (tenant_id, descricao, origem, lista_id, status_id, status, tarefa_pai_id, ordem)
		SELECT tenant_id, $4, 'pessoa', lista_id, status_id, status, id, $3 FROM tarefas WHERE tenant_id = $1 AND id = $2 RETURNING id`, pai, ordem, titulo)
}

// comentar grava o comentário da Ana às 10h do dia de dezembro de 2026.
func (d demanda) comentar(t *testing.T, tarefa pgtype.UUID, dia int, texto string) pgtype.UUID {
	t.Helper()
	return d.novo(t, `INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, autor_id, texto, criado_em) VALUES ($1, $2, $3, $4, $5::timestamptz) RETURNING id`,
		tarefa, d.ana, texto, fmt.Sprintf("2026-12-%02dT10:00:00Z", dia))
}

// campo cria o campo no espaço da demanda, em vigor na lista dela, e o preenche; sem valor, fica por preencher.
func (d demanda) campo(t *testing.T, nome, tipo, config, valor string) pgtype.UUID {
	t.Helper()
	id := d.novo(t, `INSERT INTO campos (tenant_id, espaco_id, nome, tipo, config, criado_em)
		SELECT $1, l.espaco_id, $3, $4, $5, clock_timestamp() FROM tarefas t JOIN listas l ON l.tenant_id = $1 AND l.id = t.lista_id
		WHERE t.tenant_id = $1 AND t.id = $2 RETURNING id`, d.tarefa, nome, tipo, config)
	if valor != "" {
		d.gravar(t, `INSERT INTO tarefas_campos_valores (tenant_id, tarefa_id, campo_id, valor) VALUES ($1, $2, $3, $4)`, d.tarefa, id, valor)
	}
	return id
}

// ler devolve a tarefa como quem pede a vê e a resposta inteira que vai ao modelo.
func (d demanda) ler(t *testing.T, quem sessao.Identidade) (tarefaNoNM, string) {
	t.Helper()
	r, err := Ler(t.Context(), d.pool, quem, d.tarefa.String())
	if err != nil || len(r.NoNM) != 1 {
		t.Fatalf("err=%v registro=%+v", err, r)
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return r.NoNM[0], string(b)
}

// arvore escreve cada subtarefa com o nível na frente, na ordem em que saem.
func arvore(t tarefaNoNM) (as []string) {
	for _, s := range t.Subtarefas {
		as = append(as, fmt.Sprintf("%d %s", s.Nivel, s.Titulo))
	}
	return as
}

// ligadas escreve cada dependência com a relação na frente.
func ligadas(t tarefaNoNM) (ls []string) {
	for _, l := range t.Dependencias {
		ls = append(ls, l.Relacao+" "+l.Titulo)
	}
	return ls
}

// preenchidos escreve cada campo com o valor.
func preenchidos(t tarefaNoNM) (cs []string) {
	for _, c := range t.Campos {
		cs = append(cs, c.Nome+": "+c.Valor)
	}
	return cs
}

// linhaDoTempo escreve cada comentário como "n>respostaDe subtarefa: texto".
func linhaDoTempo(t tarefaNoNM) (cs []string) {
	for _, c := range t.Comentarios {
		cs = append(cs, fmt.Sprintf("%d>%d %s: %s", c.N, c.RespostaDe, c.Subtarefa, c.Texto))
	}
	return cs
}

// tresNiveis pendura na demanda Reunir documentos > Pedir o CNIS > Ligar para o INSS, com um comentário em cada, e a Redigir a
// inicial, gravada antes e depois na ordem da tela, arquivada e concluída pelo Bruno. Devolve a do terceiro nível.
func (d demanda) tresNiveis(t *testing.T) pgtype.UUID {
	t.Helper()
	inicial := d.filha(t, d.tarefa, "b", "Redigir a inicial")
	d.gravar(t, `UPDATE tarefas SET responsavel_id = $3, prazo = '2026-12-20T15:00:00Z', status = 'concluida', concluida_em = '2026-12-10T15:00:00Z',
		arquivada_em = now() WHERE tenant_id = $1 AND id = $2`, inicial, importadateste.Atendente(t, d.pool, d.tenant).UsuarioID)
	reunir := d.filha(t, d.tarefa, "a", "Reunir documentos")
	cnis := d.filha(t, reunir, "a", "Pedir o CNIS")
	ligar := d.filha(t, cnis, "a", "Ligar para o INSS")
	d.gravar(t, `UPDATE tarefas_comentarios SET criado_em = criado_em + interval '1 day' WHERE tenant_id = $1`) // os da tarefa: dias 2 e 3
	d.comentar(t, reunir, 1, "Pedi os documentos à cliente.")
	chegou := d.comentar(t, cnis, 4, "O CNIS chegou.")
	d.gravar(t, `UPDATE tarefas_comentarios SET pai_id = $2 WHERE tenant_id = $1 AND id = $3`, chegou, d.comentar(t, cnis, 5, "Falta um vínculo."))
	d.comentar(t, ligar, 6, "O INSS vai corrigir o vínculo.")
	return ligar
}

// Spec 116, item 10: "o que já aconteceu na demanda" sem as subtarefas, os checklists, os campos, as ligadas, a etiqueta e as datas é
// resposta pela metade.
func TestVerTarefa_DemandaInteira(t *testing.T) {
	d := novaDemanda(t)
	d.tresNiveis(t)
	d.gravar(t, `UPDATE tarefas SET criada_em = '2026-11-01T12:00:00Z', inicio = '2026-11-03T12:00:00Z' WHERE tenant_id = $1 AND id = $2`, d.tarefa)
	d.gravar(t, `UPDATE tarefas SET tarefa_pai_id = $3 WHERE tenant_id = $1 AND id = $2`, d.tarefa,
		d.novo(t, `INSERT INTO tarefas (tenant_id, descricao, origem) VALUES ($1, 'Caso da Maria', 'pessoa') RETURNING id`))
	d.gravar(t, `INSERT INTO tarefas_dependencias (tenant_id, tarefa_id, espera_por_id) VALUES ($1, $2, $3)`, d.tarefa,
		d.novo(t, `INSERT INTO tarefas (tenant_id, descricao, origem) VALUES ($1, 'Perícia médica', 'pessoa') RETURNING id`))
	d.gravar(t, `WITH g AS (INSERT INTO tags_tarefa (tenant_id, espaco_id, nome) SELECT $1, id, 'mutirão' FROM espacos WHERE tenant_id = $1 RETURNING id)
		INSERT INTO tarefas_tags (tenant_id, tarefa_id, tag_id) SELECT $1, $2, id FROM g`, d.tarefa)
	d.gravar(t, `WITH c AS (INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) VALUES ($1, $2, 'Documentos', 'a') RETURNING id)
		INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem) SELECT $1, id, 'Laudo do posto', 'a' FROM c`, d.tarefa)
	d.campo(t, "Vara", "texto", `{}`, `"2ª Vara Federal"`)
	_, resposta := d.ler(t, d.admin)
	for _, quer := range []string{
		`"criadaEm":"2026-11-01T`, `"inicio":"2026-11-03T`, `"tarefaDeCima":{"titulo":"Caso da Maria"`, `"etiquetas":["mutirão"]`,
		`{"relacao":"espera por","titulo":"Perícia médica"`, `"nome":"Documentos","itens":[{"texto":"Laudo do posto","feito":false}]`,
		`{"nivel":1,"titulo":"Reunir documentos"`, `{"nivel":2,"titulo":"Pedir o CNIS"`, `{"nivel":3,"titulo":"Ligar para o INSS"`,
		"Pedi os documentos à cliente.", "O CNIS chegou.", "O INSS vai corrigir o vínculo.", `{"nome":"Vara","valor":"2ª Vara Federal"}`,
	} {
		if !strings.Contains(resposta, quer) {
			t.Errorf("falta %s", quer)
		}
	}
	if t.Failed() {
		t.Log(resposta)
	}
}

// As subtarefas saem em ordem de árvore, as irmãs na ordem da tela, e os comentários de todas numa linha do tempo só, em que n e
// respostaDe continuam batendo.
func TestVerTarefa_SubtarefasNaLinhaDoTempo(t *testing.T) {
	d := novaDemanda(t)
	ultima := d.tresNiveis(t)
	nm, _ := d.ler(t, d.admin)
	if quer := []string{"1 Reunir documentos", "2 Pedir o CNIS", "3 Ligar para o INSS", "1 Redigir a inicial"}; !slices.Equal(arvore(nm), quer) {
		t.Errorf("árvore = %q", arvore(nm))
	}
	quer := []string{"1>0 Reunir documentos: Pedi os documentos à cliente.", "2>0 : Falei com a cliente.", "3>0 : Portal: senha: [CREDENCIAL_REMOVIDA]",
		"4>0 Pedir o CNIS: O CNIS chegou.", "5>4 Pedir o CNIS: Falta um vínculo.", "6>0 Ligar para o INSS: O INSS vai corrigir o vínculo."}
	if !slices.Equal(linhaDoTempo(nm), quer) || nm.ComentariosAntigosDeFora+nm.ComentariosDeSubtarefasDeFora != 0 {
		t.Errorf("linha do tempo = %q", linhaDoTempo(nm))
	}
	if len(nm.Subtarefas) != 4 {
		t.FailNow()
	}
	s := nm.Subtarefas[3]
	if s.Status != "em revisão" || !slices.Equal(s.Responsaveis, []string{"Bruno"}) || !s.Concluida || !s.Arquivada || s.Prazo.Day() != 20 || s.ConcluidaEm.Day() != 10 {
		t.Errorf("a concluída = %+v", s)
	}
	if s = nm.Subtarefas[2]; s.Link != linkDaTarefa(ultima.String()) || s.Concluida || s.Arquivada || s.Prazo != nil || s.ConcluidaEm != nil || len(s.Responsaveis) != 0 {
		t.Errorf("a do terceiro nível = %+v", s)
	}
}

// A subtarefa que o banco diz ser também a de cima não prende a leitura nem faz a tarefa ser filha dela mesma.
func TestVerTarefa_SubtarefasEmCiclo(t *testing.T) {
	d := novaDemanda(t)
	d.gravar(t, `UPDATE tarefas SET tarefa_pai_id = $3 WHERE tenant_id = $1 AND id = $2`, d.tarefa, d.tresNiveis(t))
	nm, _ := d.ler(t, d.admin)
	if len(nm.Subtarefas) != 4 || len(nm.Comentarios) != 6 || nm.TarefaDeCima == nil || nm.TarefaDeCima.Titulo != "Ligar para o INSS" {
		t.Errorf("em ciclo: %q, %d comentários, de cima %+v", arvore(nm), len(nm.Comentarios), nm.TarefaDeCima)
	}
}
