package acervo

// avisoDeMencao vai na frente do trecho que só cita o ID da pergunta (spec 091, 2ª rodada, item 1): o modelo não o
// toma pelo conteúdo da tarefa.
const avisoDeMencao = "(menção ao ID dentro de outra tarefa; não é o conteúdo da tarefa)"

// comAvisoDeMencao devolve o conteúdo com o aviso na primeira linha quando o trecho é menção; senão, como veio.
func comAvisoDeMencao(t Trecho) string {
	if !t.Mencao {
		return t.Conteudo
	}
	return avisoDeMencao + "\n" + t.Conteudo
}
