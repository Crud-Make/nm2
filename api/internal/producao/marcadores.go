package producao

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Marcador é um {{campo}} que o preenchimento conhece (spec 034, cenário 5).
type Marcador struct {
	Chave     string `json:"chave"`
	Descricao string `json:"descricao"`
}

// Marcadores é a lista da tela de modelo, na ordem do NM ONE (useProducaoJuridica.ts:373-378).
var Marcadores = []Marcador{
	{"cliente_nome", "Nome do cliente"},
	{"cliente_cpf_cnpj", "CPF ou CNPJ do cliente"},
	{"cliente_rg", "RG do cliente"},
	{"cliente_estado_civil", "Estado civil do cliente"},
	{"cliente_profissao", "Profissão do cliente"},
	{"cliente_endereco", "Endereço do cliente"},
	{"cliente_cep", "CEP do cliente"},
	{"cliente_telefone", "Telefone do cliente"},
	{"cliente_email", "E-mail do cliente"},
	{"processo_numero", "Número do processo"},
	{"processo_vara", "Vara do processo"},
	{"processo_tribunal", "Tribunal, lido do número CNJ"},
	{"parte_contraria", "Parte contrária"},
	{"advogado_nome", "Advogado responsável pelo cliente, ou quem gera"},
	{"data_hoje", "Data de hoje por extenso"},
	{"testemunhas_lista", "Rol de testemunhas"},
}

var padraoMarcador = regexp.MustCompile(`\{\{(\w+)\}\}`)

var meses = strings.Fields("janeiro fevereiro março abril maio junho julho agosto setembro outubro novembro dezembro")

// Preencher troca cada {{marcador}} pelo valor; sem valor ou desconhecido vira [marcador] visível, nunca some
// (spec 034, cenário 4). Devolve também quantos ficaram faltando.
func Preencher(conteudo string, valores map[string]string) (string, int) {
	faltando := 0
	texto := padraoMarcador.ReplaceAllStringFunc(conteudo, func(m string) string {
		chave := m[2 : len(m)-2]
		if v := strings.TrimSpace(valores[chave]); v != "" {
			return v
		}
		faltando++
		return "[" + chave + "]"
	})
	return texto, faltando
}

// DataPorExtenso escreve o dia como o Intl pt-BR do NM ONE: "05 de outubro de 2026".
func DataPorExtenso(dia time.Time) string {
	return fmt.Sprintf("%02d de %s de %d", dia.Day(), meses[dia.Month()-1], dia.Year())
}
