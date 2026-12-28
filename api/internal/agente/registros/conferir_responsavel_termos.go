package registros

import (
	"regexp"
	"slices"
)

// Termos do responsável por contexto (rodada 3): o que, em posição de responsável, claramente não é pessoa. Não é
// lista de nomes: é a classe de palavra (substantivo comum de grupo, de cargo e de tempo, pronome indefinido) que
// pode ficar depois de "com", "é do" ou "responsável" sem pôr ninguém como dono da tarefa. Sobrenome comum que é
// também substantivo ("dias") fica fora, para "carla dias" não virar "carla".
var substantivosNaoPessoa = []string{
	// grupo e setor: "está com a equipe do contencioso", "é do jurídico"
	"equipes", "time", "times", "setor", "setores", "area", "areas", "departamento", "departamentos", "nucleo",
	"juridico", "contencioso", "consultivo", "escritorio", "diretoria", "gerencia", "coordenacao", "secretaria",
	"recepcao", "financeiro", "comercial", "atendimento", "administrativo", "administracao", "suporte", "grupo",
	"grupos", "fila", "filas",
	// cargo sem nome: "está com o advogado", "é da estagiária"
	"advogado", "advogada", "advogados", "advogadas", "estagiario", "estagiaria", "estagiarios", "estagiarias",
	"socio", "socia", "socios", "socias", "colega", "colegas", "pessoa", "pessoas", "usuario", "usuarios",
	"clientes", "parte", "partes", "dono", "donos", "donas", "encarregado", "encarregada", "titular",
	// pronome e indefinido: "com você", "com nenhum responsável", "é dele"
	"voces", "dele", "dela", "deles", "delas", "mim", "nos", "mesmo", "mesma", "proprio", "propria", "qualquer",
	"algum", "alguma", "alguns", "algumas", "nenhuns", "outrem",
	// tempo: "é do mês passado", "com hoje" ("março" sem acento é "marco", nome; fica fora)
	"semana", "semanas", "hoje", "amanha", "ontem", "janeiro", "fevereiro", "abril", "maio", "junho",
	"julho", "agosto", "setembro", "outubro", "novembro", "dezembro", "passado", "passada", "periodo",
	// qualidade e modo: "com folga", "com cuidado", "é do tipo urgente"
	"tipo", "folga", "cuidado", "cuidados", "responsabilidade", "pressa", "ressalva", "ressalvas", "observacao",
	"observacoes", "nota", "notas", "comentario", "comentarios", "anexo", "anexos", "historia", "historico",
}

// reOracaoDePosse: a oração fala de quem tem a tarefa; nela, "com X" é posição de responsável ("uma com carla como
// responsável", "a c01 foi atribuída e hoje está com pedro").
var reOracaoDePosse = regexp.MustCompile(`(?i)\b(?:responsave(?:l|is)|responsabilidade|atribuid[ao]s?|designad[ao]s?|` +
	`delegad[ao]s?|repassad[ao]s?|cuid(?:a|am|ou|ando|ado|ada)|don[ao]s?|encarregad[ao]s?|a cargo)\b`)

// oracaoEm devolve a oração (entre vírgula, dois-pontos, ponto e vírgula ou parêntese) que contém f[ini:fim].
func oracaoEm(f string, ini, fim int) string {
	const sep = ",:;()"
	a, b := 0, len(f)
	for i := ini - 1; i >= 0; i-- {
		if slices.Contains([]byte(sep), f[i]) {
			a = i + 1
			break
		}
	}
	for i := fim; i < len(f); i++ {
		if slices.Contains([]byte(sep), f[i]) {
			b = i
			break
		}
	}
	return f[a:b]
}
