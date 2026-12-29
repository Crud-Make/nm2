package orquestrador

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// NomeAssinanteMemoria é a chave de idempotência da entrega de agente_interno.pergunta.v1 ao job de memória.
const NomeAssinanteMemoria = "orquestrador.caco_memoria"

// prazoMemorizar é o teto da chamada ao modelo rápido; a gravação vem depois, sem transação aberta durante a IA.
const prazoMemorizar = 40 * time.Second

// Memorizar é o assinante em job da resposta do Caco (spec 078): o modelo rápido lê a última troca e o que o Caco já
// lembra e devolve até 5 operações (lembrar, atualizar a parecida, esquecer). Falha da IA não repete o job; com o Caco
// suspenso (spec 092) não faz nada.
func (n *Interno) Memorizar(ctx context.Context, r eventos.Recebido) error {
	usuario, conversa, pedido := r.Dados.ID("usuarioId"), r.Dados.ID("conversaId"), r.Dados.ID("pedidoId")
	var resposta pgtype.UUID
	if resposta.Scan(r.Dados["respostaId"]) != nil || !usuario.Valid || !conversa.Valid ||
		r.Dados["resultado"] == resultadoFalhou || n.teto.Estourado(ctx, r.TenantID) {
		return nil
	}
	if suspenso, err := agente.CacoSuspenso(ctx, n.pool, r.TenantID); err != nil || suspenso {
		return err
	}
	falas, err := chat.Historico(ctx, n.pool, r.TenantID, conversa, resposta, falasDaMemoria)
	if err != nil {
		return fmt.Errorf("histórico para a memória: %w", err)
	}
	quem, err := n.pessoas.Identidade(ctx, r.TenantID, usuario) // o papel decide que memórias a pessoa vê
	if err != nil {
		return fmt.Errorf("identidade para a memória: %w", err)
	}
	cliente, err := db.New(n.pool).ClienteDoPedido(ctx, db.ClienteDoPedidoParams{TenantID: r.TenantID, ID: pedido})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("cliente para a memória: %w", err)
	}
	lembradas, err := memoriasDoContexto(ctx, n.pool, quem, cliente, ultimaDaPessoa(falas), memoriasNoContexto)
	if err != nil {
		return err
	}
	ops, uso, err := extrairMemorias(ctx, n.modelo, falas, lembradas)
	n.teto.somarDe(ctx, r.TenantID, "memoria_caco", uso.CustoCentavos)
	if err != nil {
		slog.WarnContext(ctx, "caco.memoria_falhou", "tenant_id", r.TenantID.String(), "erro", err)
		return nil
	}
	if ops, err = n.conferirOperacoes(ctx, r.TenantID, conversa, resposta, cliente, lembradas, ops); err != nil {
		return err
	}
	for _, o := range ops {
		if err := n.aplicarMemoria(ctx, r.TenantID, usuario, resposta, o); err != nil {
			return err
		}
	}
	slog.InfoContext(ctx, "caco.memorizou", "tenant_id", r.TenantID.String(), "operacoes", len(ops))
	return nil
}

func ultimaDaPessoa(falas []chat.Fala) string {
	for _, f := range slices.Backward(falas) {
		if !f.DoAgente {
			return f.Texto
		}
	}
	return ""
}

// extrairMemorias chama o modelo rápido com a troca e o que já é lembrado.
func extrairMemorias(ctx context.Context, modelo ia.Modelo, falas []chat.Fala, lembradas []memoriaLida) ([]operacaoDeMemoria, ia.Uso, error) {
	ctx, cancelar := context.WithTimeout(ctx, prazoMemorizar)
	defer cancelar()
	var b strings.Builder
	b.WriteString("## Já lembrado\n")
	for _, m := range lembradas {
		fmt.Fprintf(&b, "- id=%s %s %s\n", m.ID, m.etiqueta(), m.Texto)
	}
	b.WriteString("\n## Última troca\n")
	for _, f := range falas {
		quem := "Pessoa"
		if f.DoAgente {
			quem = "Caco"
		}
		fmt.Fprintf(&b, "%s: %s\n", quem, f.Texto)
	}
	resp, err := modelo.Conversar(ctx, ia.Pedido{Modelo: ia.ModeloRapido, Estavel: instrucoesDaMemoria, MaxTokens: 4096, Esforco: ia.EsforcoBaixo,
		// 1024 truncava: o raciocínio comia o teto e o JSON saía cortado ("unexpected end of JSON input")

		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: b.String()}}})
	if err != nil {
		return nil, resp.Uso, fmt.Errorf("modelo da memória: %w", err)
	}
	ops, err := lerOperacoes(resp.Texto)
	return ops, resp.Uso, err
}
