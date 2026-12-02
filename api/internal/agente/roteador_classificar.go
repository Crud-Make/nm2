package agente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Roteador (spec 029, cenários 9 a 14): um modelo rápido escolhe o agente criado da conversa.
const (
	confiancaMinima     = 0.6  // abaixo, o Atendimento geral responde e tenta de novo na próxima mensagem (cenário 11)
	tetoDoRoteador      = 1024 // o Haiku 5.5 raciocina antes do JSON e o raciocínio conta no teto
	maxCaracteresRajada = 2000
)

const instrucoesDoRoteador = `Você encaminha a mensagem do cliente de um escritório de advocacia para o agente certo.
Cada agente tem um código, um nome, do que trata e exemplos de mensagens que são dele.
Responda só com JSON, sem texto em volta: {"agente": "<código ou vazio>", "confianca": <0 a 1>}.
Use o código exato de um agente da lista; se nenhum serve, agente vazio e confiança 0.`

// Elegivel é um agente criado, ligado e publicado que pode receber a conversa.
type Elegivel struct {
	ID       pgtype.UUID
	Nome     string
	Assunto  string
	Exemplos []string
}

// Escolha é o que o roteador decidiu: Agente nil é nenhum (o Atendimento geral responde).
type Escolha struct {
	Agente    *Elegivel
	Confianca float64
}

// gruda diz se a escolha passa a valer para a conversa.
func (e Escolha) gruda() bool { return e.Agente != nil && e.Confianca >= confiancaMinima }

// classificarAgente pergunta ao modelo rápido; código inventado vale nenhum (cenário 10). O uso volta mesmo na falha.
func classificarAgente(ctx context.Context, m ia.Modelo, rajada []string, elegiveis []Elegivel) (Escolha, ia.Uso, error) {
	ctx, cancelar := context.WithTimeout(ctx, ia.PrazoChamada)
	defer cancelar()
	resp, err := m.Conversar(ctx, ia.Pedido{
		Modelo:    ia.ModeloRapido,
		Estavel:   instrucoesDoRoteador,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: pedidoDoRoteador(rajada, elegiveis)}},
		MaxTokens: tetoDoRoteador, Esforco: ia.EsforcoBaixo,
	})
	if err != nil {
		return Escolha{}, resp.Uso, fmt.Errorf("roteador: classificar: %w", err)
	}
	var saida struct {
		Agente    string  `json:"agente"`
		Confianca float64 `json:"confianca"`
	}
	ini, fim := strings.Index(resp.Texto, "{"), strings.LastIndex(resp.Texto, "}")
	if ini < 0 || fim < ini {
		return Escolha{}, resp.Uso, errors.New("roteador: resposta sem objeto JSON")
	}
	if err := json.Unmarshal([]byte(resp.Texto[ini:fim+1]), &saida); err != nil {
		return Escolha{}, resp.Uso, fmt.Errorf("roteador: ler resposta: %w", err)
	}
	n, err := strconv.Atoi(strings.TrimPrefix(saida.Agente, "A"))
	if err != nil || n < 1 || n > len(elegiveis) {
		return Escolha{}, resp.Uso, nil
	}
	return Escolha{Agente: &elegiveis[n-1], Confianca: min(max(saida.Confianca, 0), 1)}, resp.Uso, nil
}

// pedidoDoRoteador lista os agentes por código curto (A1, A2...) e a rajada do cliente, cortada no fim.
func pedidoDoRoteador(rajada []string, elegiveis []Elegivel) string {
	var b strings.Builder
	b.WriteString("Agentes:\n")
	for i, a := range elegiveis {
		fmt.Fprintf(&b, "\nA%d — %s\nTrata de: %s\nExemplos:\n", i+1, a.Nome, a.Assunto)
		for _, ex := range a.Exemplos {
			fmt.Fprintf(&b, "- %s\n", ex)
		}
	}
	b.WriteString("\nMensagem do cliente:\n")
	b.WriteString(cortar(strings.Join(rajada, "\n"), maxCaracteresRajada))
	return b.String()
}
