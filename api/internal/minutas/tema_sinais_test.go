package minutas

import "testing"

// O nome cadastrado sai do tema mesmo sendo raro e em minúscula; a palavra comum do contato fica (spec 115, item 9). Fictícios.
func TestLimparTema_CadastradoNaoDependeDaListaDeNomes(t *testing.T) {
	cadastro := []string{"Quitéria Quixaba", "Ana Auxílio Maternidade", "Construtora Aurora Ltda", "Saúde Total", "2026 Adeilton", "Vizinha Genivalda"}
	for _, c := range []struct{ tema, conversa, quer string }{
		{"aposentadoria rural da quitéria", "a quitéria ligou", "aposentadoria rural"},
		{"aposentadoria rural da quitéria", "", "aposentadoria rural"},
		{"aposentadoria rural quiteria", "", "aposentadoria rural"},
		{"aposentadoria rural da genivalda", "", "aposentadoria rural"},
		{"aposentadoria rural de adeilton", "", "aposentadoria rural"},
		{"auxílio maternidade rural", "a Ana Auxílio Maternidade ligou", "auxílio maternidade rural"},
		{"atraso da construtora na entrega", "", "atraso da construtora na entrega"},
		{"direito à saúde pelo SUS em 2026", "", "direito à saúde pelo SUS em 2026"},
	} {
		if got, recusa := LimparTema(c.tema, c.conversa, cadastro); got != c.quer || recusa != "" {
			t.Errorf("LimparTema(%q) = %q, %q; quer %q", c.tema, got, recusa, c.quer)
		}
	}
	if got, recusa := LimparTema("aposentadoria da quitéria", "a quitéria ligou", cadastro); got != "" || recusa != TemaComDado {
		t.Errorf("saiu %q, %q", got, recusa)
	}
}

// Sem cadastro, o nome que a caixa, o sufixo de empresa, o papel ou um caractere invisível denunciam. Tudo fictício.
func TestLimparTema_SinaisDeNomeSemCadastro(t *testing.T) {
	for _, c := range []struct{ nome, tema, conversa, quer string }{
		{"invisível no primeiro nome", "aposentadoria rural de Ma\u200bria Quixaba", "", "aposentadoria rural"},
		{"hífen opcional", "aposentadoria rural de Ma\u00adria Qui\u00adxaba", "", "aposentadoria rural"},
		{"invisível no lugar do espaço", "aposentadoria rural de Maria\u200bQuixaba", "", "aposentadoria rural"},
		{"invisível na conversa", "pensão por morte da quixaba", "a Ma\u200bria Quix\u2060aba ligou", "pensão por morte"},

		{"maiúsculas e nome raro", "aposentadoria rural de QUITERIA QUIXABA", "", "aposentadoria rural"},
		{"maiúsculas no começo", "QUITERIA DA QUIXABA LIMA aposentadoria rural", "", "aposentadoria rural"},
		{"maiúsculas e sobrenome curto", "aposentadoria rural ANA LIMA", "", "aposentadoria rural"},
		{"tudo em maiúscula", "APOSENTADORIA RURAL DE ANA LIMA", "", "APOSENTADORIA RURAL"},
		{"maiúsculas na conversa", "pensão por morte da quixaba", "a QUITERIA QUIXABA ligou", "pensão por morte"},

		{"Ltda", "dívida tributária da Varejo Azul Ltda", "", "dívida tributária"},
		{"Ltda com ponto", "dívida tributária da Varejo Azul Ltda. parcelamento", "", "dívida tributária parcelamento"},
		{"& Cia", "dívida tributária da Quixaba & Cia Ltda", "", "dívida tributária"},
		{"EIRELI", "dívida tributária da Varejo Azul EIRELI", "", "dívida tributária"},
		{"ME", "dívida tributária de Varejo Azul ME", "", "dívida tributária"},
		{"EPP", "dívida tributária Varejo Azul - EPP", "", "dívida tributária"},
		{"S.A.", "dívida tributária da Varejo Azul S.A. parcelamento", "", "dívida tributária parcelamento"},
		{"S/A em minúscula", "dívida tributária da mandacaru s/a", "", "dívida tributária"},
		{"construtora em minúscula", "multa contratual da construtora mandacaru ltda", "", "multa contratual da construtora"},
		{"empresa da conversa", "multa contratual da mandacaru", "a Construtora Mandacaru Ltda ligou", "multa contratual"},

		{"cliente em minúscula", "pensão por morte cliente fulano beltrano", "", "pensão por morte"},
		{"cliente com ligação", "pensão por morte do cliente fulano da quixaba", "", "pensão por morte"},
		{"cliente e um nome com maiúscula", "pensão por morte do cliente Quitéria", "", "pensão por morte"},
		{"dona", "pensão por morte dona quitéria", "", "pensão por morte"},
	} {
		if got, recusa := LimparTema(c.tema, c.conversa, nil); got != c.quer || recusa != "" {
			t.Errorf("%s: LimparTema(%q) = %q, %q; quer %q", c.nome, c.tema, got, recusa, c.quer)
		}
	}
}

