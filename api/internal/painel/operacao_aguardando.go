package painel

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa"
)

func (l *leituraDaOperacao) verAguardando(ctx context.Context) {
	var itens []ItemOperacao
	posicao := map[pgtype.UUID]int{}
	somar := func(parte, motivo string, ler func(context.Context) ([]conversa.Espera, error)) {
		l.tentar(ctx, parte, func(ctx context.Context) error {
			es, err := ler(ctx)
			for _, e := range es {
				i, ok := posicao[e.ConversaID]
				if !ok {
					i = len(itens)
					posicao[e.ConversaID] = i
					itens = append(itens, itemDaEspera(e))
				}
				it := &itens[i]
				it.Motivos, it.tipos = append(it.Motivos, motivo), append(it.tipos, motivo)
				if !e.Quando.After(it.ordem) { // vale a espera mais antiga
					it.ordem, it.Quando, it.Tempo = e.Quando, e.Quando.In(fusoSP).Format(formatoHora), haQuanto(l.agora, e.Quando)
				}
			}
			return err
		})
	}
	t := l.quem.TenantID
	somar(leituraFila, "passada para a equipe e ninguém assumiu",
		func(ctx context.Context) ([]conversa.Espera, error) { return conversa.FilaInteira(ctx, l.Banco, t) })
	somar(leituraSemResposta, "a última mensagem é do cliente e ninguém respondeu",
		func(ctx context.Context) ([]conversa.Espera, error) {
			return conversa.SemRespostaInteira(ctx, l.Banco, t)
		})
	somar(leituraConsultas, "consulta esperando resposta da equipe",
		func(ctx context.Context) ([]conversa.Espera, error) { return l.Consultas(ctx, t) })
	l.juntar("clientes aguardando atendimento",
		"fila da caixa, filtro Esperando da caixa e consultas abertas com a equipe, sem as arquivadas nas duas primeiras; cada conversa aparece uma vez",
		itens, maxItensOperacao, leituraFila, leituraSemResposta, leituraConsultas)
}

// itemDaEspera é a linha da conversa, sem o texto da mensagem do cliente.
func itemDaEspera(e conversa.Espera) ItemOperacao {
	nome := e.Contato
	if nome == "" {
		nome = "Contato sem nome"
	}
	return ItemOperacao{Nome: nome, Link: "/caixa?aba=todas&conversa=" + e.ConversaID.String(), ordem: e.Quando,
		donos: []pgtype.UUID{e.Responsavel}}
}

// haQuanto diz o tempo passado em minutos, horas (até 48) ou dias.
func haQuanto(agora, desde time.Time) string {
	switch d := agora.Sub(desde); {
	case d < time.Hour:
		return fmt.Sprintf("há %d min", max(int(d.Minutes()), 0))
	case d < 48*time.Hour:
		return fmt.Sprintf("há %d h", int(d.Hours()))
	default:
		return fmt.Sprintf("há %d dias", int(d.Hours()/24))
	}
}
