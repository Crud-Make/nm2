package historico

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestNormalizarLote(t *testing.T) {
	sim := true
	var esp pgtype.UUID
	esp.Valid = true
	muitos := strings.Split(strings.Repeat("x,", 601), ",")[:601]
	casos := []struct {
		nome string
		l    LotePermissoes
		ok   bool
	}{
		{"sem ids", LotePermissoes{Area: &DimensaoPermissao{Estado: LiberadaAdmin}}, false},
		{"601 ids", LotePermissoes{IDsExternos: muitos, Area: &DimensaoPermissao{Estado: LiberadaAdmin}}, false},
		{"sem dimensão", LotePermissoes{IDsExternos: []string{"a"}}, false},
		{"estado estranho", LotePermissoes{IDsExternos: []string{"a"}, Area: &DimensaoPermissao{Estado: "livre"}}, false},
		{"espaço sem id", LotePermissoes{IDsExternos: []string{"a"}, Espaco: &DimensaoPermissao{Estado: Identificada}}, false},
		{"área inválida", LotePermissoes{IDsExternos: []string{"a"}, Area: &DimensaoPermissao{Estado: Identificada, Areas: []string{"rh"}}}, false},
		{"direção sem marca", LotePermissoes{IDsExternos: []string{"a"}, Direcao: &DimensaoPermissao{Estado: Identificada}}, false},
		{"ok", LotePermissoes{IDsExternos: []string{"b", "a", "b"}, Espaco: &DimensaoPermissao{Estado: Identificada, EspacoID: esp},
			Direcao: &DimensaoPermissao{Estado: Identificada, RestritaDirecao: &sim},
			Area:    &DimensaoPermissao{Estado: LiberadaAdmin, Areas: []string{"juridico"}}}, true},
	}
	for _, c := range casos {
		ids, err := c.l.normalizar()
		var inval ErrPedidoInvalido
		if c.ok != (err == nil) || (!c.ok && !errors.As(err, &inval)) {
			t.Errorf("%s: err = %v", c.nome, err)
		}
		if c.ok && (len(ids) != 2 || ids[0] != "a" || c.l.Area.Areas != nil) {
			t.Errorf("%s: ids = %v, área liberada = %v (o valor sai)", c.nome, ids, c.l.Area)
		}
	}
}
