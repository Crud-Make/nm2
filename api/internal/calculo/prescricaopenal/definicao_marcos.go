package prescricaopenal

import "github.com/Crud-Make/nm2/api/internal/calculo/motor"

// Motivos de suspensão do prazo (CP art. 116 e leis processuais).
const (
	susp366         = "art366"
	suspPrejudicial = "prejudicial"
	suspExterior    = "exterior"
	suspRecursos    = "recursos"
	suspANPP        = "anpp"
	suspPreso       = "preso_outro_motivo"
	suspSursis      = "sursis_processual"
	suspOutro       = "outro"
)

// rotuloSuspensao dá o rótulo e a fonte de cada motivo.
var rotuloSuspensao = map[string][2]string{
	susp366:         {"Citação por edital sem comparecimento", "CPP art. 366"},
	suspPrejudicial: {"Questão prejudicial", fonte116 + ", I"},
	suspExterior:    {"Cumprimento de pena no exterior", fonte116 + ", II"},
	suspRecursos:    {"Embargos ou recursos inadmissíveis aos tribunais superiores", fonte116 + ", III"},
	suspANPP:        {"Acordo de não persecução penal não cumprido", fonte116 + ", IV"},
	suspPreso:       {"Preso por outro motivo, após o trânsito", fonte116 + ", par. ún."},
	suspSursis:      {"Suspensão condicional do processo", "Lei 9.099/1995 art. 89, §6º"},
	suspOutro:       {"Outra suspensão legal", "indicada pelo advogado"},
}

var ordemSuspensoes = []string{susp366, suspPrejudicial, suspExterior, suspRecursos, suspANPP, suspPreso, suspSursis, suspOutro}

func grupoMarcos() motor.Grupo {
	marco := func(chave, rotulo, fonte, ajuda string) motor.Campo {
		return motor.Campo{Chave: chave, Rotulo: rotulo, Tipo: campoData, Fonte: fonte, Ajuda: ajuda}
	}
	campos := []motor.Campo{
		marco("dataRecebimentoDenuncia", "Recebimento da denúncia ou queixa", fonte117+", I", ""),
		marco("dataPronuncia", "Pronúncia", fonte117+", II", "só no júri"),
		marco("dataConfirmacaoPronuncia", "Decisão confirmatória da pronúncia", fonte117+", III", ""),
		marco("dataSentenca", "Publicação da sentença condenatória recorrível", fonte117+", IV", ""),
		marco("dataAcordao", "Publicação do acórdão condenatório recorrível", fonte117+", IV", ""),
		marco("dataTransitoAcusacao", "Trânsito em julgado para a acusação", fonte110+", §1º; "+fonte112+", I",
			"abre a retroativa e a executória"),
		marco("dataTransitoAmbas", "Trânsito em julgado para ambas as partes", fonte112+", I", "encerra a intercorrente"),
		marco("dataInicioCumprimento", "Início do cumprimento da pena", fonte117+", V", ""),
		marco("dataInterrupcaoExecucao", "Fuga ou revogação do livramento ou do sursis", fonte112+", I e II; "+fonte113,
			"a executória recomeça pelo restante da pena"),
	}
	campos = append(campos, pena("penaRestante", "Restante da pena", false, "o que faltava cumprir na fuga ou na revogação",
		nil)...)
	campos = append(campos,
		marco("dataContinuacaoCumprimento", "Continuação do cumprimento (recaptura)", fonte117+", V", ""),
		marco("dataReincidencia", "Reincidência", fonte117+", VI", "interrompe só a executória"))
	return motor.Grupo{Chave: "marcos", Titulo: "Marcos interruptivos (CP art. 117)", Campos: campos}
}

func grupoSuspensoes() motor.Grupo {
	opcoes := make([]motor.Opcao, 0, len(ordemSuspensoes))
	for _, m := range ordemSuspensoes {
		opcoes = append(opcoes, motor.Opcao{Valor: m, Rotulo: rotuloSuspensao[m][0], Fonte: rotuloSuspensao[m][1]})
	}
	return motor.Grupo{Chave: "lancamentos", Titulo: "Suspensões do prazo (CP art. 116)", Campos: []motor.Campo{
		{Chave: "suspensoes", Rotulo: "Períodos de suspensão", Tipo: campoLista, MaxItens: maxSuspensoes, Fonte: fonte116,
			Ajuda: "o prazo para de correr de \"de\" a \"até\" (inclusive) e retoma de onde parou", Itens: []motor.Campo{
				{Chave: "motivo", Rotulo: "Motivo", Tipo: campoOpcao, Obrigatorio: true, Padrao: susp366, Opcoes: opcoes},
				{Chave: "de", Rotulo: "De", Tipo: campoData, Obrigatorio: true},
				{Chave: "ate", Rotulo: "Até", Tipo: campoData, Ajuda: "vazio: ainda suspensa na data de referência"},
			}},
	}}
}
