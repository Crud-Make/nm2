package minutas

import "testing"

// Spec 116, item 30: o lugar que também é nome de quem a conversa cita fica no tema, e a pessoa sai. Nomes fictícios.
func TestLimparTema_LugarQueENomeDeAlguem(t *testing.T) {
	const paulo, ana = "o cliente João Paulo Ferreira quer saber", "cria tarefa pra Ana Santos"
	for _, c := range []struct{ tema, conversa, nome, quer string }{
		{"prazo do recurso do auxílio reclusão em São Paulo", paulo, "João Paulo Ferreira", "prazo do recurso do auxílio reclusão em São Paulo"},
		{"prazo do recurso do auxílio reclusão em sao paulo", paulo, "João Paulo Ferreira", "prazo do recurso do auxílio reclusão em sao paulo"},
		{"salário mínimo regional em Santos", ana, "Ana Santos", "salário mínimo regional em Santos"},
		{"concurso do governo da Bahia", "a cliente Maria Bahia ligou", "Maria Bahia", "concurso do governo da Bahia"},
		{"defesa no tribunal de justiça da Bahia", "a cliente Maria Bahia ligou", "Maria Bahia", "defesa no tribunal de justiça da Bahia"},
		{"concurso na Bahia", "o cliente Edvaldo Bahia ligou", "Edvaldo Bahia", "concurso na Bahia"},
		{"ITCMD de Porto Alegre", "a Sandra Porto ligou", "Sandra Porto", "ITCMD de Porto Alegre"},
		{"feriado de nossa senhora Aparecida", "a cliente Maria Aparecida ligou", "Maria Aparecida", "feriado de nossa senhora Aparecida"},
		{"ITCMD em Porto Alegre", "a Sandra Porto ligou", "Sandra Porto", "ITCMD em Porto Alegre"},
		{"feriado em João Pessoa", paulo, "João Paulo Ferreira", "feriado em João Pessoa"},
		{"ITCMD em Salvador", "o cliente Salvador Pereira ligou", "Salvador Pereira", "ITCMD em Salvador"},
		{"ITCMD no Espírito Santo", "a cliente Maria do Espírito Santo ligou", "Maria do Espírito Santo", "ITCMD no Espírito Santo"},
		{"salário mínimo regional em Santos", "a cliente Jandira Santos ligou", "Jandira Santos", "salário mínimo regional em Santos"},
		{"concurso em Santa Maria", "a cliente Maria Quixaba ligou", "Maria Quixaba", "concurso em Santa Maria"},

		{"auxílio reclusão do João Paulo de São Paulo", paulo, "João Paulo Ferreira", "auxílio reclusão de São Paulo"},
		{"auxílio reclusão do Paulo em São Paulo", paulo, "João Paulo Ferreira", "auxílio reclusão em São Paulo"},
		{"salário mínimo regional da Ana Santos em Santos", ana, "Ana Santos", "salário mínimo regional em Santos"},
		{"salário mínimo regional da Ana em Santos", ana, "Ana Santos", "salário mínimo regional em Santos"},
		{"pensão por morte da Santos", ana, "Ana Santos", "pensão por morte"},
		{"pensão por morte em Ana Santos", ana, "Ana Santos", "pensão por morte"},
		{"agressão e pensão em Paulo", paulo, "João Paulo Ferreira", "agressão e pensão"},
		{"herdeiros necessários são Paulo e a viúva", paulo, "João Paulo Ferreira", "herdeiros necessários são e a viúva"},
		{"dissolução da sociedade se os sócios são Santos e outro", "a cliente Ana Santos ligou", "Ana Santos", "dissolução da sociedade se os sócios são e outro"},
		{"pensão por morte do Salvador", "o cliente Salvador Pereira ligou", "Salvador Pereira", "pensão por morte"},
		{"pensão por morte da Maria do Espírito Santo", "a cliente Maria do Espírito Santo ligou", "Maria do Espírito Santo", "pensão por morte"},
		{"aposentadoria rural da dona Bahia", "a cliente Maria Bahia ligou", "Maria Bahia", "aposentadoria rural"},
		{"recurso do INSS da senhora Bahia", "a cliente Maria Bahia ligou", "Maria Bahia", "recurso do INSS"},
		{"multa do FGTS que a Bahia não recebeu", "a cliente Maria Bahia ligou", "Maria Bahia", "multa do FGTS não recebeu"},
		{"auxílio doença pelo estado de Vitória", "a cliente Ana Vitória ligou", "Ana Vitória", "auxílio doença pelo estado"},
		{"pensão por morte da dona Espírito Santo", "a cliente Maria do Espírito Santo ligou", "Maria do Espírito Santo", "pensão por morte"},
		{"multa contratual na Mandacaru", "a Construtora Mandacaru Ltda ligou", "Construtora Mandacaru Ltda", "multa contratual"},
	} {
		for _, cadastro := range [][]string{{c.nome}, nil} {
			if got, recusa := LimparTema(c.tema, c.conversa, cadastro); got != c.quer || recusa != "" {
				t.Errorf("LimparTema(%q) com %q e o cadastro %v = %q, %q; quer %q", c.tema, c.conversa, cadastro, got, recusa, c.quer)
			}
		}
	}
}
