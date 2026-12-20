package historico

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"unicode/utf8"
)

// linhaLida é uma linha válida: os bytes crus (para o hash) e o objeto decodificado com números intactos.
type linhaLida struct {
	numero  int
	crua    []byte
	id      string
	valores map[string]any
}

// lerLinha valida uma linha; o motivo nunca traz o trecho da linha (o erro do JSON é reescrito).
func lerLinha(numero int, crua []byte) (linhaLida, []Problema) {
	falha := func(campo, motivo string) (linhaLida, []Problema) {
		return linhaLida{}, []Problema{{Linha: numero, Campo: campo, Motivo: motivo}}
	}
	texto := bytes.TrimSuffix(crua, []byte("\r"))
	switch {
	case len(bytes.TrimSpace(texto)) == 0:
		return falha("", "linha vazia")
	case !utf8.Valid(texto):
		return falha("", "UTF-8 inválido")
	}
	valores, err := decodificarObjeto(texto)
	if err != nil {
		return falha("", "não é um objeto JSON")
	}
	var probs []Problema
	for k := range valores {
		if !chaveConhecida(k) {
			probs = append(probs, Problema{Linha: numero, Campo: nomeSeguro(k), Motivo: "chave fora das 15"})
		}
	}
	for _, k := range chaves {
		if v, ok := valores[k]; ok && !tipoAceito(k, v) {
			probs = append(probs, Problema{Linha: numero, Campo: k, Motivo: "tipo fora do aceito"})
		}
	}
	id, _ := valores["clickup_id"].(string)
	if strings.TrimSpace(id) == "" {
		probs = append(probs, Problema{Linha: numero, Campo: "clickup_id", Motivo: "clickup_id ausente ou vazio"})
	} else if idSuspeito(id) {
		// o ID é a chave do registro e aparece ao Caco: com cara de credencial, a versão volta para o admin corrigir
		probs = append(probs, Problema{Linha: numero, Campo: "clickup_id", Motivo: "clickup_id fora do formato do ClickUp"})
	}
	slices.SortFunc(probs, func(a, b Problema) int { return strings.Compare(a.Campo, b.Campo) })
	return linhaLida{numero: numero, crua: crua, id: id, valores: valores}, probs
}

// decodificarObjeto aceita só um objeto JSON e nada depois dele; números ficam como vieram (json.Number).
func decodificarObjeto(texto []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(texto))
	dec.UseNumber()
	var v map[string]any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if v == nil {
		return nil, errors.New("nulo")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("sobra depois do objeto")
	}
	return v, nil
}

// tipoAceito aplica a tabela da spec: metadados qualquer JSON; responsáveis lista de textos ou nulo; o resto texto ou nulo.
func tipoAceito(chave string, v any) bool {
	switch chave {
	case "metadados_parciais":
		return true
	case "clickup_id":
		_, ok := v.(string)
		return ok
	case "responsaveis_historicos":
		if v == nil {
			return true
		}
		lista, ok := v.([]any)
		if !ok {
			return false
		}
		for _, item := range lista {
			if _, ok := item.(string); !ok {
				return false
			}
		}
		return true
	default:
		_, ok := v.(string)
		return v == nil || ok
	}
}

// nomeTipo é o tipo do valor no inventário.
func nomeTipo(v any) string {
	switch v.(type) {
	case nil:
		return "nulo"
	case string:
		return "texto"
	case []any:
		return "lista"
	case map[string]any:
		return "objeto"
	case json.Number:
		return "numero"
	case bool:
		return "booleano"
	}
	return "desconhecido"
}

// canonico serializa o objeto com as chaves em ordem e sem escapar HTML: o mesmo conteúdo dá os mesmos bytes.
func canonico(v map[string]any) []byte { return canonicoValor(v) }

// canonicoValor é o canonico para qualquer valor JSON (metadados_parciais).
func canonicoValor(v any) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v) // map de valores vindos do próprio JSON: sempre serializa
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}

func sha256Hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
