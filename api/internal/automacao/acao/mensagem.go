package acao

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/automacao/acao/internal/db"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// mandarMensagem passa pelas guardas (item 9), monta texto ou template pela janela (item 7), reserva a vez do
// contato (item 11) e só então chama a Meta; mensagem que não saiu devolve a vez.
func (e *Executor) mandarMensagem(ctx context.Context, c Contexto, a Config) (Resultado, error) {
	conv, err := conversa.VerConversa(ctx, e.pool, c.TenantID, c.ConversaID)
	if errors.Is(err, conversa.ErrNaoEncontrada) {
		return Resultado{Status: Pulada, Motivo: MotivoSemConversa}, nil
	}
	if err != nil {
		return Resultado{}, err
	}
	if motivo, err := e.guarda(ctx, c, conv); motivo != "" || err != nil {
		return Resultado{Status: Pulada, Motivo: motivo}, err
	}
	envio, motivo, err := e.montarEnvio(ctx, c, conv, a)
	if motivo != "" || err != nil {
		return Resultado{Status: Falhou, Motivo: motivo}, err
	}
	q := db.New(e.pool)
	reserva, err := q.ReservarEnvioContato(ctx, db.ReservarEnvioContatoParams{TenantID: c.TenantID, ContatoID: conv.ContatoID})
	if errors.Is(err, pgx.ErrNoRows) {
		return Resultado{Status: Pulada, Motivo: MotivoLimite24h}, nil
	}
	if err != nil {
		return Resultado{}, fmt.Errorf("reservar envio: %w", err)
	}
	// Caso conhecido e aceito (revisão da 018): se a Meta aceitou e a gravação falhou, a nova tentativa acha a reserva
	// de 24 h já feita e marca "pulada", embora a mensagem tenha saído. Não manda em dobro; só o status fica errado.
	r, err := resultadoDoEnvio(e.conversas.EnviarDaAutomacao(ctx, envio))
	// Sem confirmação a mensagem pode ter saído: a vez fica gasta, senão outra regra mandaria em dobro.
	if r.Status != Sucesso && r.Motivo != MotivoSemConfirmacao {
		desfazer := db.DesfazerReservaEnvioParams{TenantID: c.TenantID, ContatoID: conv.ContatoID, EnviadoEm: reserva}
		if _, errD := q.DesfazerReservaEnvio(context.WithoutCancel(ctx), desfazer); errD != nil {
			return Resultado{}, errors.Join(err, fmt.Errorf("desfazer reserva: %w", errD))
		}
	}
	return r, err
}

// guarda devolve o motivo de não falar com o cliente agora, na ordem do item 9.
func (e *Executor) guarda(ctx context.Context, c Contexto, conv conversa.Resumo) (string, error) {
	switch {
	case conv.ClienteBloqueado:
		return MotivoContatoBloqueado, nil
	case conv.ContatoIDExterno == "":
		return MotivoSemNumero, nil
	case conv.Atendimento == "humano":
		return MotivoHumanoAtendendo, nil
	}
	tem, err := agenda.TemReuniaoAte(ctx, e.pool, c.TenantID, c.ConversaID, time.Now().Add(24*time.Hour))
	if err != nil || !tem {
		return "", err
	}
	return MotivoReuniaoProxima, nil
}

// montarEnvio: na janela vai o texto; fora dela, só o template aprovado (spec 009), e só no WhatsApp.
func (e *Executor) montarEnvio(ctx context.Context, c Contexto, conv conversa.Resumo, a Config) (conversa.EnvioAutomacao, string, error) {
	valores := valoresDoContato(conv.ContatoNome)
	envio := conversa.EnvioAutomacao{TenantID: c.TenantID, ConversaID: c.ConversaID, Chave: c.ExecucaoID}
	if conv.JanelaAbertaAte.After(time.Now()) {
		envio.Texto = preencherTexto(a.Texto, valores)
		return envio, "", nil
	}
	if !a.TemplateID.Valid || conv.Canal != "whatsapp" {
		return envio, MotivoSemTemplate, nil
	}
	m, err := e.conversas.Modelo(ctx, c.TenantID, a.TemplateID)
	if errors.Is(err, conversa.ErrModeloNaoEncontrado) {
		return envio, MotivoTemplateNaoAprovado, nil
	}
	if err != nil {
		return envio, "", fmt.Errorf("buscar template: %w", err)
	}
	if motivo := recusaDoTemplate(m, valores); motivo != "" {
		return envio, motivo, nil
	}
	envio.Template = &conversa.PedidoTemplate{Modelo: m, Valores: valores}
	return envio, "", nil
}

// passageiros são as recusas da Meta que passam sozinhas: a mensagem não saiu e vale tentar de novo (error-codes).
var passageiros = map[int32]bool{
	2: true, 4: true, 80007: true, 130429: true, 131000: true, 131016: true, 131056: true, 131057: true, 133004: true,
}

// resultadoDoEnvio: sucesso só com a Meta aceitando. Recusa, credencial caída e envio sem confirmação falham; só volta
// como erro, para o motor tentar de novo, o que com certeza não saiu.
func resultadoDoEnvio(item conversa.Item, err error) (Resultado, error) {
	if _, ok := errors.AsType[*conversa.TextoLongoError](err); ok {
		return Resultado{Status: Falhou, Motivo: MotivoTextoLongo}, nil
	}
	switch {
	case err != nil:
		return Resultado{}, fmt.Errorf("enviar mensagem da automação: %w", err)
	case item.Status != "falhou":
		return Resultado{Status: Sucesso}, nil
	case item.ErroMotivo == conversa.MotivoSemConfirmacao:
		return Resultado{Status: Falhou, Motivo: MotivoSemConfirmacao}, nil
	case passageiros[item.ErroCodigo]:
		return Resultado{}, fmt.Errorf("a Meta recusou com erro passageiro %d", item.ErroCodigo)
	case item.ErroCodigo != 0:
		return Resultado{Status: Falhou, Motivo: MotivoMetaRecusou}, nil
	case item.ErroMotivo == conversa.MotivoCanalSemAcesso:
		return Resultado{Status: Falhou, Motivo: MotivoNumeroDesconectado}, nil
	}
	return Resultado{}, fmt.Errorf("a mensagem não saiu: %s", item.ErroMotivo)
}
