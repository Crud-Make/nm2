package orquestrador

import (
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 104, itens 4 e 8: o que não serve em buscas sai sem erro, e o domínio nunca se perde por causa dele.
func TestClassificar_BuscasInvalidasNaoPerdemODominio(t *testing.T) {
	conversa := []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "qual o prazo do processo 0001 na lei 15?"}, {Papel: ia.PapelAssistente, Texto: "Cinco dias."},
		{Papel: ia.PapelUsuario, Texto: "E o outro?"}}
	for nome, c := range map[string]struct {
		campos, completa string
		buscas           []string
	}{
		"ausente":            {`"x": 1`, "", nil},
		"nulo":               {`"continua": null, "buscas": null`, "", nil},
		"texto no lugar":     {`"buscas": "um texto"`, "", nil},
		"tipo misto":         {`"continua": "sim", "buscas": [1, null, {"a": 1}, "prazo do outro"]`, "", []string{"prazo do outro"}},
		"vazio e igual":      {`"buscas": ["  ", "e o OUTRO? "]`, "", nil},
		"longo":              {`"buscas": ["` + strings.Repeat("é", maxRunasBusca+1) + `", "` + strings.Repeat("é", maxRunasBusca) + `"]`, "", []string{strings.Repeat("é", maxRunasBusca)}},
		"mais de duas":       {`"buscas": ["a", "A", "b", "c"]`, "", []string{"a", "b"}},
		"número inventado":   {`"buscas": ["prazo na lei 5", "prazo do 0002", "honorários de R$ 900"]`, "", nil},
		"número da conversa": {`"continua": true, "buscas": ["prazo do outro processo 0001", "lei 15"]`, "prazo do outro processo 0001", []string{"prazo do outro processo 0001", "lei 15"}},
		"aspas soltas":       {`"continua": true, "buscas": ["o "outro" prazo"]`, "", nil},
	} {
		e, _, err := classificar(t.Context(), iateste.Novo(iateste.Texto(`{"dominio": "acervo", "confianca": 0.9, `+c.campos+`}`)), conversa, false, false)
		if err != nil || e.dominio != dominioAcervo || !slices.Equal(e.buscas, c.buscas) || e.completa != c.completa {
			t.Errorf("%s: %+v (%v)", nome, e, err)
		}
	}
	e, _, err := classificar(t.Context(), iateste.Novo(iateste.Texto(`{"dominio": "acervo", "confianca": 0.9, "buscas": ["cortado no me`)), conversa, false, false)
	if err != nil || e.dominio != dominioAcervo || len(e.buscas) != 0 {
		t.Errorf("cortado: %+v (%v)", e, err)
	}
	e, _, err = classificar(t.Context(), iateste.Novo(iateste.Texto(`{"dominio": "acervo", "confianca": 0.9, "continua": true, "buscas": ["prazo"]}`)), conversa[2:], false, false)
	if err != nil || e.completa != "" || len(e.buscas) != 1 {
		t.Errorf("sem conversa antes não há continuação: %+v (%v)", e, err)
	}
}
