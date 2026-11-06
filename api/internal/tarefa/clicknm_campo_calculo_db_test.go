package tarefa

import (
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-C contra o Postgres: fórmula, progresso automático e votação prontos na ficha, voto idempotente e o
// obrigatório na criação (tarefa e subtarefa).

// valorNaFichaDe devolve o valor do campo na ficha, como texto JSON ("null" sem valor).
func valorNaFichaDe(t *testing.T, f Ficha, campo pgtype.UUID) (string, bool) {
	t.Helper()
	for _, v := range f.Campos {
		if v.CampoID == campo.String() {
			if v.Valor == nil {
				return "null", v.Calculado
			}
			return string(v.Valor), v.Calculado
		}
	}
	t.Fatalf("campo %s fora da ficha", campo)
	return "", false
}

func TestFichaCalculaFormulaProgressoEVotacao(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	d, ctx := equipeDoPool(pool), t.Context()
	q := db.New(pool)
	tarefa := tarefaNaEntrada(t, pool, c, Nova{})
	horas := campoDoEspaco(t, pool, c, "Horas", tipoCampoNumero, `{}`, false)
	pessoas := campoDoEspaco(t, pool, c, "Pessoas", tipoCampoAvaliacao, `{}`, false)
	media := campoDoEspaco(t, pool, c, "Média", tipoCampoFormula, `{"expressao":"{`+horas.String()+`} / {`+pessoas.String()+`}"}`, false)
	progresso := campoDoEspaco(t, pool, c, "Andamento", tipoCampoProgresso, `{"modo":"checklist"}`, false)
	votacao := campoDoEspaco(t, pool, c, "Prioridade do time", tipoCampoVotacao, `{}`, false)
	arv := novaArvoreCampos(t, q, c.escritorio)
	foraDeVigor := novoCampo(t, q, c.escritorio, "De outra lista", db.CriarCampoParams{ListaID: arv.lista1}).ID
	gravarValor(t, q, c.escritorio, tarefa, foraDeVigor, `"guardado"`)
	preencher := func(campo pgtype.UUID, valor string) {
		t.Helper()
		if _, err := PreencherCampo(ctx, pool, d, c.quem(), tarefa, campo, []byte(valor)); err != nil {
			t.Fatal(err)
		}
	}
	preencher(horas, `10`)
	preencher(pessoas, `0`)
	ficha := func() Ficha {
		t.Helper()
		f, err := VerTarefaCompleta(ctx, pool, c.quem(), tarefa)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	f := ficha()
	if len(f.Campos) != 5 {
		t.Fatalf("ficha com %d campos, quero os 5 em vigor (sem o de outra lista)", len(f.Campos))
	}
	if v, calc := valorNaFichaDe(t, f, media); v != "null" || !calc {
		t.Fatalf("divisão por zero = %s (calculado %v), quero null", v, calc)
	}
	if v, _ := valorNaFichaDe(t, f, progresso); v != "null" {
		t.Fatalf("progresso sem checklist = %s, quero null", v)
	}
	preencher(pessoas, `4`)
	ck, err := q.CriarChecklist(ctx, db.CriarChecklistParams{TenantID: c.tenant, TarefaID: tarefa, Nome: "Peças", Ordem: "a"})
	if err != nil {
		t.Fatal(err)
	}
	for i, ordem := range []string{"a", "b", "c", "d"} {
		item, err := q.CriarItemChecklist(ctx, db.CriarItemChecklistParams{TenantID: c.tenant, ChecklistID: ck, Texto: "item", Ordem: ordem})
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if _, err := pool.Exec(ctx, `UPDATE checklist_itens SET feito_em = now(), feito_por = $3 WHERE tenant_id = $1 AND id = $2`,
				c.tenant, item, c.usuario); err != nil {
				t.Fatal(err)
			}
		}
	}
	f = ficha()
	if v, _ := valorNaFichaDe(t, f, media); v != "2.5" {
		t.Fatalf("10 / 4 = %s, quero 2.5", v)
	}
	if v, calc := valorNaFichaDe(t, f, progresso); v != "25" || !calc {
		t.Fatalf("progresso 1 de 4 = %s (calculado %v), quero 25", v, calc)
	}
	// Calculado não aceita escrita.
	_, err = PreencherCampo(ctx, pool, d, c.quem(), tarefa, media, []byte(`1`))
	regraComCampo(t, err, media)
	_, err = PreencherCampo(ctx, pool, d, c.quem(), tarefa, progresso, []byte(`50`))
	regraComCampo(t, err, progresso)
	conferirVoto(t, c, tarefa, votacao, horas)
}

// conferirVoto: votar duas vezes deixa um voto; tirar volta a lista vazia; votar em campo que não é votação é 422.
func conferirVoto(t *testing.T, c clicknm, tarefa, votacao, outro pgtype.UUID) {
	t.Helper()
	pool := testebanco.Pool(t)
	for range 2 {
		v, err := VotarCampo(t.Context(), pool, c.quem(), tarefa, votacao, true)
		if err != nil || string(v.Valor) != `["`+c.usuario.String()+`"]` || !v.Calculado {
			t.Fatalf("votar: %s %v", v.Valor, err)
		}
	}
	for range 2 {
		v, err := VotarCampo(t.Context(), pool, c.quem(), tarefa, votacao, false)
		if err != nil || string(v.Valor) != `[]` {
			t.Fatalf("tirar voto: %s %v", v.Valor, err)
		}
	}
	_, err := VotarCampo(t.Context(), pool, c.quem(), tarefa, outro, true)
	regraComCampo(t, err, outro)
}

func TestCriarTarefaComCampoObrigatorio(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	d, ctx := equipeDoPool(pool), t.Context()
	q := db.New(pool)
	obrigatorio := campoDoEspaco(t, pool, c, "Processo", tipoCampoTexto, `{}`, true)
	opcional := campoDoEspaco(t, pool, c, "Valor", tipoCampoNumero, `{}`, false)
	campoDe := func(id pgtype.UUID, valor string) valorNovo { return valorNovo{CampoID: id, Valor: []byte(valor)} }
	nova := func(vs ...valorNovo) Nova {
		return Nova{Descricao: "Protocolar", Prioridade: "media", NovaClickNM: NovaClickNM{ListaID: c.lista, Campos: vs}}
	}
	faltam := func(err error) []string {
		e, ok := errors.AsType[*ErrRegraClickNM](err)
		if !ok || e.Status != http.StatusUnprocessableEntity {
			t.Fatalf("quero 422, veio %v", err)
		}
		return e.Faltam
	}
	for _, n := range []Nova{nova(), nova(campoDe(obrigatorio, `null`), campoDe(opcional, `3`))} {
		_, err := Criar(ctx, pool, d, c.quem(), n)
		if f := faltam(err); len(f) != 1 || f[0] != obrigatorio.String() {
			t.Fatalf("faltam = %v, quero só o obrigatório", f)
		}
	}
	_, err := Criar(ctx, pool, d, c.quem(), nova(campoDe(obrigatorio, `""`)))
	regraComCampo(t, err, obrigatorio)
	arv := novaArvoreCampos(t, q, c.escritorio)
	deOutraLista := novoCampo(t, q, c.escritorio, "Fase", db.CriarCampoParams{ListaID: arv.lista1}).ID
	_, err = Criar(ctx, pool, d, c.quem(), nova(campoDe(obrigatorio, `"0001"`), campoDe(deOutraLista, `"x"`)))
	regraComCampo(t, err, deOutraLista)

	tf, err := Criar(ctx, pool, d, c.quem(), nova(campoDe(obrigatorio, `"0001"`), campoDe(opcional, `3`)))
	if err != nil {
		t.Fatal(err)
	}
	f, err := VerTarefaCompleta(ctx, pool, c.quem(), uuidDe(t, tf.ID))
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := valorNaFichaDe(t, f, obrigatorio); v != `"0001"` {
		t.Fatalf("obrigatório gravado = %s", v)
	}
	// A subtarefa (na lista da pai) segue a mesma regra.
	sub := Nova{Descricao: "Subpasso", Prioridade: "media", NovaClickNM: NovaClickNM{TarefaPaiID: uuidDe(t, tf.ID)}}
	if f := faltam(erroDe(Criar(ctx, pool, d, c.quem(), sub))); len(f) != 1 {
		t.Fatalf("subtarefa sem o obrigatório: faltam = %v", f)
	}
}

// A cobrança é só do ClickNM: sem lista explícita (tela da 045) não cobra; arquivos nunca é cobrado na criação; a rota
// de subtarefa grava os campos[].
func TestObrigatorioSoNoClickNMSemArquivosESubtarefaComCampos(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	d, ctx := equipeDoPool(pool), t.Context()
	obrigatorio := campoDoEspaco(t, pool, c, "Processo", tipoCampoTexto, `{}`, true)
	campoDoEspaco(t, pool, c, "Peças", tipoCampoArquivos, `{}`, true)
	pela045, err := Criar(ctx, pool, d, c.quem(), Nova{Descricao: "Ligar", Prioridade: "media"})
	if err != nil || pela045.ListaID != c.lista.String() {
		t.Fatalf("tarefa sem lista explícita foi cobrada ou fora da Entrada: %+v %v", pela045.ListaID, err)
	}
	pai := tarefaNaEntrada(t, pool, c, Nova{NovaClickNM: NovaClickNM{Campos: []valorNovo{{CampoID: obrigatorio, Valor: []byte(`"0001"`)}}}})
	sem, st, titulo := corpoSubtarefa{Descricao: "Subpasso"}.nova(pai.String())
	if titulo != "" {
		t.Fatalf("corpo da subtarefa: %d %s", st, titulo)
	}
	if _, err := Criar(ctx, pool, d, c.quem(), sem); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("subtarefa sem o obrigatório: quero 422, veio %v", err)
	}
	campos := []corpoValorNovo{{CampoID: obrigatorio.String(), Valor: []byte(`"0002"`)}}
	com, _, titulo := corpoSubtarefa{Descricao: "Subpasso", Campos: &campos}.nova(pai.String())
	if titulo != "" {
		t.Fatal(titulo)
	}
	sub, err := Criar(ctx, pool, d, c.quem(), com)
	if err != nil {
		t.Fatalf("subtarefa com o obrigatório (arquivos não cobrado): %v", err)
	}
	f, err := VerTarefaCompleta(ctx, pool, c.quem(), uuidDe(t, sub.ID))
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := valorNaFichaDe(t, f, obrigatorio); v != `"0002"` {
		t.Fatalf("valor da subtarefa = %s", v)
	}
}
