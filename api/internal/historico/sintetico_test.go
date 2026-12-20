package historico

import (
	"encoding/json"
	"strings"
)

// Arquivo sintético (nunca o real): 15 chaves, nulo, lista vazia, "não retornado pela origem.", datas boas e ruins e
// credenciais inventadas.
const (
	senhaFalsa = "abc123segredo"
	chaveFalsa = "sk" + "-FAKEfake0000000000000000aaaa"
)

func linhaSintetica(id string, mudar map[string]any) string {
	v := map[string]any{
		"clickup_id": id, "titulo": "Tarefa " + id, "espaco": "Espaço A", "pasta": "Pasta 1", "lista": "Lista X",
		"status_historico": "em andamento", "prioridade_historica": nil,
		"inicio_historico": "04/07/2026 04:00 AM (America/Sao_Paulo)", "prazo_historico": naoRetornado,
		"arquivada_historico": nil, "metadados_parciais": map[string]any{"origem": "sintetico", "n": 1},
		"link_original": "https://app.clickup.com/t/" + id, "fonte": "clickup", "validacao_operacional": "pendente",
		"responsaveis_historicos": []any{"Pessoa A"},
	}
	for k, x := range mudar {
		if x == "<apagar>" {
			delete(v, k)
			continue
		}
		v[k] = x
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func arquivoSintetico() []byte {
	linhas := []string{
		linhaSintetica("t1", nil),
		linhaSintetica("t2", map[string]any{"responsaveis_historicos": []any{}, "prazo_historico": nil,
			"inicio_historico": "02/23/2026 11:45 PM (America/Sao_Paulo)", "arquivada_historico": "sim"}),
		linhaSintetica("t3", map[string]any{"responsaveis_historicos": nil, "titulo": naoRetornado,
			"prazo_historico": "02/30/2026 04:00 AM (America/Sao_Paulo)"}),
		linhaSintetica("t4", map[string]any{"titulo": "acesso senha: " + senhaFalsa,
			"metadados_parciais": map[string]any{"api": chaveFalsa, "lista": []any{"ok", "token=" + senhaFalsa}}}),
		linhaSintetica("t5", map[string]any{"pasta": "<apagar>", "metadados_parciais": []any{}}),
		linhaSintetica("t1", nil), // repetido idêntico
	}
	return []byte(strings.Join(linhas, "\n") + "\n")
}

func esperadoDe(dados []byte) Esperado {
	md, sha := hashes(dados)
	return Esperado{Tamanho: int64(len(dados)), MD5: md, SHA256: sha}
}
