package historico

import (
	"encoding/json"
	"strconv"
	"strings"
)

// trechoSanitizado é o valor de um caminho de campos_sanitizados lido da cópia já mascarada (contrato RegistroEmRevisao).
type trechoSanitizado struct {
	Campo           string  `json:"campo"`
	ValorSanitizado *string `json:"valorSanitizado"`
}

// trechosDosCampos lê cada caminho no dados sanitizado; caminho que não resolve, ou que não termina em texto, vai nulo.
// Só recebe o dados da tabela (a cópia mascarada); o original cifrado nunca chega aqui.
func trechosDosCampos(dados []byte, campos []string) []trechoSanitizado {
	var raiz any
	if json.Unmarshal(dados, &raiz) != nil {
		raiz = nil
	}
	out := make([]trechoSanitizado, 0, len(campos))
	for _, c := range campos {
		t := trechoSanitizado{Campo: c}
		if s, ok := lerCaminho(raiz, c).(string); ok {
			t.ValorSanitizado = &s
		}
		out = append(out, t)
	}
	return out
}

// lerCaminho segue um caminho do tipo "metadados_parciais.lista[1]" como o sanitizarLinha o escreve: chave de objeto
// separada por ponto, índice de lista entre colchetes. A chave pode ter ponto ou colchete, então em cada objeto vale a
// chave mais longa que encaixa no começo do resto do caminho. Não resolve = nil.
func lerCaminho(v any, caminho string) any {
	if caminho == "" {
		return v
	}
	switch t := v.(type) {
	case map[string]any:
		return lerChave(t, caminho)
	case []any:
		if caminho[0] != '[' {
			return nil
		}
		fim := strings.IndexByte(caminho, ']')
		if fim < 2 {
			return nil
		}
		i, err := strconv.Atoi(caminho[1:fim])
		if err != nil || i < 0 || i >= len(t) {
			return nil
		}
		return lerCaminho(t[i], tirarPonto(caminho[fim+1:]))
	}
	return nil
}

// lerChave acha, entre as chaves do objeto, a mais longa seguida de fim, ponto ou colchete.
func lerChave(m map[string]any, caminho string) any {
	melhor := -1
	for k := range m {
		if len(k) <= melhor || !strings.HasPrefix(caminho, k) {
			continue
		}
		if resto := caminho[len(k):]; resto == "" || resto[0] == '.' || resto[0] == '[' {
			melhor = len(k)
		}
	}
	if melhor < 0 {
		return nil
	}
	return lerCaminho(m[caminho[:melhor]], tirarPonto(caminho[melhor:]))
}

// tirarPonto tira o ponto que separa o próximo nível; colchete fica, porque é o que diz "índice de lista".
func tirarPonto(resto string) string {
	if strings.HasPrefix(resto, ".") {
		return resto[1:]
	}
	return resto
}
