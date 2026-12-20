package calculo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// limparFormulario tira as chaves cuja condição do catálogo é falsa (cenário 5): o motor não as vê e elas não são
// gravadas. Dentro de lista, a condição lê primeiro a própria linha, depois o formulário.
func limparFormulario(t motor.TipoDeCalculo, bruto json.RawMessage) (json.RawMessage, error) {
	var f map[string]json.RawMessage
	if err := json.Unmarshal(bruto, &f); err != nil || f == nil {
		return nil, &motor.ErroDeCampo{Campo: "formulario", Motivo: "objeto com os campos do catálogo"}
	}
	var campos []motor.Campo
	for _, g := range t.Grupos {
		campos = append(campos, g.Campos...)
	}
	if err := limparCampos(campos, f, nil); err != nil {
		return nil, err
	}
	limpo, err := json.Marshal(f)
	if err != nil {
		return nil, fmt.Errorf("formulário limpo: %w", err)
	}
	return limpo, nil
}

// limparCampos repete até nada mudar: a condição pode depender de um campo que saiu na volta anterior.
func limparCampos(campos []motor.Campo, f, fora map[string]json.RawMessage) error {
	for mudou := true; mudou; {
		mudou = false
		for _, c := range campos {
			if _, tem := f[c.Chave]; tem && c.Condicao != nil && !condicaoVale(*c.Condicao, f, fora) {
				delete(f, c.Chave)
				mudou = true
			}
		}
	}
	for _, c := range campos {
		if len(c.Itens) == 0 || f[c.Chave] == nil {
			continue
		}
		if err := limparLista(c, f); err != nil {
			return err
		}
	}
	return nil
}

func limparLista(c motor.Campo, f map[string]json.RawMessage) error {
	var linhas []map[string]json.RawMessage
	if err := json.Unmarshal(f[c.Chave], &linhas); err != nil {
		return &motor.ErroDeCampo{Campo: c.Chave, Motivo: "lista de objetos"}
	}
	for _, linha := range linhas {
		if linha == nil {
			return &motor.ErroDeCampo{Campo: c.Chave, Motivo: "lista de objetos"}
		}
		if err := limparCampos(c.Itens, linha, f); err != nil {
			return err
		}
	}
	bruto, err := json.Marshal(linhas)
	if err != nil {
		return fmt.Errorf("lista %s: %w", c.Chave, err)
	}
	f[c.Chave] = bruto
	return nil
}

func condicaoVale(c motor.Condicao, f, fora map[string]json.RawMessage) bool {
	v, tem := f[c.Campo]
	if !tem {
		v, tem = fora[c.Campo]
	}
	return tem && slices.Contains(c.Valores, comoTexto(v))
}

// comoTexto compara opção, booleano e número pelo texto: "sim", true e 2 viram "sim", "true" e "2".
func comoTexto(v json.RawMessage) string {
	var s string
	if json.Unmarshal(v, &s) == nil {
		return s
	}
	return string(bytes.TrimSpace(v))
}
