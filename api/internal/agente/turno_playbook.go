package agente

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/funil"
)

// lerPlaybook põe no turno o playbook da etapa do funil em que o contato está; sem etapa ou sem playbook, nada.
func (t *Turno) lerPlaybook(ctx context.Context, e *execucao) error {
	perda, perdido, err := perdaDa(ctx, t.Pool, e.tenant, e.conv)
	if err != nil {
		return err
	}
	if perdido {
		e.playbook = blocoDaPerda(perda)
	}
	p, err := funil.PlaybookDoContato(ctx, t.Pool, e.tenant, e.c.ContatoID)
	if errors.Is(err, funil.ErrSemPlaybook) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("playbook da etapa: %w", err)
	}
	e.playbook += blocoDoPlaybook(p)
	return nil
}

func blocoDoPlaybook(p funil.Playbook) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n## Playbook da etapa do funil (%s)\n", p.EtapaNome)
	if p.Objetivo != "" {
		fmt.Fprintf(&b, "Objetivo nesta etapa: %s\n", p.Objetivo)
	}
	if p.Dicas != "" {
		fmt.Fprintf(&b, "Roteiro e dicas:\n%s\n", p.Dicas)
	}
	if len(p.TopicosProibidos) > 0 {
		b.WriteString("Tópicos proibidos (nunca fale deles com o cliente; se ele perguntar, diga que a equipe responde):\n")
		for _, t := range p.TopicosProibidos {
			fmt.Fprintf(&b, "- %s\n", t)
		}
	}
	return b.String()
}
