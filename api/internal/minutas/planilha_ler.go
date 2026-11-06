package minutas

import (
	"bytes"
	"fmt"
	"strings"
)

// Limites da planilha da mala direta (decisão 024).
const (
	maxBytesPlanilha   = 2 << 20
	maxZipPlanilha     = 50 << 20
	maxPartePlanilha   = 20 << 20
	maxLinhasPlanilha  = 200
	maxColunasPlanilha = 50
	maxCelulaPlanilha  = 500
	maxNomeColunaPlan  = 80
)

// planilhaLida é o que fica guardado em arquivos_minuta.planilha: o cabeçalho e as linhas, já do tamanho dele.
type planilhaLida struct {
	Colunas []string   `json:"colunas"`
	Linhas  [][]string `json:"linhas"`
}

// planilhaInvalida é o motivo do 422, na frase que a tela mostra.
type planilhaInvalida string

func (p planilhaInvalida) Error() string { return string(p) }

// Motivos fixos da planilha recusada.
const (
	errPlanilhaTipo         planilhaInvalida = "A planilha precisa ser CSV ou XLSX (no Excel: Salvar como → CSV UTF-8 ou Pasta de Trabalho do Excel)."
	errPlanilhaNaoAbre      planilhaInvalida = "A planilha não abre: o arquivo está corrompido."
	errPlanilhaZipGrande    planilhaInvalida = "A planilha fica grande demais depois de aberta."
	errPlanilhaSemCabecalho planilhaInvalida = "A planilha não tem cabeçalho: a primeira linha precisa ter os nomes das colunas."
	errPlanilhaSemLinhas    planilhaInvalida = "A planilha não tem nenhuma linha depois do cabeçalho."
	errPlanilhaLinhas       planilhaInvalida = "A planilha tem mais de 200 linhas; divida em partes."
	errPlanilhaColunas      planilhaInvalida = "A planilha tem mais de 50 colunas."
)

// tiraAcentoColuna deixa o nome da coluna e o do campo comparáveis sem acento.
var tiraAcentoColuna = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ç", "c", "ñ", "n",
)

// chaveColuna compara coluna e campo sem maiúscula, acento nem espaço repetido.
func chaveColuna(nome string) string {
	return tiraAcentoColuna.Replace(strings.Join(strings.Fields(strings.ToLower(nome)), " "))
}

// lerPlanilha decide pelo conteúdo: zip é XLSX, o resto tenta CSV.
func lerPlanilha(b []byte) (planilhaLida, error) {
	var (
		linhas [][]string
		err    error
	)
	if bytes.HasPrefix(b, []byte("PK\x03\x04")) {
		linhas, err = lerXLSX(b)
	} else {
		linhas, err = lerCSV(b)
	}
	if err != nil {
		return planilhaLida{}, err
	}
	return montarPlanilha(linhas)
}

// montarPlanilha confere o cabeçalho e ajusta cada linha à largura dele; as linhas chegam sem as vazias.
func montarPlanilha(linhas [][]string) (planilhaLida, error) {
	if len(linhas) == 0 {
		return planilhaLida{}, errPlanilhaSemCabecalho
	}
	colunas, err := cabecalho(linhas[0])
	if err != nil {
		return planilhaLida{}, err
	}
	p := planilhaLida{Colunas: colunas, Linhas: [][]string{}}
	for _, l := range linhas[1:] {
		saida := make([]string, len(colunas))
		vazia := true
		for i := range saida {
			if i < len(l) {
				saida[i] = cortarRunas(strings.TrimSpace(l[i]), maxCelulaPlanilha)
			}
			vazia = vazia && saida[i] == ""
		}
		if !vazia {
			p.Linhas = append(p.Linhas, saida)
		}
	}
	switch {
	case len(p.Linhas) == 0:
		return planilhaLida{}, errPlanilhaSemLinhas
	case len(p.Linhas) > maxLinhasPlanilha:
		return planilhaLida{}, errPlanilhaLinhas
	}
	return p, nil
}

// cabecalho tira os espaços e as colunas vazias do fim; nome vazio no meio ou repetido é recusado.
func cabecalho(linha []string) ([]string, error) {
	nomes := make([]string, len(linha))
	for i, n := range linha {
		nomes[i] = cortarRunas(strings.TrimSpace(n), maxNomeColunaPlan)
	}
	for len(nomes) > 0 && nomes[len(nomes)-1] == "" {
		nomes = nomes[:len(nomes)-1]
	}
	if len(nomes) == 0 {
		return nil, errPlanilhaSemCabecalho
	}
	if len(nomes) > maxColunasPlanilha {
		return nil, errPlanilhaColunas
	}
	vistos := make(map[string]bool, len(nomes))
	for i, n := range nomes {
		if n == "" {
			return nil, planilhaInvalida(fmt.Sprintf("A coluna %d do cabeçalho está sem nome.", i+1))
		}
		if vistos[chaveColuna(n)] {
			return nil, planilhaInvalida(fmt.Sprintf("A coluna %q aparece mais de uma vez no cabeçalho.", n))
		}
		vistos[chaveColuna(n)] = true
	}
	return nomes, nil
}

// linhaVazia: nenhuma célula com texto além de espaço.
func linhaVazia(l []string) bool {
	for _, c := range l {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

// conferirLargura: célula com texto depois da 50ª coluna é planilha larga demais.
func conferirLargura(l []string) error {
	if len(l) > maxColunasPlanilha && !linhaVazia(l[maxColunasPlanilha:]) {
		return errPlanilhaColunas
	}
	return nil
}

// cabeLinhas diz se ainda vale ler mais linhas: o cabeçalho e uma além do teto bastam para recusar.
func cabeLinhas(n int) bool { return n <= maxLinhasPlanilha+1 }
