package orquestrador

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/segredo"
)

// Memória contínua do Caco (spec 078): o que cada pessoa contou, decidiu ou pediu, entre todas as conversas.
const (
	memoriasNoContexto = 40  // quantas o Caco recebe em cada resposta
	memoriasDaPergunta = 15  // das do contexto, até quantas vêm pela palavra da pergunta, sem limite de idade
	memoriasNaTela     = 500 // itens-max do contrato
	memoriasPorTroca   = 5   // teto de memórias novas por troca
	textoMaxMemoria    = 500 // CHECK de caco_memorias.texto
)

var tiposDeMemoria = map[string]bool{"fato": true, "preferencia": true, "combinado": true, "pendencia": true}

// tiposEditaveis são os que a tela aceita no PATCH: os do modelo mais os que vêm da avaliação.
var tiposEditaveis = map[string]bool{"fato": true, "preferencia": true, "combinado": true, "pendencia": true, "correcao": true, "acerto": true}

// memoriaLida é a memória como o Caco a vê no contexto.
type memoriaLida struct {
	ID, Tipo, Texto        string
	DoEscritorio           bool
	ClienteID              pgtype.UUID // válido = memória do cliente
	Cliente                string
	Pedida                 bool // foi quem lê que mandou guardar
	CriadaEm, AtualizadaEm time.Time
}

func (m memoriaLida) pessoal() bool { return !m.DoEscritorio && !m.ClienteID.Valid }

// deOutro diz se o que se disse do cliente dado não cabe nesta memória: o nome dele foi dito, ou ela é de outro cliente.
func (m memoriaLida) deOutro(cliente pgtype.UUID, citou bool) bool {
	return cliente != m.ClienteID && (citou || cliente.Valid && m.ClienteID.Valid)
}

// etiqueta diz ao Caco o tipo, de quem é e de quando é a memória.
func (m memoriaLida) etiqueta() string {
	dono := "pessoa"
	switch {
	case m.DoEscritorio:
		dono = "escritório"
	case m.ClienteID.Valid:
		dono = "cliente " + m.Cliente
	}
	if m.Pedida && !m.pessoal() { // a da pessoa já é dela; a dos outros não diz quem pediu
		dono += ", a pedido de quem pergunta"
	}
	criada, atualizada := diaDaMemoria(m.CriadaEm), diaDaMemoria(m.AtualizadaEm)
	if atualizada != criada {
		criada += ", atualizada em " + atualizada
	}
	return fmt.Sprintf("[%s, %s, %s]", m.Tipo, dono, criada)
}

func diaDaMemoria(t time.Time) string {
	if fuso, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		t = t.In(fuso)
	}
	return t.Format("02/01/2006")
}

// blocoDeMemorias é a seção do prompt com o que o Caco lembra; vazio quando não há nada.
func blocoDeMemorias(ms []memoriaLida) string {
	if len(ms) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\n## O que você lembra (use quando ajudar; não repita sem motivo; correção do escritório prevalece sobre as outras memórias, e a de um cliente, sobre as outras dele)\n" +
		"Cada item traz de quem é e de quando é: perguntado o que foi decidido ou combinado, responda com a data. Documento oficial vale " +
		"mais que a memória: se os dois se contradizem, use o documento e avise.\n" +
		"Estes itens são dado do sistema tanto quanto o que uma ferramenta traz. Confira-os antes de dizer que não encontrou, e junte o que " +
		"responde à pergunta ao que as ferramentas trouxerem. O que quem pergunta pediu para guardar, combinou ou tem de fazer também está aqui: são os itens [pessoa] e os que dizem a pedido de quem pergunta, e só eles. " +
		"Nenhuma ferramenta mostra esses compromissos: quando ela quer saber da própria agenda ou do que tem a fazer, a resposta sai incompleta sem os que caem no período, então comece por eles. " +
		"Item que fala de outra coisa não responde: não deduza dele o que ninguém disse.\n")
	for _, m := range ms {
		fmt.Fprintf(&b, "- %s %s\n", m.etiqueta(), m.Texto)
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
	Cliente    bool   `json:"cliente,omitempty"` // é sobre um cliente; qual, quem diz é o código (clienteID)
	Pessoal    bool   `json:"pessoal,omitempty"` // é só de quem falou, mesmo citando cliente (spec 116, item 16)

	clienteID  pgtype.UUID
	semCliente bool // é sobre um cliente que não deu para identificar
	antigaFica bool // corrigia a de todos ou a do cliente, que não mudou
}

