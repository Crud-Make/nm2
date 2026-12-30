package leis

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// semFulana troca pelo rótulo o nome da cliente fictícia dos testes.
func semFulana(_ context.Context, _ pgtype.UUID, texto string) string {
	return strings.ReplaceAll(texto, "Fulana Fictícia", "[nome]")
}

// Spec 116, item 14: a consulta à lei fica registrada como a de julgado. O servidor recebe o que o modelo escreveu; o registro, o mesmo
// sem o nome. Sem a tarja, só fica a referência à norma.
func TestExecutar_RegistraOQueSaiuSemNome(t *testing.T) {
	const entrada = `{"consulta":"pensão de Fulana Fictícia","norma":"CPC (Lei nº 13.105/2015)","limite":3}`
	for nome, c := range map[string]struct {
		tarjar Tarjar
		quer   string
	}{
		"com a tarja": {semFulana, "Lei nº 13.105/2015, pensão de [nome]"},
		"sem a tarja": {nil, "Lei nº 13.105/2015"},
	} {
		var chamadas []string
		var regs []equipe.Registro
		ctx := equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { regs = append(regs, r) })
		a := New(queEntende(t, &chamadas, "Lei nº 13.105/2015"), nil).ComTarja(c.tarjar)
		if r := a.executar(ctx, equipe.Pedido{}, ia.Chamada{Nome: buscarNoTexto.Nome, Entrada: json.RawMessage(entrada)}); r.Erro || len(chamadas) != 2 {
			t.Errorf("%s: resultado = %+v, chamadas = %q", nome, r, chamadas)
		}
		if len(regs) != 1 || regs[0].Ferramenta != buscarNoTexto.Nome || regs[0].Resultado != equipe.ResultadoOk || regs[0].Itens != 1 ||
			strings.Contains(string(regs[0].Parametros), "Fulana") {
			t.Fatalf("%s: registros = %+v", nome, regs)
		}
		saiu, _ := equipe.LerParametros(regs[0].Parametros)
		if saiu.Ferramenta != "buscar_texto" || saiu.DurMs == nil || saiu.Argumentos["limite"] != 3.0 || ParaADirecao(saiu) != c.quer {
			t.Errorf("%s: %s dá %q, quer %q", nome, regs[0].Parametros, ParaADirecao(saiu), c.quer)
		}
	}
}

// Na norma e no dispositivo sozinhos não cabe nome nem documento; o resto passa pela tarja.
func TestRePublico(t *testing.T) {
	for _, s := range []string{"", "CPC", "clt", "Código de Processo Penal", "Constituição", "Lei 13.105/2015", "Lei nº 8.245/91", "LC 123/2006", "13105", "482", "5º", "7-A", "LXXVIII",
		"iv", "a", "caput", "único"} {
		if !rePublico.MatchString(s) {
			t.Errorf("%q devia ficar como está", s)
		}
	}
	for _, s := range []string{"52998224725", "Lei 52998224725", "529.982.247-25", "123456/2022", "lei do bem viver", "CPC da Fulana", "Fulana", "Lia", "0001234-55.2026.8.26.0100", "71999998888"} {
		if rePublico.MatchString(s) {
			t.Errorf("%q ficou sem a tarja", s)
		}
	}
}

func TestParaADirecao(t *testing.T) {
	for entrada, quer := range map[string]string{
		`{"referencia":"Lei 8.245/91","limite":3}`:                                     "Lei 8.245/91",
		`{"numero":"8245","ano":1991}`:                                                 "nº 8245, ano 1991",
		`{"norma":"CF","artigo":"5º","paragrafo":"1","inciso":"LXXVIII","alinea":"a"}`: "CF, art. 5º, § 1, inciso LXXVIII, alínea a",
		`{"norma":"CLT","consulta":"aviso prévio"}`:                                    "CLT, aviso prévio",
		`{"norma":"","consulta":"[termo com dado pessoal]"}`:                           "[termo com dado pessoal]",
		`{}`: "",
	} {
		var args map[string]any
		_ = json.Unmarshal([]byte(entrada), &args)
		if veio := ParaADirecao(equipe.Envio{Argumentos: args}); veio != quer {
			t.Errorf("%s: %q, quer %q", entrada, veio, quer)
		}
	}
}
