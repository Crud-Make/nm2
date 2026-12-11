package agente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Ferramentas do Atendimento: as rotas do contrato com x-agente e autonomia executar (decisão 007, cenário 8).
// Nome e descrição vêm do contrato; o contexto já leva as mensagens e as notas, por isso ler_mensagens e
// ler_notas não entram.
const (
	ferramentaResponder = "responder_cliente"
	ferramentaHumano    = "passar_ao_humano"
	ferramentaHorarios  = "ler_horarios_livres"
	ferramentaMarcar    = "marcar_reuniao"
	// ferramentaDesconhecida é o nome no registro e no log quando o modelo chama o que não existe.
	ferramentaDesconhecida = "desconhecida"
)

var ferramentas = []ia.Ferramenta{
	{
		Nome: ferramentaResponder, Descricao: "Envia uma mensagem de texto ao cliente na conversa",
		Esquema: json.RawMessage(`{"type":"object","required":["texto"],"additionalProperties":false,` +
			`"properties":{"texto":{"type":"string","minLength":1}}}`),
	},
	{
		Nome: ferramentaHumano, Descricao: "Passa a conversa para um advogado da equipe quando o assunto exige pessoa",
		Esquema: json.RawMessage(`{"type":"object","required":["motivo"],"additionalProperties":false,` +
			`"properties":{"motivo":{"type":"string","minLength":1,"maxLength":300}}}`),
	},
	{
		Nome: ferramentaHorarios, Descricao: "Lê até 3 horários livres na agenda do escritório para oferecer ao cliente",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
	},
	{
		Nome: ferramentaMarcar, Descricao: "Marca na agenda do escritório o horário que o cliente escolheu",
		Esquema: json.RawMessage(`{"type":"object","required":["inicio"],"additionalProperties":false,` +
			`"properties":{"inicio":{"type":"string","format":"date-time"}}}`),
	},
	confirmarCPF,
	consultarProcessos,
	consultarProximaAudiencia,
	marcarPreparoAudiencia,
	retornoAgendar,
	retornoRemarcar,
	retornoCancelar,
	consultaAbrir,
	consultaAtualizar,
	consultaFechar,
	cadastrarCandidato,
	agendarEntrevista,
	convidarEntrevista,
	gerarLinkAgendamento,
	consultarParcelas,
	listarRespostasRapidas,
}

// executar roda as chamadas na ordem; depois que o turno termina (passou, saiu da IA), as seguintes não rodam.
func (t *Turno) executar(ctx context.Context, e *execucao, chamadas []ia.Chamada) ([]ia.Resultado, error) {
	resultados := make([]ia.Resultado, 0, len(chamadas))
	for _, c := range chamadas {
		r := ia.Resultado{Conteudo: "O turno já terminou.", Erro: true}
		if !e.terminou() {
			nome := nomeConhecido(c.Nome)
			e.ferramentas = append(e.ferramentas, nome)
			var err error
			if r, err = t.chamar(ctx, e, c); err != nil {
				return nil, err
			}
			if r.Erro && nome != ferramentaDesconhecida {
				e.falhas = append(e.falhas, nome)
			}
			slog.InfoContext(ctx, "agente: ferramenta", "ferramenta", nome, "erro", r.Erro)
		}
		r.ChamadaID = c.ID
		resultados = append(resultados, r)
	}
	return resultados, nil
}

