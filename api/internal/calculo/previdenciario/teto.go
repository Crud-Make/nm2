package previdenciario

import "math/big"

// teto é o limite máximo do salário de benefício a partir de 1º de janeiro do ano (Lei 8.213/91, art. 41-A, §1º).
type teto struct {
	ano   int
	valor string
	fonte string
}

// tetos conferidos em 20/12/2026 nas fontes oficiais; ano fora da tabela não aplica teto e avisa (regra geral 6).
// 2012 a 2021: tabela histórica de contribuição do INSS
// (gov.br/inss/.../tabela-de-contribuicao-historico), cujo limite da última faixa é o teto da portaria do ano.
var tetos = []teto{
	{2012, "3916.20", "Portaria Interministerial MPS/MF 2/2012"},
	{2013, "4159.00", "Portaria Interministerial MPS/MF 15/2013"},
	{2014, "4390.24", "Portaria Interministerial MPS/MF 19/2014"},
	{2015, "4663.75", "Portaria Interministerial MPS/MF 13/2015"},
	{2016, "5189.82", "Portaria Interministerial MTPS/MF 1/2016"},
	{2017, "5531.31", "Portaria MF 8/2017"},
	{2018, "5645.80", "Portaria MF 15/2018"},
	{2019, "5839.45", "Portaria ME 9/2019"},
	{2020, "6101.06", "Tabela histórica de contribuição do INSS, jan./2020"},
	{2021, "6433.57", "Portaria SEPRT/ME 477/2021"},
	{2022, "7087.22", "Portaria Interministerial MTP/ME 12/2022, art. 2º"},
	{2023, "7507.49", "Portaria Interministerial MPS/MF 26/2023, art. 2º"},
	{2024, "7786.02", "Portaria Interministerial MPS/MF 2/2024"},
	{2025, "8157.41", "Portaria Interministerial MPS/MF 6/2025, art. 2º"},
	{2026, "8475.55", "Portaria Interministerial MPS/MF 13/2026, art. 2º"},
}

// tetoDoAno devolve o teto do ano, se conferido.
func tetoDoAno(ano int) (*big.Rat, bool) {
	for _, t := range tetos {
		if t.ano == ano {
			v, _ := new(big.Rat).SetString(t.valor)
			return v, true
		}
	}
	return nil, false
}
