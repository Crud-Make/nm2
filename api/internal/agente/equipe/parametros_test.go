package equipe

import (
	"context"
	"errors"
	"testing"
)

// Spec 116, item 14: a consulta que voltou vazia e a que a resposta de outra área encerrou não são erro, e só a primeira é dada como vazia.
func TestAnotarEnvio(t *testing.T) {
	encerrado, encerrar := context.WithCancel(t.Context())
	encerrar()
	for nome, c := range map[string]struct {
		ctx       context.Context
		vazia     bool
		err       error
		resultado string
		itens     int
	}{
		"respondeu": {t.Context(), false, nil, ResultadoOk, 1},
		"vazia":     {t.Context(), true, nil, ResultadoOk, 0},
		"falhou":    {t.Context(), false, errors.New("fora do ar"), ResultadoErro, 0},
		"encerrada": {encerrado, false, context.Canceled, ResultadoOk, 0},
	} {
		var regs []Registro
		ctx := ComRegistro(c.ctx, func(_ context.Context, r Registro) { regs = append(regs, r) })
		AnotarEnvio(ctx, "buscar_sumulas", Envio{Ferramenta: "x", Argumentos: map[string]any{"query": "férias"}, DurMs: new(int64(7)), Vazia: c.vazia}, c.err)
		if len(regs) != 1 || regs[0].Resultado != c.resultado || regs[0].Itens != c.itens {
			t.Fatalf("%s: registros = %+v", nome, regs)
		}
		e, alvo := LerParametros(regs[0].Parametros)
		if e.Ferramenta != "x" || e.Argumentos["query"] != "férias" || e.DurMs == nil || *e.DurMs != 7 || e.Vazia != c.vazia || alvo != nil {
			t.Errorf("%s: parâmetros = %s", nome, regs[0].Parametros)
		}
	}
}

func TestLerParametros(t *testing.T) {
	for texto, quer := range map[string]Alvo{
		`{"alvo":{"tipo":"tarefa","id":"86adx58y4"}}`: {AlvoTarefa, "86adx58y4"},
		``:                        {},
		`{"categoria":"tarefas"}`: {}, // a consulta estruturada (spec 094)
		`[1]`:                     {},
	} {
		e, alvo := LerParametros([]byte(texto))
		if alvo == nil {
			alvo = &Alvo{}
		}
		if *alvo != quer || e.Ferramenta != "" || e.DurMs != nil {
			t.Errorf("%s: %+v, %+v", texto, e, *alvo)
		}
	}
	if e, _ := LerParametros([]byte(`{"ferramenta":"stf","argumentos":{"query":"icms"}}`)); e.Argumentos["query"] != "icms" || e.DurMs != nil { // anterior à spec 116
		t.Errorf("registro antigo = %+v", e)
	}
}
