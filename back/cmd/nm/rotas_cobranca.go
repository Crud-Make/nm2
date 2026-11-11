package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/agente"
	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/financeiro"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
)

// Cobrança da parcela pelo WhatsApp (spec 038-D, itens 28 a 29a), registrada à parte (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		m := cobradorFinanceiro{pool: d.pool, conversas: d.m.conversas, template: templateDoNome(d.e.templates, financeiro.TemplateLembrete)}
		return financeiro.RotasCobranca(d.usuarios.Validador(), d.pool, m)
	})
}

// cobradorFinanceiro manda a cobrança pela Meta oficial: texto na janela de 24 h, fora dela o template aprovado.
type cobradorFinanceiro struct {
	pool      *pgxpool.Pool
	conversas *conversa.Modulo
	template  agente.TemplateDoAviso
}

func (c cobradorFinanceiro) Cobrar(ctx context.Context, p financeiro.PedidoCobranca) error {
	conv, err := conversa.VerConversa(ctx, c.pool, p.TenantID, p.ConversaID)
	if err != nil {
		return fmt.Errorf("ver conversa da cobrança: %w", err)
	}
	envio, err := envioDaCobranca(ctx, p, conv.JanelaAbertaAte, time.Now(), c.template)
	if err != nil {
		return err
	}
	item, err := c.conversas.EnviarDaAutomacao(ctx, envio)
	switch {
	case errors.Is(err, contato.ErrBloqueado):
		return financeiro.ErrContatoBloqueado
	case err != nil:
		return fmt.Errorf("enviar cobrança: %w", err)
	case item.Status == "falhou":
		return fmt.Errorf("%w: %s", financeiro.ErrMetaRecusou, item.ErroMotivo)
	}
	return nil
}

// envioDaCobranca decide o formato (item 29): janela de 24 h aberta manda o texto; fechada (ou nunca aberta) exige o
// template aprovado, senão ErrSemTemplate.
func envioDaCobranca(ctx context.Context, p financeiro.PedidoCobranca, janela, agora time.Time, template agente.TemplateDoAviso) (conversa.EnvioAutomacao, error) {
	envio := conversa.EnvioAutomacao{TenantID: p.TenantID, ConversaID: p.ConversaID, Chave: p.Chave, Texto: p.Texto}
	if janela.After(agora) {
		return envio, nil
	}
	modelo, ok, err := template(ctx, p.TenantID)
	if err != nil {
		return conversa.EnvioAutomacao{}, fmt.Errorf("template da cobrança: %w", err)
	}
	if !ok || !modelo.Suportado {
		return conversa.EnvioAutomacao{}, financeiro.ErrSemTemplate
	}
	envio.Template = &conversa.PedidoTemplate{Modelo: modelo, Valores: p.Valores}
	return envio, nil
}
