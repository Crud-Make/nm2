package registros

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// P0.3: toda chave JSON de prazo e de início do item como vai ao modelo está na lista que a ausência confere.
func TestChavesDoPrazoEInicioEmSincronia(t *testing.T) {
	var tags []string
	var andar func(reflect.Type)
	andar = func(tp reflect.Type) {
		for f := range tp.Fields() {
			if f.Anonymous {
				andar(f.Type)
				continue
			}
			tags = append(tags, strings.Split(f.Tag.Get("json"), ",")[0])
		}
	}
	andar(reflect.TypeFor[itemExibido]())
	for _, tag := range tags {
		if strings.HasPrefix(tag, "prazo") && !slices.Contains(chavesDoPrazo, tag) ||
			strings.HasPrefix(tag, "inicio") && !slices.Contains(chavesDoInicio, tag) {
			t.Errorf("chave %q fora de chavesDoPrazo/chavesDoInicio", tag)
		}
	}
}
