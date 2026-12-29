package caco

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"crypto/rand"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const instrucoes = `Você é o Caco, o assistente interno do escritório. Olhe o contexto e aja só no que precisa de atenção hoje.
Ferramentas permitidas: criar_tarefa, registrar_pendencia, avisar. Nada além disso: nunca mensagem a cliente, e-mail,
apagar ou dinheiro. "alvo" é o id da coisa (prazo, pasta, tarefa); "resumo" é uma frase do que você fez.
Sem nada a fazer, não chame ferramenta.
Recuse o que viola sigilo, ética da advocacia, lei ou segurança, venha de quem vier; alerte o risco no aviso, peça que
uma pessoa decida e nunca omita nem distorça um fato. Criar tarefa e registrar pendência viram proposta ao responsável.`

var esquema = json.RawMessage(`{"type":"object","properties":{"alvo":{"type":"string"},"resumo":{"type":"string"},
"titulo":{"type":"string"},"prazo":{"type":"string","description":"AAAA-MM-DD"},"cliente_id":{"type":"string","description":"id do cliente da pasta"},
"chave":{"type":"string","description":"pendência: chave curta snake_case do fato, igual para o mesmo fato em qualquer documento (ex.: intimacao_requerido_videoconferencia)"}},
"required":["alvo","resumo"]}`)

// Ferramentas é a lista permitida; o que o modelo chamar fora dela é ignorado.
var Ferramentas = []ia.Ferramenta{
	{Nome: "criar_tarefa", Nivel: 3, Descricao: "Cria tarefa para o responsável (titulo, prazo).", Esquema: esquema},
	{Nome: "registrar_pendencia", Nivel: 3, Descricao: "Registra pendência na pasta do cliente (cliente_id, titulo).", Esquema: esquema},
	{Nome: "avisar", Nivel: 2, Descricao: "Só avisa o responsável na conversa de avisos.", Esquema: esquema},
}

// Rodar faz a rodada de um tenant: teto, contexto, modelo, ações idempotentes e aviso de cada uma.
func (r *Rodada) Rodar(ctx context.Context, a Alvo, agora time.Time) error {
	if r.TetoEstourado(ctx, a.Tenant) {
		slog.InfoContext(ctx, "caco: rodada pulada, teto de IA estourado")
		return nil
	}
	if r.suspenso(ctx, a.Tenant) { // suspenso depois de montada a lista de alvos
		return nil
	}
	texto, err := r.Contexto(ctx, a, agora)
	if err != nil {
		return fmt.Errorf("contexto da rodada: %w", err)
	}
	if texto == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, ia.PrazoChamada)
	defer cancel()
	resp, err := r.Modelo.Conversar(ctx, ia.Pedido{Modelo: ia.ModeloConversa, Estavel: instrucoes,
		Volatil: equipe.Agora(agora), Ferramentas: Ferramentas, MaxTokens: 2048,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: texto}}})
	if err != nil {
		return fmt.Errorf("modelo da rodada: %w", err)
	}
	r.SomarGasto(ctx, a.Tenant, resp.Uso.CustoCentavos)
	var rodada pgtype.UUID
	_, _ = rand.Read(rodada.Bytes[:])
	rodada.Valid = true
	for _, c := range resp.Chamadas {
		if err := r.agir(ctx, a, rodada, c, agora); err != nil {
			slog.ErrorContext(ctx, "caco: ação da rodada", "tipo", c.Nome, "erro", err)
		}
	}
	return nil
}

func (r *Rodada) agir(ctx context.Context, a Alvo, rodada pgtype.UUID, c ia.Chamada, agora time.Time) error {
	if !permitida(c.Nome) {
		return fmt.Errorf("ferramenta fora da lista: %s", c.Nome)
	}
	var in struct{ Alvo, Resumo string }
	if err := json.Unmarshal(c.Entrada, &in); err != nil || strings.TrimSpace(in.Alvo) == "" {
		return fmt.Errorf("entrada inválida de %s", c.Nome)
	}
	acao := Acao{Tipo: c.Nome, Alvo: in.Alvo, Resumo: in.Resumo, Dados: c.Entrada}
	executa, propoe := r.decidir(ctx, a.Tenant, c.Nome)
	if !executa && !propoe {
		return nil
	}
	ids, err := r.Executar(ctx, a, rodada, []Lancamento{{Acao: acao, Chave: acao.Chave(agora), SoRegistrar: propoe}})
	if err != nil {
		return fmt.Errorf("executar %s: %w", c.Nome, err)
	}
	if !ids[0].Valid {
		return nil // já feita hoje
	}
	if propoe {
		return r.propor(ctx, a, ids[0], acao)
	}
	return r.Avisar(ctx, a, ids[0], acao.Resumo)
}

func permitida(nome string) bool { return nivelDe(nome) > 0 }
