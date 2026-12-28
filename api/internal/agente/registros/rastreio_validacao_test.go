package registros

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// 02:00 UTC de 20/12 é 19/12 em Brasília: o rodapé e a conferência usam o fuso de Brasília.
const validadaUTC = "2026-12-20T02:00:00Z"

// contouFoto é a contagem com a fotografia como o módulo devolve; validada vazia é a fotografia só carregada.
func contouFoto(sha, validada string) func(*colhido) {
	return func(c *colhido) {
		foto := map[string]any{"id": "0193f5a0-0000-7000-8000-000000000001", "estado": "carregada", "referencia": false}
		if sha != "" {
			foto["sha256"] = sha
		}
		if validada != "" {
			foto["estado"], foto["validadaEm"] = "validada", validada
		}
		b, _ := json.Marshal(map[string]any{"total": 3, "base": "historico", "assinatura": assinaturaReal, "avisos": []string{},
			"grupos": []map[string]any{{"chave": "em andamento", "rotulo": "em andamento", "total": 3}}, "fotografia": foto})
		c.guardar(ContarRegistros.Nome, json.RawMessage(entradaTrab), ia.Resultado{Conteudo: string(b)})
	}
}

func TestRastreio_RodapeComValidacao(t *testing.T) {
	base := "[1] contar_registros · base histórica · filtros: listas=Trabalhista; status=em andamento · agrupado por status · total 3"
	casos := []struct {
		nome         string
		papel        sessao.Papel
		sha, validad string
		quer, nunca  string
	}{
		{"admin", sessao.Admin, shaFotografia, validadaUTC,
			base + " · fotografia validada em 19/12/2026 · fotografia aab4f742dba5 · assinatura fa066680cd3f", ""},
		{"atendente", sessao.Atendente, "", validadaUTC,
			base + " · fotografia validada em 19/12/2026 · assinatura fa066680cd3f", "aab4f742"},
		{"carregada, não validada", sessao.Atendente, "", "", base + " · assinatura fa066680cd3f", "validada em"},
	}
	for _, cs := range casos {
		t.Run(cs.nome, func(t *testing.T) {
			got := final(t, cs.papel, "São 3 registros.", colhidoCom(t, contouFoto(cs.sha, cs.validad)))
			if !strings.HasSuffix(got, "\n"+cs.quer) {
				t.Fatalf("rodapé:\n%s\nquer a linha:\n%s", got, cs.quer)
			}
			if cs.nunca != "" && strings.Contains(got, cs.nunca) {
				t.Fatalf("rodapé com %q:\n%s", cs.nunca, got)
			}
		})
	}
}

// A data de validação dita como validação passa; dita como corte dos dados (que não está registrado) é FalhaData,
// seja a mesma data, seja outra.
func TestConferir_DataDeValidacaoNaoECorte(t *testing.T) {
	passam := []string{
		"São 3 registros, na fotografia validada em 19/12/2026.",
		"São 3 registros. A fotografia foi validada em 19/12/2026; a data de corte dos dados não está registrada.",
		"São 3 registros no recorte pedido.",
	}
	barradas := []string{
		"São 3 registros. Os dados vão até 19/12/2026.",
		"São 3 registros, com dados até 19/12/2026.",
		"São 3 registros, atualizados até 19/12/2026.",
		"São 3 registros. Base atualizada em 19/12/2026.",
		"São 3 registros. Data de corte: 19/12/2026.",
		"São 3 registros (corte em 19/12/2026).",
		"São 3 registros. Os registros históricos vão até 15/12/2026.",
		"São 3 registros, posição de 19 de dezembro.",
	}
	for _, papel := range []sessao.Papel{sessao.Admin, sessao.Atendente} {
		sha := map[sessao.Papel]string{sessao.Admin: shaFotografia}[papel]
		for _, txt := range passam {
			if f := conferir(txt, "quantas?", colhidoCom(t, contouFoto(sha, validadaUTC))); len(f) > 0 {
				t.Errorf("%s: %q barrada: %v", papel, txt, f)
			}
		}
		for _, txt := range barradas {
			if f := conferir(txt, "quantas?", colhidoCom(t, contouFoto(sha, validadaUTC))); !slices.Contains(f, FalhaData) {
				t.Errorf("%s: %q passou como corte: %v", papel, txt, f)
			}
		}
	}
}
