package bi

import (
	"encoding/json"
	"slices"
	"strings"
)

// tiposDeFato é a lista fechada do CHECK de fatos_conversa (0088); tipo fora dela é descartado.
var tiposDeFato = []string{
	"assunto_procurado", "pagamento_prometido", "pagamento_informado", "comprovante", "documento_recebido",
	"proposta_aceita", "proposta_recusada", "reuniao_pedida", "duvida_andamento", "reclamacao",
}

// instrucaoFatos é escrita a partir da intenção do item 12 da spec 039 (ia-ler-conversas:12-41), não copiada.
const instrucaoFatos = `Você lê mensagens que clientes mandaram a um escritório de advocacia previdenciária pelo WhatsApp ou Instagram
e anota só o que aconteceu de verdade. Dados pessoais chegam trocados por marcadores como [NOME] ou [CPF]; não tente adivinhar.

Você recebe mensagens numeradas. Responda só com um objeto JSON, sem nada antes ou depois:
{"fatos": [{"n": 0, "tipo": "...", "resumo": "uma frase curta, como um colega anotaria", "dados": {}, "confianca": "alta|media|baixa"}]}

Tipos (nenhum outro):
- assunto_procurado: a pessoa diz o que veio buscar. dados: {"assunto": "..."}
- pagamento_prometido: diz que vai pagar. dados: {"quando": "..."} se disser.
- pagamento_informado: diz que já pagou, sem mandar comprovante.
- comprovante: a mensagem é um comprovante de pagamento. dados: {"valor": 0, "data": "AAAA-MM-DD"} só se estiver escrito.
- documento_recebido: mandou documento pessoal ou laudo. dados: {"documentos": ["..."]}
- proposta_aceita, proposta_recusada: resposta clara a uma proposta ou contrato.
- reuniao_pedida: pediu ou aceitou marcar atendimento.
- duvida_andamento: perguntou como está o processo ou o benefício.
- reclamacao: reclamou de demora, de falta de retorno ou do serviço.

Regras:
- Mensagem sem fato não entra. Lista vazia é resposta certa e comum ("ok", "bom dia").
- Não deduza valor, data ou documento que não esteja escrito.
- confianca: alta = escrito com todas as letras; media = claro pelo contexto; baixa = suposição, e então prefira não anotar.
- Uma mensagem dá no máximo um fato de cada tipo.
- Não dê opinião jurídica nem sugira conduta: só anote o que aconteceu.`

// fatoLido é um fato como o modelo devolve; n é o número da mensagem no lote.
type fatoLido struct {
	N         int             `json:"n"`
	Tipo      string          `json:"tipo"`
	Resumo    string          `json:"resumo"`
	Dados     json.RawMessage `json:"dados"`
	Confianca string          `json:"confianca"`
}

// lerFatos tira os fatos válidos do texto do modelo; ok falso é resposta fora do formato.
func lerFatos(texto string, tamanhoDoLote int) ([]fatoLido, bool) {
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 || fim < ini {
		return nil, false
	}
	var r struct {
		Fatos []fatoLido `json:"fatos"`
	}
	if json.Unmarshal([]byte(texto[ini:fim+1]), &r) != nil {
		return nil, false
	}
	validos := make([]fatoLido, 0, len(r.Fatos))
	for _, f := range r.Fatos {
		if f, ok := normalizar(f, tamanhoDoLote); ok {
			validos = append(validos, f)
		}
	}
	return validos, true
}

func normalizar(f fatoLido, tamanhoDoLote int) (fatoLido, bool) {
	f.Resumo = strings.TrimSpace(f.Resumo)
	if f.N < 0 || f.N >= tamanhoDoLote || !slices.Contains(tiposDeFato, f.Tipo) || f.Resumo == "" {
		return f, false
	}
	if r := []rune(f.Resumo); len(r) > 300 {
		f.Resumo = string(r[:300])
	}
	if !slices.Contains([]string{"alta", "media", "baixa"}, f.Confianca) {
		f.Confianca = "media"
	}
	var obj map[string]any
	if json.Unmarshal(f.Dados, &obj) != nil || obj == nil {
		f.Dados = json.RawMessage(`{}`)
	}
	return f, true
}
