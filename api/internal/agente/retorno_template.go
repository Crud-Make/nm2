package agente

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// templateDoRetorno: só no WhatsApp, aprovado, suportado e sem variáveis (o texto é o mesmo para todo cliente).
func (r *Retornador) templateDoRetorno(ctx context.Context, tenant pgtype.UUID, canal string) (conversa.Modelo, bool, error) {
	if canal != "whatsapp" || r.template == nil {
		return conversa.Modelo{}, false, nil
	}
	m, tem, err := r.template(ctx, tenant)
	if err != nil {
		return conversa.Modelo{}, false, fmt.Errorf("template do retorno: %w", err)
	}
	return m, tem && m.Situacao == "aprovado" && m.Suportado && len(m.Variaveis) == 0, nil
}

// semTemplate: fora da janela e sem template não sai; aviso na Central e o retorno cancelado com o motivo (cenário 7).
func (r *Retornador) semTemplate(ctx context.Context, ret db.Retorno) error {
	err := aviso.Abrir(ctx, r.t.Pool, aviso.Novo{
		TenantID: ret.TenantID, Tipo: aviso.AvisoSemTemplate, Gravidade: aviso.Atencao, RefTipo: "conversa", RefID: ret.ConversaID,
		Titulo: "Retorno combinado não saiu: falta template",
		Corpo:  "Fora da janela de 24 horas só sai template aprovado na Meta. Crie e aprove o template de retorno, ou fale com o cliente.",
	})
	if err != nil {
		return fmt.Errorf("aviso sem template do retorno: %w", err)
	}
	return cancelarPeloSistema(ctx, r.t.Pool, ret.TenantID, ret.ConversaID, canceladoTemplate)
}

// enviarTemplate manda o template de retorno com a chave do retorno: a nova tentativa não manda duas vezes.
func (r *Retornador) enviarTemplate(ctx context.Context, tent tentativa, ret db.Retorno, c conversa.Contexto) error {
	m, tem, err := r.templateDoRetorno(ctx, ret.TenantID, c.Canal)
	if err != nil {
		return r.falhou(ctx, tent, ret, err)
	}
	if !tem {
		return r.semTemplate(ctx, ret)
	}
	item, err := r.t.Conversas.EnviarDaAutomacao(ctx, conversa.EnvioAutomacao{
		TenantID: ret.TenantID, ConversaID: ret.ConversaID, Chave: chaveDoTurno(ret.ID, "retorno"),
		Template: &conversa.PedidoTemplate{Modelo: m, Valores: map[string]string{}},
	})
	switch {
	case errors.Is(err, contato.ErrBloqueado):
		return nil // pediu para parar depois da marcação: não manda
	case err != nil:
		return r.falhou(ctx, tent, ret, fmt.Errorf("enviar template do retorno: %w", err))
	case item.Status == "falhou":
		return r.falhou(ctx, tent, ret, fmt.Errorf("meta recusou o template do retorno: %s", item.ErroMotivo))
	}
	return nil
}

// falhou: antes da última tentativa o River repete; na última, aviso na Central, nada se perde calado (cenário 8).
func (r *Retornador) falhou(ctx context.Context, tent tentativa, ret db.Retorno, err error) error {
	if tent.atual < tent.maximo {
		return err
	}
	errAviso := aviso.Abrir(ctx, r.t.Pool, aviso.Novo{
		TenantID: ret.TenantID, Tipo: aviso.AgenteFalhou, Gravidade: aviso.Critico, RefTipo: "conversa", RefID: ret.ConversaID,
		Titulo: "Retorno combinado não saiu", Corpo: "O envio falhou em todas as tentativas; fale com o cliente.",
	})
	return errors.Join(err, errAviso)
}
