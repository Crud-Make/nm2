package calculo

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// instrucaoLeitura segue a intenção do NM ONE (C3, C4: supabase/functions/ia-ler-documento-inss/index.ts:30-75).
const instrucaoLeitura = `Você lê documentos do INSS de um escritório de advocacia previdenciária e extrai os dados
para uma planilha de cálculo de atrasados (carta de concessão, comunicado de decisão, comprovante de requerimento,
extrato do processo administrativo, CNIS ou HISCRE).

Regras que não podem ser quebradas:
1. Nunca invente. Dado que não está escrito no documento volta null.
2. Não calcule nem deduza: não tire a RMI de outro valor, não estime data. Copie o que está escrito.
3. Valor em reais é número puro com ponto decimal (1320.45), sem "R$" nem ponto de milhar.
4. Data sempre AAAA-MM-DD.
5. Em "trechos", copie a frase exata de onde saiu a DER, a RMI e a espécie.
6. Documento que não é do INSS ou sem nada aproveitável: "reconhecido": false e o porquê em "observacao".
A DER é a data de entrada do requerimento; não é a data de emissão do documento nem a da decisão.

Responda só com este JSON:
{"reconhecido":true,"tipo_do_documento":"carta de concessão | comunicado de decisão | comprovante de requerimento | extrato do processo | CNIS | outro",
"nome":null,"cpf":null,"nb":null,"especie":null,"der":null,"dib":null,"rmi":null,"data_da_decisao":null,
"resultado":"concedido | indeferido | em análise | não informado","motivo_do_indeferimento":null,"protocolo":null,
"trechos":{"der":null,"rmi":null,"especie":null},"observacao":null}`

// Trechos são as frases exatas de onde a IA tirou cada dado principal (C3).
type Trechos struct {
	Der     *string `json:"der"`
	Rmi     *string `json:"rmi"`
	Especie *string `json:"especie"`
}

// Proposta é o que a IA leu; volta à pessoa para confirmar campo a campo (C7), nunca é gravada.
type Proposta struct {
	Reconhecido           bool    `json:"reconhecido"`
	TipoDoDocumento       *string `json:"tipoDoDocumento"`
	Nome                  *string `json:"nome"`
	Cpf                   *string `json:"cpf"`
	Nb                    *string `json:"nb"`
	Especie               *string `json:"especie"`
	Der                   *string `json:"der"`
	Dib                   *string `json:"dib"`
	RmiCentavos           *int64  `json:"rmiCentavos"`
	DataDaDecisao         *string `json:"dataDaDecisao"`
	Resultado             *string `json:"resultado"`
	MotivoDoIndeferimento *string `json:"motivoDoIndeferimento"`
	Protocolo             *string `json:"protocolo"`
	Trechos               Trechos `json:"trechos"`
	Observacao            *string `json:"observacao"`
}

// lida é o JSON do modelo, em snake_case como pedido na instrução; a RMI pode vir número ou texto.
type lida struct {
	Reconhecido           bool            `json:"reconhecido"`
	TipoDoDocumento       *string         `json:"tipo_do_documento"`
	Nome                  *string         `json:"nome"`
	Cpf                   *string         `json:"cpf"`
	Nb                    *string         `json:"nb"`
	Especie               *string         `json:"especie"`
	Der                   *string         `json:"der"`
	Dib                   *string         `json:"dib"`
	Rmi                   json.RawMessage `json:"rmi"`
	DataDaDecisao         *string         `json:"data_da_decisao"`
	Resultado             *string         `json:"resultado"`
	MotivoDoIndeferimento *string         `json:"motivo_do_indeferimento"`
	Protocolo             *string         `json:"protocolo"`
	Trechos               Trechos         `json:"trechos"`
	Observacao            *string         `json:"observacao"`
}

var errFormatoDaLeitura = errors.New("calculo: a IA respondeu fora do formato")

func pedidoDeLeitura(d Documento) ia.Pedido {
	return ia.Pedido{
		Modelo: ia.ModeloConversa, Estavel: instrucaoLeitura, MaxTokens: 1500,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "Leia este documento do INSS e extraia os dados.",
			Imagens: []ia.Imagem{{Tipo: d.Tipo, Dados: d.Dados}}}},
	}
}

// lerProposta tira o JSON da resposta e aplica a higiene do C5.
func lerProposta(texto string) (Proposta, error) {
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 || fim < ini {
		return Proposta{}, errFormatoDaLeitura
	}
	var l lida
	if err := json.Unmarshal([]byte(texto[ini:fim+1]), &l); err != nil {
		return Proposta{}, fmt.Errorf("%w: %w", errFormatoDaLeitura, err)
	}
	return Proposta{
		Reconhecido: l.Reconhecido, TipoDoDocumento: l.TipoDoDocumento, Nome: l.Nome, Cpf: soDigitos(l.Cpf), Nb: l.Nb,
		Especie: l.Especie, Der: l.Der, Dib: l.Dib, RmiCentavos: rmiEmCentavos(l.Rmi), DataDaDecisao: l.DataDaDecisao,
		Resultado: l.Resultado, MotivoDoIndeferimento: l.MotivoDoIndeferimento, Protocolo: l.Protocolo,
		Trechos: l.Trechos, Observacao: l.Observacao,
	}, nil
}

// rmiEmCentavos: número ou texto ("R$ 1.320,45"); zero, negativo ou ilegível vira nulo (C5).
func rmiEmCentavos(bruto json.RawMessage) *int64 {
	var n float64
	if err := json.Unmarshal(bruto, &n); err != nil {
		var s string
		if json.Unmarshal(bruto, &s) != nil {
			return nil
		}
		limpo := strings.Map(func(r rune) rune {
			if unicode.IsDigit(r) || r == ',' || r == '.' || r == '-' {
				return r
			}
			return -1
		}, s)
		limpo = strings.ReplaceAll(strings.ReplaceAll(limpo, ".", ""), ",", ".")
		if n, err = strconv.ParseFloat(limpo, 64); err != nil {
			return nil
		}
	}
	if math.IsNaN(n) || math.IsInf(n, 0) || n <= 0 {
		return nil
	}
	c := int64(math.Round(n * 100))
	return &c
}

// soDigitos deixa o CPF só com números; sem nenhum, nulo (C5).
func soDigitos(s *string) *string {
	if s == nil {
		return nil
	}
	d := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, *s)
	if d == "" {
		return nil
	}
	return &d
}
