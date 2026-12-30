package importada

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// palavras são os valores fixos de status, prioridade e tipo, com o acento que o banco não tem.
var palavras = map[string]string{"em_andamento": "em andamento", "concluida": "concluída", "media": "média", "ligacao": "ligação",
	"reuniao": "reunião", "audiencia": "audiência", "resposta_formulario": "resposta de formulário"}

const semLeitura = "valor que não sei ler"

// valorGravado lê o JSON da linha; da descrição rica sai só o texto. nil é o vazio.
func valorGravado(campo, bruto string) any {
	if campo == campoDescricaoRica && bruto != "" {
		return cmp.Or(textoDaDescricao([]byte(bruto)), semLeitura)
	}
	var v any
	if json.Unmarshal([]byte(bruto), &v) != nil {
		return nil
	}
	return v
}

// valor escreve o valor como a tela: o id pelo nome, a data no horário de Brasília, o dinheiro em reais.
func (n nomesDoHistorico) valor(c campoMudado, v any) string {
	switch v := v.(type) {
	case nil:
		return "vazio"
	case bool:
		if v {
			return "sim"
		}
		return "não"
	case float64:
		return numero(c, v)
	case string:
		return n.texto(c, v)
	case map[string]any:
		return n.objeto(c, v)
	}
	return semLeitura
}

// texto escreve o valor. O UUID digitado num campo de texto sai como está: só o campo que guarda id tem nome a pôr no lugar, e o
// nome pode ser o de tarefa que quem pede não vê.
func (n nomesDoHistorico) texto(c campoMudado, s string) string {
	var id pgtype.UUID
	if c.tipo == "statusId" && id.Scan(s) != nil {
		return s // a passagem importada traz o nome que o ClickUp deu quando a lista não tem mais o status
	}
	if removido := removidos[c.tipo]; removido != "" {
		return cmp.Or(n.nome(c, s), removido)
	}
	if em, err := time.Parse(time.RFC3339, s); err == nil {
		return em.In(tarefa.FusoSP).Format("02/01/2006 15:04")
	}
	if c.tipo == "status" || c.tipo == "prioridade" || c.tipo == "tipo" {
		return cmp.Or(palavras[s], s)
	}
	return s
}

// nome é o da opção do campo, da pessoa ou do resto; vazio é o id que não tem mais nome.
func (n nomesDoHistorico) nome(c campoMudado, s string) string {
	for _, o := range c.config.Opcoes {
		if o.ID == s {
			return o.Nome
		}
	}
	var id pgtype.UUID
	if id.Scan(s) != nil {
		return ""
	}
	return cmp.Or(n.pessoas[id], n.outros[id].Nome)
}

// objeto escreve o valor de mais de uma parte: a tarefa ligada, a data e o local do campo personalizado e o tempo lançado.
func (n nomesDoHistorico) objeto(c campoMudado, o map[string]any) string {
	parte := func(chave string) string { s, _ := o[chave].(string); return s }
	switch {
	case o["semAcesso"] == true:
		return "(sem acesso)"
	case parte("descricao") != "":
		return "“" + parte("descricao") + "”"
	case parte("endereco") != "":
		return parte("endereco")
	case parte("data") != "":
		quando := n.texto(c, parte("data"))
		if o["comHora"] != true {
			quando, _, _ = strings.Cut(quando, " ")
		}
		return quando
	case parte("usuarioId") != "":
		segundos, _ := o["duracaoSeg"].(float64)
		return fmt.Sprintf("%d min de %s", int(segundos)/60, cmp.Or(n.nome(c, parte("usuarioId")), pessoaRemovida))
	}
	return semLeitura
}

func numero(c campoMudado, v float64) string {
	s := strings.Replace(strconv.FormatFloat(v, 'f', -1, 64), ".", ",", 1)
	switch {
	case c.tipo == tarefa.TipoCampoMoeda:
		return dinheiro(int64(v), c.config.Moeda)
	case c.tipo == tarefa.TipoCampoProgresso:
		return s + "%"
	case strings.HasSuffix(c.tipo, "Min"):
		return s + " min"
	}
	return s
}

// dinheiro escreve os centavos gravados: 150050 é "R$ 1.500,50". A moeda que não é o real leva o código dela.
func dinheiro(centavos int64, moeda string) string {
	sinal, simbolo := "", "R$"
	if centavos < 0 {
		sinal = "-"
	}
	if moeda != "" && moeda != "BRL" {
		simbolo = moeda
	}
	c := int64(math.Abs(float64(centavos)))
	inteiro := strconv.FormatInt(c/100, 10)
	for i := len(inteiro) - 3; i > 0; i -= 3 {
		inteiro = inteiro[:i] + "." + inteiro[i:]
	}
	return fmt.Sprintf("%s%s %s,%02d", sinal, simbolo, inteiro, c%100)
}
