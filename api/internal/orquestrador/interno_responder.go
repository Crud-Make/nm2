package orquestrador

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// falasDoHistorico é quanto da conversa o agente lê (spec 057, Fluxo item 2).
const falasDoHistorico = 10

// saida é o que o pedido vira: o texto da resposta, a proposta ou a tarefa criada e a auditoria.
type saida struct {
	dominio, resultado, texto string
	ferramentas               []string
	custo                     float64
	proposta                  *equipe.PropostaNova
	tarefa                    pgtype.UUID
}

// Responder é o assinante em job de chat.pergunta_ao_agente.v1: o mesmo evento duas vezes responde uma vez só
// (idempotência por mensagem_id); falha do provedor responde que não deu e não repete.
func (n *Interno) Responder(ctx context.Context, r eventos.Recebido) error {
	pedido, err := db.New(n.pool).CriarPedidoInterno(ctx, db.CriarPedidoInternoParams{TenantID: r.TenantID,
		UsuarioID: r.Dados.ID("usuarioId"), ConversaID: r.Dados.ID("conversaId"), MensagemID: r.Dados.ID("mensagemId")})
	if errors.Is(err, pgx.ErrNoRows) {
		slog.InfoContext(ctx, "agente_interno.repetido", "tenant_id", r.TenantID.String(), "evento_id", r.ID.String())
		return nil
	}
	if err != nil {
		return fmt.Errorf("criar pedido do agente interno: %w", err)
	}
	if n.teto.Estourado(ctx, r.TenantID) {
		return n.fechar(ctx, pedido, saida{dominio: dominioNenhum, resultado: resultadoFalhou, texto: textoSemLimite})
	}
	s := n.decidir(ctx, pedido)
	if s.custo > 0 {
		n.teto.Somar(ctx, r.TenantID, s.custo)
	}
	return n.fechar(ctx, pedido, s)
}

// decidir lê a conversa, classifica e chama o agente do domínio, tudo dentro de 60 s; nenhum erro sobe: vira falhou.
func (n *Interno) decidir(ctx context.Context, p db.PedidosAgenteInterno) saida {
	ctx, cancelar := context.WithTimeout(ctx, prazoDoAgente)
	defer cancelar()
	falhou := saida{dominio: dominioNenhum, resultado: resultadoFalhou, texto: textoFalhou}
	falas, err := chat.Historico(ctx, n.pool, p.TenantID, p.ConversaID, p.MensagemID, falasDoHistorico)
	if err != nil {
		logFalha(ctx, p, "historico", err)
		return falhou
	}
	conversa := mensagensDe(falas)
	dominio, uso, err := classificar(ctx, n.modelo, conversa)
	falhou.custo = uso.CustoCentavos
	if err != nil {
		logFalha(ctx, p, "classificar", err)
		return falhou
	}
	if dominio == dominioNenhum {
		return saida{dominio: dominioNenhum, resultado: resultadoForaDoEscopo, texto: textoForaDoEscopo, custo: falhou.custo}
	}
	quem := sessao.Identidade{TenantID: p.TenantID, UsuarioID: p.UsuarioID}
	resp, err := n.agente(dominio).ResponderEquipe(ctx, equipe.Pedido{Quem: quem, Mensagens: conversa, Agora: time.Now()})
	s := saida{dominio: dominio, ferramentas: resp.Ferramentas, custo: falhou.custo + resp.Uso.CustoCentavos}
	switch {
	case err != nil:
		logFalha(ctx, p, "responder", err)
		s.resultado, s.texto = resultadoFalhou, textoFalhou
	case resp.TarefaCriada.Valid:
		s.resultado, s.texto, s.tarefa = resultadoCriou, resp.Texto, resp.TarefaCriada
	case resp.Proposta != nil:
		s.resultado, s.texto, s.proposta = resultadoPropos, resp.Texto, resp.Proposta
	default:
		s.resultado, s.texto = resultadoRespondeu, resp.Texto
	}
	return s
}

// mensagensDe passa as falas para o formato do modelo: começa pela pessoa e junta falas seguidas do mesmo lado.
func mensagensDe(falas []chat.Fala) []ia.Mensagem {
	var out []ia.Mensagem
	for _, f := range falas {
		papel := ia.PapelUsuario
		if f.DoAgente {
			papel = ia.PapelAssistente
		}
		switch {
		case len(out) == 0 && papel == ia.PapelAssistente:
		case len(out) > 0 && out[len(out)-1].Papel == papel:
			out[len(out)-1].Texto += "\n" + f.Texto
		default:
			out = append(out, ia.Mensagem{Papel: papel, Texto: f.Texto})
		}
	}
	return out
}

// logFalha registra a falha sem o texto da conversa.
func logFalha(ctx context.Context, p db.PedidosAgenteInterno, onde string, err error) {
	slog.WarnContext(ctx, "agente_interno.falhou", "tenant_id", p.TenantID.String(), "pedido_id", p.ID.String(),
		"etapa", onde, "erro", err)
}