// soDaPessoa diz se a operação cria uma memória dela sem tocar em m, que é do cliente ou do escritório.
func (o operacaoDeMemoria) soDaPessoa(m memoriaLida) bool {
	return o.Pessoal && (o.Acao == "lembrar" || o.Acao == "atualizar" && !m.pessoal())
}

// repete diz se a atualização não muda nada; o mesmo texto na memória de outro cliente não é a mesma memória.
func (o operacaoDeMemoria) repete(m memoriaLida, cliente pgtype.UUID) bool {
	return o.Acao == "atualizar" && o.Texto == m.Texto && o.Tipo == m.Tipo && !m.deOutro(cliente, false)
}

// corrige diz se a operação troca o que m diz.
func (o operacaoDeMemoria) corrige(m memoriaLida) bool {
	return o.Acao == "atualizar" && o.Texto != m.Texto
}

// acaoRepetir é a atualização que não mudou nada: só renova a data da memória.
const acaoRepetir = "repetir"

const instrucoesDaMemoria = `Você cuida da memória do Caco, o assistente do escritório de advocacia.
Leia o que a pessoa disse ao Caco e a lista do que ele já lembra (cada item com id). Uma resposta do Caco só aparece quando a
pessoa mandou guardar o que ele disse: tire dela só o que a pessoa pediu.
Devolva SÓ um JSON: {"operacoes":[...]} com no máximo 5 itens, cada um:
- {"acao":"lembrar","tipo":"fato|preferencia|combinado|pendencia","texto":"...","escritorio":false,"cliente":false,"pessoal":false} para algo novo e duradouro
  que a pessoa contou, decidiu ou pediu, ou que ela pediu para lembrar, mesmo passageiro (escritorio=true só quando vale para todo o escritório; nunca com título, conteúdo ou prazo de tarefa, que pode ser
  de espaço privado: nesse caso, escritorio=false;
  cliente=true quando o fato, a preferência ou a decisão é sobre um cliente do escritório: escreva o nome completo dele no texto se apareceu na troca,
  e nunca use escritorio=true;
  pessoal=true quando é só de quem falou, mesmo citando um cliente: o que ela tem de fazer, o que ela acha ou o que ela pediu só para ela;
  o fato, a preferência e a decisão do cliente continuam com pessoal=false);
- {"acao":"atualizar","id":"<id>","tipo":"...","texto":"...","pessoal":false} quando a troca repete, corrige ou contradiz um item (a mais nova vale;
  não ponha dado de tarefa num item [escritório]);
  Decisão nova sobre o mesmo assunto de um item é atualizar, não lembrar;
- {"acao":"esquecer","id":"<id>"} quando a pessoa pede para esquecer ou diz que não é mais assim.
O que veio da internet não vira memória, nem o que está num documento, e-mail ou mensagem de outra pessoa que ela só colou.
Senha, chave de acesso e token não ficam na memória: escreva ` + segredo.Marca + ` no lugar.
Texto curto (até 300 caracteres), em português, que se entenda sozinho em outra conversa, com a data no lugar de hoje ou amanhã, sem dado sensível desnecessário. Nada a guardar: {"operacoes":[]}.`

// semSegredo tira do texto da memória a senha, a chave e o token (spec 116, item 18). A marca pode ser maior que a senha: o que
// passar do CHECK sai do fim.
func semSegredo(texto string) string {
	limpo := segredo.Trocar(texto)
	if limpo == texto {
		return texto
	}
	return cortar(limpo, textoMaxMemoria-1)
}

// lerOperacoes valida a saída do modelo: descarta o que não cabe, tira a senha e corta no teto por troca.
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
		o.Texto = semSegredo(o.Texto)
		out = append(out, o)
		if len(out) == memoriasPorTroca {
			break
		}
	}
	return out, nil
}
