package orquestrador

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia"
	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/back/internal/processo"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// tempoEnvio limita a chamada à Meta do aprovar da R1.
const tempoEnvio = 30 * time.Second

// Motivos do "não se aplica", gravados em motivoRecusa para a tela.
const (
	motivoFatoMudou      = "A pendência mudou ou foi resolvida antes da aprovação"
	motivoJanelaFechada  = "A janela de 24 h do WhatsApp fechou; o cliente precisa escrever de novo"
	motivoConversaHumano = "A conversa está com uma pessoa da equipe; confirme a audiência por lá"
	motivoNaoEntregue    = "A mensagem não foi entregue; confirme por outro canal"
)

// Aprovar confere o fato de novo (cenário 13) e roda a ação uma vez (cenário 12); repetir devolve o mesmo resultado.
// A proposta em executando (servidor caiu no meio do envio) volta a ser aprovável só por quem reservou: a chave do
// envio (id da proposta) impede a segunda mensagem.
func (m *Modulo) Aprovar(ctx context.Context, tenant, quem, id pgtype.UUID) (Proposta, error) {
	p, nome, err := m.buscar(ctx, tenant, id)
	if err != nil {
		return Proposta{}, err
	}
	retomar := p.Status == statusExecutando && p.DecididaPor == quem
	if p.Status != statusAberta && !retomar {
		return jaDecidida(p, nome, quem, statusAprovada, statusNaoSeAplica)
	}
	switch p.Regra {
	case RegraAudiencia:
		return m.aprovarAudiencia(ctx, p, quem)
	case RegraPrazo:
		return m.aprovarPrazo(ctx, p, quem)
	}
	return Proposta{}, fmt.Errorf("proposta %s com regra desconhecida %q", p.ID, p.Regra)
}

func naoSeAplica(quem pgtype.UUID, motivo string) decisao {
	return decisao{status: statusNaoSeAplica, quem: quem, motivo: motivo}
}

// aprovarAudiencia pergunta ao cliente pelo envio do agente; a chave (id da proposta) impede o segundo envio.
func (m *Modulo) aprovarAudiencia(ctx context.Context, p db.Proposta, quem pgtype.UUID) (Proposta, error) {
	lista, err := audiencia.SemCienteDoCliente(ctx, m.pool, p.TenantID, p.ClienteID)
	if err != nil {
		return Proposta{}, err
	}
	var alvo *audiencia.SemCiente
	for i, a := range lista {
		if a.ID == p.FatoID && aindaVale(regraAudiencia(time.Now(), lista[i:i+1]), p) {
			alvo = &lista[i]
		}
	}
	if alvo == nil || !p.ConversaID.Valid {
		return m.fechar(ctx, p, naoSeAplica(quem, motivoFatoMudou))
	}
	if p, err = m.reservar(ctx, p, quem); err != nil {
		return Proposta{}, err
	}
	envio, cancelar := context.WithTimeout(ctx, tempoEnvio)
	defer cancelar()
	item, err := m.enviador.EnviarDoAgente(envio, conversa.PedidoDoAgente{Tenant: p.TenantID, Conversa: p.ConversaID,
		Chave: p.ID, Texto: perguntaAudiencia(alvo.DataHora)})
	switch {
	case err == nil && item.Status == "falhou":
		return m.fechar(ctx, p, naoSeAplica(quem, motivoNaoEntregue))
	case errors.Is(err, conversa.ErrJanelaFechada):
		return m.fechar(ctx, p, naoSeAplica(quem, motivoJanelaFechada))
	case errors.Is(err, conversa.ErrNaoEstaComIA):
		return m.fechar(ctx, p, naoSeAplica(quem, motivoConversaHumano))
	case err != nil:
		return Proposta{}, fmt.Errorf("perguntar ao cliente: %w", err)
	}
	return m.fechar(ctx, p, decisao{status: statusAprovada, quem: quem})
}

// aprovarPrazo abre o aviso de prazo na Central e cria a tarefa do prazo (spec 045, item 10) na mesma transação da
// decisão; a tarefa usa a chave do prazo, então não duplica a que o agente de Tarefas já criou.
func (m *Modulo) aprovarPrazo(ctx context.Context, p db.Proposta, quem pgtype.UUID) (Proposta, error) {
	lista, err := processo.PrazosEmAbertoDoCliente(ctx, m.pool, p.TenantID, p.ClienteID)
	if err != nil {
		return Proposta{}, err
	}
	var alvo *processo.PrazoDoCliente
	for i, pz := range lista {
		if pz.ID == p.FatoID && aindaVale(regraPrazo(time.Now(), lista[i:i+1]), p) {
			alvo = &lista[i]
		}
	}
	if alvo == nil {
		return m.fechar(ctx, p, naoSeAplica(quem, motivoFatoMudou))
	}
	abrir := func(ctx context.Context, tx pgx.Tx) error {
		err := aviso.Abrir(ctx, tx, aviso.Novo{TenantID: p.TenantID, Tipo: aviso.PrazoVencendo, Gravidade: aviso.Atencao,
			Titulo: "Prazo vencendo: avise o advogado responsável", RefTipo: "processo", RefID: alvo.ProcessoID,
			Corpo: fmt.Sprintf("Processo %s, data limite %s.", alvo.NumeroCNJ, alvo.DataLimite.Format("02/01/2006"))})
		if err != nil {
			return err
		}
		return tarefaDoPrazo(ctx, tx, p)
	}
	return m.fechar(ctx, p, decisao{status: statusAprovada, quem: quem, junto: abrir})
}

// tarefaDoPrazo cria a tarefa do prazo aprovado com a origem orquestrador e o motivo da proposta.
func tarefaDoPrazo(ctx context.Context, tx pgx.Tx, p db.Proposta) error {
	pz, err := processo.PrazoParaTarefa(ctx, tx, p.TenantID, p.FatoID)
	if err != nil {
		return err
	}
	_, _, err = tarefa.CriarPeloAgente(ctx, tx, p.TenantID, tarefa.PedidoDoPrazo(pz, tarefa.OrigemOrquestrador,
		"Proposta aprovada: "+p.Motivo, "alta"))
	return err
}

// aindaVale diz se a regra, rodada de novo sobre o fato, propõe o mesmo (data mudou = motivo mudou).
func aindaVale(cs []candidato, p db.Proposta) bool { return len(cs) == 1 && cs[0].Motivo == p.Motivo }
