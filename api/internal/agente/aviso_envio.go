package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// enviar confere os vetos, escolhe texto ou template pela janela (cenário 33) e manda com a chave das movimentações
// marcadas (spec 005). saiu=false sem erro: não mandou, e o aviso certo já está na Central.
func (a *AvisoCliente) enviar(ctx context.Context, tenant pgtype.UUID, conv conversa.Resumo, p processo.ParaAvisar, convite string) (bool, error) {
	resumos := p.Resumos()
	texto := mensagemDoAviso(p.NumeroFinal(), resumos, convite)
	vetado, err := a.vetar(ctx, tenant, texto)
	if err != nil {
		return false, err
	}
	if vetado {
		return false, a.falarComCliente(ctx, tenant, p, "Fale com o cliente: o aviso do processo final "+p.NumeroFinal()+" foi barrado")
	}
	envio := conversa.EnvioAutomacao{TenantID: tenant, ConversaID: conv.ID, Chave: chaveDoAviso(p.Movimentacoes()), Texto: texto}
	if !conv.JanelaAbertaAte.After(time.Now()) { // a janela é a do relógio real, como o envio a confere
		modelo, ok, err := a.templateFora(ctx, tenant, conv, p, resumos)
		if err != nil || !ok {
			return false, err
		}
		envio.Template = modelo
	}
	item, err := a.conversas.EnviarDaAutomacao(ctx, envio)
	return a.resultado(ctx, tenant, p, item, err)
}

// vetar passa o texto pelos vetos da 018 que valem para quem não está numa conversa: promessa jurídica e termo interno.
func (a *AvisoCliente) vetar(ctx context.Context, tenant pgtype.UUID, texto string) (bool, error) {
	c, uso, err := a.vetos.classificar(ctx, Rascunho{Texto: texto})
	a.consumo.somar(ctx, tenant, uso.CustoCentavos)
	if err != nil {
		return false, err
	}
	if termo := termoInterno(texto); c.PromessaJuridica || termo != "" {
		slog.InfoContext(ctx, "agente.aviso.vetado", "tenant_id", tenant.String(), "promessa", c.PromessaJuridica, "termo_interno", termo != "")
		return true, nil
	}
	return false, nil
}

// templateFora é o template aprovado de movimentação; sem ele não envia e avisa o admin (cenário 33).
func (a *AvisoCliente) templateFora(ctx context.Context, tenant pgtype.UUID, conv conversa.Resumo, p processo.ParaAvisar,
	resumos []string,
) (*conversa.PedidoTemplate, bool, error) {
	if conv.Canal == "whatsapp" {
		m, ok, err := a.template(ctx, tenant)
		if err != nil {
			return nil, false, fmt.Errorf("template do aviso: %w", err)
		}
		if valores, cabe := valoresDoTemplate(m, p.NumeroFinal(), resumos); ok && cabe {
			return &conversa.PedidoTemplate{Modelo: m, Valores: valores}, true, nil
		}
	}
	err := aviso.Abrir(ctx, a.pool, aviso.Novo{
		TenantID: tenant, Tipo: aviso.AvisoSemTemplate, Gravidade: aviso.Atencao, RefTipo: "processo", RefID: p.ProcessoID,
		Titulo: "Novidade do processo final " + p.NumeroFinal() + " não enviada: falta o template de movimentação",
		Corpo:  "Fora da janela de 24 horas só sai template aprovado na Meta. Crie e aprove o template, ou fale com o cliente.",
	})
	if err != nil {
		return nil, false, fmt.Errorf("aviso sem template: %w", err)
	}
	return nil, false, nil
}

// resultado: sucesso só com a Meta aceitando; recusa da Meta e texto longo vão ao advogado; o resto o River repete.
func (a *AvisoCliente) resultado(ctx context.Context, tenant pgtype.UUID, p processo.ParaAvisar, item conversa.Item, err error) (bool, error) {
	recusou := "Fale com o cliente: a novidade do processo final " + p.NumeroFinal() + " não foi entregue"
	if _, longo := errors.AsType[*conversa.TextoLongoError](err); longo {
		return false, a.falarComCliente(ctx, tenant, p, recusou)
	}
	switch {
	case err != nil:
		return false, fmt.Errorf("enviar aviso: %w", err)
	case item.Status != "falhou":
		slog.InfoContext(ctx, "agente.aviso.enviado", "tenant_id", tenant.String(), "processo_id", p.ProcessoID.String(),
			"movimentacoes", len(p.Pendentes))
		return true, nil
	case item.ErroCodigo != 0 || item.ErroMotivo == conversa.MotivoCanalSemAcesso:
		return false, a.falarComCliente(ctx, tenant, p, recusou)
	}
	return false, fmt.Errorf("enviar aviso: meta fora ou sem resposta: %s", item.ErroMotivo)
}

// chaveDoAviso é a mesma para o mesmo conjunto de movimentações: a repetição do job não manda duas vezes.
func chaveDoAviso(movs []pgtype.UUID) pgtype.UUID {
	var rotulo []byte
	for _, m := range movs[1:] {
		rotulo = append(rotulo, m.Bytes[:]...)
	}
	return chaveDoTurno(movs[0], string(rotulo))
}
