package agente

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa"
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
// No Instagram não há template: o aviso diz que a janela fechou.
func (r *Retornador) semTemplate(ctx context.Context, ret db.Retorno, canal string) error {
	titulo, corpo := "Retorno combinado não saiu: falta template",
		"Fora da janela de 24 horas só sai template aprovado na Meta. Crie e aprove o template de retorno, ou fale com o cliente."
	if canal == "instagram" {
		titulo, corpo = "Retorno combinado não saiu: fora da janela do Instagram",
			"O cliente não escreve há mais de 24 horas e o Instagram não deixa a IA mandar mensagem. Fale com o cliente."
	}
	err := aviso.Abrir(ctx, r.t.Pool, aviso.Novo{
		TenantID: ret.TenantID, Tipo: aviso.AvisoSemTemplate, Gravidade: aviso.Atencao, RefTipo: "conversa", RefID: ret.ConversaID,
		Titulo: titulo, Corpo: corpo,
	})
	if err != nil {
		return fmt.Errorf("aviso sem template do retorno: %w", err)
	}
	return cancelarPeloSistema(ctx, r.t.Pool, ret.TenantID, ret.ConversaID, canceladoTemplate)
}

// foraDaJanela manda o template de retorno com a chave do retorno: a nova tentativa não manda duas vezes. Na nova
// tentativa a conversa pode ter ido à equipe ou o cliente ter pedido para parar: aí não manda.
func (r *Retornador) foraDaJanela(ctx context.Context, tent tentativa, ret db.Retorno, c conversa.Contexto) error {
	if m, para := filtroDoDisparo(c); para {
		logDisparado(ctx, ret.TenantID, ret.ConversaID, ret.ID, false, m.codigo)
		return nil
	}
	modelo, tem, err := r.templateDoRetorno(ctx, ret.TenantID, c.Canal)
	if err != nil {
		return r.falhou(ctx, tent, ret, err)
	}
	if !tem {
		return r.semTemplate(ctx, ret, c.Canal)
	}
	ret, segue, err := r.marcar(ctx, ret)
	if err != nil || !segue {
		return err
	}
	item, err := r.t.Conversas.EnviarDaAutomacao(ctx, conversa.EnvioAutomacao{
		TenantID: ret.TenantID, ConversaID: ret.ConversaID, Chave: chaveDoTurno(ret.ID, "retorno"),
		Template: &conversa.PedidoTemplate{Modelo: modelo, Valores: map[string]string{}},
	})
	switch {
	case errors.Is(err, contato.ErrBloqueado):
		logDisparado(ctx, ret.TenantID, ret.ConversaID, ret.ID, false, fimBloqueado.codigo)
		return nil // pediu para parar depois da conferência: não manda
	case err != nil:
		return r.falhou(ctx, tent, ret, fmt.Errorf("enviar template do retorno: %w", err))
	case item.Status == "falhou":
		return r.falhou(ctx, tent, ret, fmt.Errorf("meta recusou o template do retorno: %s", item.ErroMotivo))
	}
	logDisparado(ctx, ret.TenantID, ret.ConversaID, ret.ID, true, "template")
	return nil
}

// falhou: antes da última tentativa o River repete; na última, aviso na Central, nada se perde calado (cenário 8).
func (r *Retornador) falhou(ctx context.Context, tent tentativa, ret db.Retorno, err error) error {
	if tent.atual < tent.maximo {
		return err
	}
	logDisparado(ctx, ret.TenantID, ret.ConversaID, ret.ID, false, "falhou")
	// O retorno que nunca saiu não fica vivo segurando outro agendamento nem a automação.
	errCancelar := cancelarPeloSistema(ctx, r.t.Pool, ret.TenantID, ret.ConversaID, canceladoFalhou)
	errAviso := aviso.Abrir(ctx, r.t.Pool, aviso.Novo{
		TenantID: ret.TenantID, Tipo: aviso.AgenteFalhou, Gravidade: aviso.Critico, RefTipo: "conversa", RefID: ret.ConversaID,
		Titulo: "Retorno combinado não saiu", Corpo: "O envio falhou em todas as tentativas; fale com o cliente.",
	})
	return errors.Join(err, errCancelar, errAviso)
}
