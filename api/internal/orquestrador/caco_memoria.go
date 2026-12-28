package orquestrador

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Memória contínua do Caco (spec 078): o que cada pessoa contou, decidiu ou pediu, entre todas as conversas.
const (
	memoriasNoContexto = 40  // quantas o Caco recebe em cada resposta
	memoriasNaTela     = 500 // itens-max do contrato
	memoriasPorTroca   = 5   // teto de memórias novas por troca
	textoMaxMemoria    = 500 // CHECK de caco_memorias.texto
)

var tiposDeMemoria = map[string]bool{"fato": true, "preferencia": true, "combinado": true, "pendencia": true}

// tiposEditaveis são os que a tela aceita no PATCH: os do modelo mais os que vêm da avaliação.
var tiposEditaveis = map[string]bool{"fato": true, "preferencia": true, "combinado": true, "pendencia": true, "correcao": true, "acerto": true}

// memoriaLida é a memória como o Caco a vê no contexto.
type memoriaLida struct {
	ID, Tipo, Texto string
	DoEscritorio    bool
}

// blocoDeMemorias é a seção do prompt com o que o Caco lembra; vazio quando não há nada.
func blocoDeMemorias(ms []memoriaLida) string {
	if len(ms) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\n## O que você lembra (use quando ajudar; não repita sem motivo; correção do escritório prevalece sobre outras fontes)\n")
	for _, m := range ms {
		dono := "pessoa"
		if m.DoEscritorio {
			dono = "escritório"
		}
		fmt.Fprintf(&b, "- [%s, %s] %s\n", m.Tipo, dono, m.Texto)
	}
	return b.String()
}

// operacaoDeMemoria é uma linha da saída do modelo rápido: lembrar (nova), atualizar (id) ou esquecer (id).
type operacaoDeMemoria struct {
	Acao       string `json:"acao"`
	ID         string `json:"id,omitempty"`
	Tipo       string `json:"tipo,omitempty"`
	Texto      string `json:"texto,omitempty"`
	Escritorio bool   `json:"escritorio,omitempty"`
}

const instrucoesDaMemoria = `Você cuida da memória do Caco, o assistente do escritório de advocacia.
Leia a última troca entre a pessoa e o Caco e a lista do que o Caco já lembra (cada item com id).
Devolva SÓ um JSON: {"operacoes":[...]} com no máximo 5 itens, cada um:
- {"acao":"lembrar","tipo":"fato|preferencia|combinado|pendencia","texto":"...","escritorio":false} para algo novo e duradouro
  que a pessoa contou, decidiu ou pediu (escritorio=true só quando vale para todo o escritório; nunca com título, conteúdo ou prazo de tarefa, que pode ser
  de espaço privado: nesse caso, escritorio=false);
- {"acao":"atualizar","id":"<id>","tipo":"...","texto":"..."} quando a troca repete, corrige ou contradiz um item (a mais nova vale;
  não ponha dado de tarefa num item [escritório]);
- {"acao":"esquecer","id":"<id>"} quando a pessoa pede para esquecer ou diz que não é mais assim.
Texto curto (até 300 caracteres), em português, sem dado sensível desnecessário. Nada a guardar: {"operacoes":[]}.`

// lerOperacoes valida a saída do modelo: descarta o que não cabe e corta no teto por troca.
func lerOperacoes(saida string) ([]operacaoDeMemoria, error) {
	ini, fim := strings.Index(saida, "{"), strings.LastIndex(saida, "}")
	if ini < 0 || fim < ini {
		return nil, fmt.Errorf("saída da memória sem JSON")
	}
	var r struct {
		Operacoes []operacaoDeMemoria `json:"operacoes"`
	}
	if err := json.Unmarshal([]byte(saida[ini:fim+1]), &r); err != nil {
		return nil, fmt.Errorf("ler saída da memória: %w", err)
	}
	var out []operacaoDeMemoria
	for _, o := range r.Operacoes {
		o.Texto = strings.TrimSpace(o.Texto)
		ok := false
		switch o.Acao {
		case "lembrar":
			ok = tiposDeMemoria[o.Tipo] && o.Texto != ""
		case "atualizar":
			ok = o.ID != "" && tiposDeMemoria[o.Tipo] && o.Texto != ""
		case "esquecer":
			ok = o.ID != ""
		}
		if !ok || utf8.RuneCountInString(o.Texto) > textoMaxMemoria {
			continue
		}
		out = append(out, o)
		if len(out) == memoriasPorTroca {
			break
		}
	}
	return out, nil
}
