package conhecimento

import "strings"

// chaveDeConteudo é a chave da deduplicação de toda busca (spec 091, 2ª rodada, item 2): o tarefa_id, ":" e o corpo
// sem a linha "[Tarefa x] título" (corpoDoTrecho), sem nenhum espaço (unicode.IsSpace) e em minúsculas. O mesmo texto
// da mesma tarefa em duas fontes dá a mesma chave; tarefas diferentes nunca, porque o ID não tem ":".
// Trecho sem tarefa vai com tarefa vazia. A prova no backend usa a mesma regra em SQL (com md5); o
// TestChaveDeConteudo_IgualAoSQL confere no Postgres que as duas dão a mesma chave.
func chaveDeConteudo(tarefa, conteudo string) string {
	return tarefa + ":" + strings.ToLower(semEspacos(corpoDoTrecho(trechoGravado{conteudo: conteudo})))
}

// semRepetir tira os trechos de chave de conteúdo repetida; fica o primeiro, o de melhor posição. A tarefa vem do
// cabeçalho, o mesmo valor que a indexação grava em tarefa_id.
func semRepetir(ts []Trecho) []Trecho {
	saida, vistos := make([]Trecho, 0, len(ts)), make(map[string]bool, len(ts))
	for _, t := range ts {
		if k := chaveDeConteudo(tarefaDoTrecho(t.Conteudo), t.Conteudo); !vistos[k] {
			vistos[k] = true
			saida = append(saida, t)
		}
	}
	return saida
}