// A pergunta pública sai inteira, com a conversa vazia ou cheia de nome dos outros, com e sem cadastro.
func TestLimparTema_PerguntaPublicaSaiInteira(t *testing.T) {
	conversas := []string{"", "a QUITERIA QUIXABA ligou, e a Construtora Mandacaru Ltda não pagou o réu Beltrano Sertanejo\n" +
		"cliente: Genivalda Tapuia\nprocesso da Maria Quixaba contra o Varejo Azul S.A.\n**Responsável:** Sicrana Mota"}
	cadastros := [][]string{nil, {"Quitéria Quixaba", "Genivalda Tapuia", "Construtora Mandacaru Ltda", "Saúde Total", "Vida Nova", "Seguro Fácil",
		"João Bahia", "Motorista Carlos", "2026 Joana", "Rosa Lima", "Banco Sertanejo S.A."}}
	for _, tema := range []string{
		"aposentadoria do segurado especial rural", "contribuição do segurado facultativo baixa renda", "BPC LOAS para autista renda familiar",
		"segurado desempregado período de graça", "dona de casa pode contribuir ao INSS", "revisão da vida toda no Supremo Tribunal Federal",
		"multa do FGTS na demissão sem justa causa", "horas extras do motorista de aplicativo", "testemunha ocular no processo do trabalho",
		"golpe no Mercado Livre responsabilidade da plataforma", "negativação indevida Serasa dano moral",
		"cliente negativado indevidamente pelo banco", "cliente vítima de golpe pix banco responde", "paciente oncológico isenção de imposto de renda",
		"paciente diabético fornecimento de insulina", "assembleia geral virtual S/A", "exclusão de sócio minoritário ltda", "golpe do WHATSAPP CLONADO",
		"plano de saúde negativa de home care ao paciente idoso", "direito à saúde e medicamento pelo SUS",
		"guarda compartilhada e pensão alimentícia", "união estável direito à herança", "Lei Maria da Penha medida protetiva",
		"ITCMD na Bahia alíquota 2026", "diferença entre MEI, ME e EPP no Simples Nacional", "como encerrar ltda inativa",
		"responsabilidade dos administradores de S.A.", "Bolsa Família quem tem direito em 2026", "Minha Casa Minha Vida atraso na entrega",
		"concurso da Prefeitura de Salvador 2026", "réu primário tem direito a regime aberto", "REVISÃO DA VIDA TODA INSS 2026",
	} {
		for _, conversa := range conversas {
			for _, cadastro := range cadastros {
				if got, recusa := LimparTema(tema, conversa+"\n"+tema+"?", cadastro); got != tema || recusa != "" {
					t.Errorf("LimparTema(%q) = %q, %q com a conversa %q e %v", tema, got, recusa, conversa, cadastro)
				}
			}
		}
	}
}
