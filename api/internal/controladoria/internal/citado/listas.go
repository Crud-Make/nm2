package citado

import "strings"

// Listas fechadas do primeiro nome dito sozinho (spec 116, item 6), sem acento.
var (
	tratamento = palavras("seu dona sr sra senhor senhora cliente")
	// cargoOuLugar antes do nome diz que ele não é o cliente: "Dr. Osvaldo", "Santa Clara", "Nossa Senhora da Conceição".
	cargoOuLugar = palavras(`dr dra doutor doutora juiz juiza perito perita desembargador desembargadora ministro ministra promotor
		promotora delegado delegada defensor defensora procurador procuradora advogado advogada sao santo santa senhora rua avenida av
		travessa praca largo bairro cidade municipio comarca povoado fazenda lei forum hospital maternidade escola colegio igreja edificio`)
	// palavraComum também é nome de gente: só vale com tratamento ou com maiúscula no meio da frase.
	palavraComum = palavras(`alba alma amada amado amparo anunciacao aparecida assuncao aurora benta bento branca branco caridade
		celeste clara claro clemente conceicao consolacao constancia constante cruz custodia custodio diva divina domingos dores encarnacao
		esperanca estrela felicidade flor flora franca franco generosa generoso gentil gloria graca ida ira iris jacinto justa justo leal
		leia lia linda luz magna marco marcos margarida maxima maximo mel merces milagres mira modesta modesto natal natividade neves nobre
		paciencia paz penha perola perpetua piedade pilar prazeres preciosa prima primo prospero providencia prudencia ramos remedios rosa
		rosario salvador santa santo santos segundo serena severa severo socorro sol vida violeta vital vitoria`)
	festaOuCidade = palavras("natal salvador") // nem a maiúscula prova: "até o Natal", "audiência de Salvador"
	// Um destes depois do primeiro nome, e fora do nome do cliente, mostra que é outra pessoa, mesmo em minúscula.
	sobrenomeComum = palavras(`aguiar almeida alves amaral andrade antunes araujo assis azevedo barbosa barros bastos batista bezerra borges
		braga brandao brito campos cardoso carvalho castro cavalcante cavalcanti coelho correa correia costa coutinho cruz cunha dantas dias
		duarte esteves falcao farias fernandes ferreira figueiredo filho fonseca franca freitas garcia gomes goncalves guerra guimaraes junior
		lacerda leal leite lima lopes macedo machado magalhaes maia marques martins matos medeiros mello melo mendes menezes mesquita miranda
		monteiro moraes morais moreira mota moura nascimento neto neves nogueira novaes nunes oliveira pacheco paiva passos peixoto pereira
		pessoa pimentel pinto pires prado queiroz ramos rangel reis resende rezende ribeiro rocha rodrigues sales sampaio santana santos silva
		simoes siqueira soares sobrinho sousa souza tavares teixeira torres trindade vargas vasconcelos veloso viana vidal vieira xavier`)
	prenomeComum = palavras(`adriana alexandre amanda ana andre antonia antonio beatriz benedita benedito bruna bruno camila carlos cristina
		daniel davi diego eduarda eduardo fabio felipe fernanda fernando flavio francisca francisco gabriel geraldo guilherme gustavo helena
		henrique hugo isabel joana joao joaquim jorge jose juliana larissa leonardo leticia lucas lucia luciana luis luiz manoel manuel
		marcelo marcia marcio maria mariana mateus matheus miguel patricia paula paulo pedro rafael raimunda raimundo regina renato ricardo
		rita roberto rodrigo samuel sandra sebastiana sebastiao sergio teresa tereza tiago vera victor vitor`)
	palavraDeEmpresa = palavras(`associacao auto banco cia clinica colegio comercial comercio condominio construtora cooperativa distribuidora
		eireli empresa epp escola espolio farmacia fundacao grupo hospital hotel igreja imobiliaria industria instituto loja ltda mei mercadinho
		mercado municipio oficina padaria posto pousada prefeitura restaurante sindicato supermercado transportadora`)
)

func palavras(lista string) map[string]bool {
	out := map[string]bool{}
	for _, p := range strings.Fields(lista) {
		out[p] = true
	}
	return out
}
