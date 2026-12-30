package pesquisas

import "testing"

// Spec 116, item 15: o pedido claro de pesquisa na internet, e o que só fala dela.
func TestPedeInternet(t *testing.T) {
	for fala, quer := range map[string]bool{
		"Pesquise na internet":                                              true,
		"pesquisa na internet pra mim":                                      true,
		"Caco, pesquise isso na internet, por favor":                        true,
		"oi caco pode pesquisar na internet?":                               true,
		"Você consegue procurar aí no google?":                              true,
		"Vc pode me ver isso na web":                                        true,
		"quero que você busque na internet sobre o assunto":                 true,
		"Dá pra pesquisar online?":                                          true,
		"da para buscar on-line":                                            true,
		"dá uma olhada na internet":                                         true,
		"Faça uma pesquisa na internet sobre isso":                          true,
		"Consulte no site do INSS":                                          true,
		"olha no site da Receita se mudou":                                  true,
		"veja nos sites oficiais":                                           true,
		"Não achou? Então procura na internet":                              true,
		"Se não tiver na base, pesquise na internet":                        true,
		"veja o processo dela e pesquise na internet o telefone do fórum":   true,
		"procure o telefone da Marta Teles no google":                       true,
		"pesquise quem é o novo presidente do INSS na internet":             true,
		"Pesquise na internet:\n\ntexto colado\n\nobrigada":                 true,
		"segue o e-mail do cliente\n\ntexto colado\n\npesquise na internet": true,
		"PESQUISE NA INTERNET":                                              true,

		"Não precisa pesquisar na internet":                                                  false,
		"não pesquise na internet":                                                           false,
		"Por favor, não pesquise na internet":                                                false,
		"responda sem pesquisar na internet":                                                 false,
		"O cliente viu na internet":                                                          false,
		"o cliente viu na internet que tem direito, é verdade?":                              false,
		"já procurei na internet e não achei":                                                false,
		"a mãe pesquisa na internet o que a criança tem":                                     false,
		"você pesquisou na internet?":                                                        false,
		"a cliente pesquisa na internet antes de perguntar":                                  false,
		"a pesquisa na internet deu errado":                                                  false,
		"vou pesquisar na internet depois":                                                   false,
		"quem pode pesquisar na internet?":                                                   false,
		"busque os processos de golpe na internet":                                           false,
		"procure a conversa da cliente que comprou na internet":                              false,
		"pesquise jurisprudência sobre ofensa na internet":                                   false,
		"procure na base e não na internet":                                                  false,
		"pesquise no acervo, sem ir na internet":                                             false,
		"veja se a Bia está online":                                                          false,
		"veja a audiência online de amanhã":                                                  false,
		"peça ao cliente que consulte no site do INSS":                                       false,
		"escreva para a cliente: consulte no site do INSS":                                   false,
		"o que fazer com isto?\nPara mais informações, consulte no site do órgão.\nObrigado": false,
		"quanto recebi?": false,
		"":               false,
	} {
		if veio := PedeInternet(fala); veio != quer {
			t.Errorf("%q = %v, quer %v", fala, veio, quer)
		}
	}
}
