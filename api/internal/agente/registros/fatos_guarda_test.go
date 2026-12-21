package registros

import (
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
)

func contagemEv(n, total int, filtros ...fatos.Filtro) fatos.Evidencia {
	return fatos.Evidencia{N: n, Tipo: fatos.TipoContagem, Dominio: dominioRegistros, Entidade: entidadeClickUp,
		Ferramenta: ContarRegistros.Nome, Base: "historico", Total: &total, Filtros: filtros}
}

func comporFallback(evs []fatos.Evidencia) string {
	voc := vocabularioRegistros()
	texto, _ := fatos.Compor(evs, nil, voc, fatos.Opcoes{Semente: "s", Formatar: func(e fatos.Evidencia, c []string) []fatos.Fato {
		return fatos.Formatar(e, c, voc, "s")
	}})
	return texto
}

// Auditoria, Médio 3: permissão que muda no meio do turno transforma as evidências de antes em falha técnica, sem
// número; a consulta refeita depois vale.
func TestFatosInvalidar_PermissaoMudouApagaONumero(t *testing.T) {
	tf := &turnoFatos{evs: []fatos.Evidencia{contagemEv(1, 12)}}
	tf.invalidar()
	if out := comporFallback(tf.evs); strings.Contains(out, "12") || !strings.HasPrefix(out, PrefixoFalhaTecnica) {
		t.Fatalf("evidência anterior à mudança virou fato: %q", out)
	}
	tf.evs = append(tf.evs, contagemEv(2, 7))
	if out := comporFallback(tf.evs); !strings.Contains(out, "7") || strings.Contains(out, "12") {
		t.Fatalf("consulta refeita: %q", out)
	}
}

// Auditoria, Alto 3 (45#41): no fallback com o modelo remetendo ao acervo, a contagem sem filtro não sai; a filtrada sai.
func TestFatosSemRecorte_ContagemSemFiltroNaoResponde(t *testing.T) {
	filtrada := contagemEv(2, 3, fatos.Filtro{Dimensao: "listas", Valores: []string{"Trabalhista"}})
	agrupada := contagemEv(3, 12)
	agrupada.Agrupamento = "listas"
	sobra := semRecorte([]fatos.Evidencia{contagemEv(1, 12), filtrada, agrupada})
	if len(sobra) != 2 || sobra[0].N != 2 || sobra[1].N != 3 {
		t.Fatalf("sobrou %+v", sobra)
	}
	if len(semRecorte([]fatos.Evidencia{contagemEv(1, 12)})) != 0 {
		t.Fatal("a contagem sem filtro ficou")
	}
}
