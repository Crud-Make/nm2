package painel

import (
	"fmt"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// instrucoesDoDia segue as linhas do resumo do NM ONE (PainelJuridico.tsx:240-263), escritas pela IA.
const instrucoesDoDia = `Você escreve o "Resumo Inteligente do Dia" de um escritório de advocacia para a pessoa que abriu o painel.
Use só os números e itens dados; não invente nada. Português do Brasil, tom direto, segunda pessoa.
Markdown curto: no máximo 5 tópicos de uma linha, o mais urgente primeiro (tarefa com prazo fatal, audiência de hoje).
Prazo aqui é sempre de tarefa: escreva "tarefa com prazo fatal", nunca prazo de processo.
Sem saudação, sem título, sem conclusão. Se não houver nada, diga em uma linha que o dia está tranquilo.`

// pedidoDoDia monta o pedido com os dados do dia; vai só o título da tarefa e da audiência, nada de cliente.
func pedidoDoDia(p Juridico, it ItensDoDia) ia.Pedido {
	var b strings.Builder
	fmt.Fprintf(&b, "Audiências hoje: %d\n", it.Audiencias)
	for _, a := range p.AudienciasHoje {
		fmt.Fprintf(&b, "- %s às %s\n", a.Titulo, a.Inicio)
	}
	fmt.Fprintf(&b, "Tarefas pendentes: %d; tarefas com prazo fatal (vencidas ou que vencem em até 48 h): %d\n", it.Tarefas, it.Prazos)
	for i, t := range p.MinhasPendentes {
		if i == 10 {
			break
		}
		fmt.Fprintf(&b, "- %s\n", t.Titulo)
	}
	fmt.Fprintf(&b, "Movimentações a conferir: %d\nConversas aguardando atendente: %d\nAvisos abertos: %d\n",
		it.Movimentacoes, it.ConversasAguardando, p.AvisosAbertos)
	if p.ProcessosParados != nil {
		fmt.Fprintf(&b, "Processos parados há 30+ dias: %d\n", p.ProcessosParados.Total)
	}
	return ia.Pedido{Modelo: ia.ModeloRapido, Estavel: instrucoesDoDia, MaxTokens: maxTokensDia,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: b.String()}}}
}
