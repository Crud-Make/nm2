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