func (t *Turno) chamar(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	switch c.Nome {
	case ferramentaResponder:
		var in struct{ Texto string }
		if err := json.Unmarshal(c.Entrada, &in); err != nil || in.Texto == "" {
			return recusa("Informe o texto da mensagem."), nil
		}
		return t.responder(ctx, e, in.Texto)
	case ferramentaHumano:
		var in struct{ Motivo string }
		if err := json.Unmarshal(c.Entrada, &in); err != nil || in.Motivo == "" || len([]rune(in.Motivo)) > 300 {
			return recusa("Informe o motivo da passagem, até 300 caracteres."), nil
		}
		return ok("Conversa passada à equipe."), t.passar(ctx, e, motivo{"modelo_passou", in.Motivo})
	case ferramentaHorarios:
		return t.lerHorarios(ctx, e)
	case ferramentaMarcar:
		var in struct{ Inicio time.Time }
		if err := json.Unmarshal(c.Entrada, &in); err != nil || in.Inicio.IsZero() {
			return recusa("Informe o início no formato date-time."), nil
		}
		return t.marcar(ctx, e, in.Inicio)
	case ferramentaConhecimento, ferramentaLegislacao:
		return t.consultarFonte(ctx, e, c)
	case ferramentaConfirmarCPF:
		return t.confirmar(ctx, e, c.Entrada)
	case ferramentaProcessos:
		return t.consultarAndamento(ctx, e)
	}
	return t.chamarTarefa(ctx, e, c)
}

// lerHorarios: falha da agenda (desconectada, Google fora) volta ao modelo, não derruba o turno.
func (t *Turno) lerHorarios(ctx context.Context, e *execucao) (ia.Resultado, error) {
	livres, err := t.Agenda.HorariosLivresDaPessoa(ctx, e.tenant, t.advogadoDoContato(ctx, e), nil, nil)
	if err != nil {
		slog.WarnContext(ctx, "agente: ler horários livres", "erro", err)
		return recusa("A agenda não respondeu; ofereça passar a conversa à equipe."), nil
	}
	return emJSON(livres)
}

// advogadoDoContato é o responsável pela pasta do cliente; sem pasta, sem advogado ou com erro, zero (o horário padrão).
func (t *Turno) advogadoDoContato(ctx context.Context, e *execucao) pgtype.UUID {
	id, err := db.New(t.Pool).AdvogadoDoContato(ctx, db.AdvogadoDoContatoParams{TenantID: e.tenant, ContatoID: e.c.ContatoID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		slog.WarnContext(ctx, "agente: advogado do contato", "erro", err)
	}
	return id
}

// marcar usa uma chave do turno: o retry do job devolve a mesma reunião.
// No ensaio responde como se marcasse, sem tocar a agenda nem gravar.
func (t *Turno) marcar(ctx context.Context, e *execucao, inicio time.Time) (ia.Resultado, error) {
	if e.ensaio {
		return emJSON(map[string]time.Time{"inicio": inicio})
	}
	r, err := t.Agenda.Marcar(ctx, agenda.PedidoMarcar{
		TenantID: e.tenant, ConversaID: e.conv, Inicio: inicio, Chave: chaveDoTurno(e.turno, "reuniao"),
	})
	if err != nil {
		slog.WarnContext(ctx, "agente: marcar reunião", "erro", err)
		return recusa("Não deu para marcar esse horário; leia os horários livres de novo."), nil
	}
	return emJSON(map[string]time.Time{"inicio": r.Inicio.Time, "fim": r.Fim.Time})
}

// ferramentasConhecidas são todas as que o modelo pode chamar, montadas uma vez.
var ferramentasConhecidas = slices.Concat(ferramentas, []ia.Ferramenta{consultarConhecimento, buscarLegislacao, trocarDeAgente})

// nomeConhecido: o nome vem do modelo; fora da lista, o registro e o log levam só "desconhecida".
func nomeConhecido(nome string) string {
	for _, f := range ferramentasConhecidas {
		if f.Nome == nome {
			return nome
		}
	}
	return ferramentaDesconhecida
}

func emJSON(v any) (ia.Resultado, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return ia.Resultado{}, fmt.Errorf("resultado da ferramenta: %w", err)
	}
	return ok(string(b)), nil
}

func ok(conteudo string) ia.Resultado { return ia.Resultado{Conteudo: conteudo} }

func recusa(conteudo string) ia.Resultado { return ia.Resultado{Conteudo: conteudo, Erro: true} }
