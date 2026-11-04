package agente

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Spec 045 (Thiago, 02/11/2026): ver_tarefa lê uma tarefa do escritório da conversa; de outro escritório não volta.
const (
	ferramentaVerTarefa     = "ver_tarefa"
	ferramentaListarTarefas = "listar_tarefas"
	paginaMaxima            = 1 << 20
)

var listarTarefas = ia.Ferramenta{
	Nome: ferramentaListarTarefas, Descricao: "Lê as tarefas do escritório por responsável, cliente, processo ou audiência",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{` +
		`"responsavelId":{"type":"string","format":"uuid"},"clienteId":{"type":"string","format":"uuid"},` +
		`"processoId":{"type":"string","format":"uuid"},"audienciaId":{"type":"string","format":"uuid"},` +
		`"status":{"type":"string","enum":["pendente","em_andamento","concluida"]},"fatal":{"type":"boolean"},` +
		`"pagina":{"type":"integer","minimum":1}}}`),
}

var verTarefa = ia.Ferramenta{
	Nome: ferramentaVerTarefa, Descricao: "Lê uma tarefa do escritório pelo id",
	Esquema: json.RawMessage(`{"type":"object","required":["id"],"additionalProperties":false,` +
		`"properties":{"id":{"type":"string","format":"uuid"}}}`),
}

// chamarTarefa é o elo das tarefas na cadeia de ferramentas; o resto segue para a audiência.
func (t *Turno) chamarTarefa(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	switch c.Nome {
	case ferramentaVerTarefa:
		return t.lerTarefa(ctx, e, c.Entrada)
	case ferramentaListarTarefas:
		return t.listarTarefas(ctx, e, c.Entrada)
	case ferramentaListarCandidatos, ferramentaCadastrarCandidato, ferramentaVerCandidato:
		return t.chamarCandidatos(ctx, e, c)
	case ferramentaListarLigacoes, ferramentaVerParecerLigacao:
		return t.chamarLigacoes(ctx, e, c)
	case ferramentaAgendarEntrevista, ferramentaConvidarEntrevista:
		return t.chamarEntrevistaAgenda(ctx, e, c)
	case ferramentaAvaliarEntrevista:
		return t.chamarAvaliacao(ctx, e, c.Entrada)
	case ferramentaLinkAgendamento:
		return t.gerarLink(ctx, e)
	case ferramentaCriarLinkUtm, ferramentaListarLinksUtm:
		return t.chamarLinksUtm(ctx, e, c)
	case ferramentaPainelEmpresarial:
		return t.lerPainel(ctx, e, c.Entrada)
	}
	return t.chamarAudiencia(ctx, e, c)
}

// lerTarefa usa o tenant da conversa: o id de outro escritório responde como inexistente.
func (t *Turno) lerTarefa(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var in struct{ ID string }
	var id pgtype.UUID
	if err := json.Unmarshal(entrada, &in); err != nil || id.Scan(in.ID) != nil {
		return recusa("Informe o id da tarefa."), nil
	}
	tf, err := tarefa.Ver(ctx, t.Pool, e.tenant, id)
	if errors.Is(err, tarefa.ErrNaoEncontrada) {
		return recusa("Tarefa não encontrada."), nil
	}
	if err != nil {
		slog.WarnContext(ctx, "agente: ver tarefa", "erro", err)
		return recusa("Não deu para ler a tarefa agora."), nil
	}
	return emJSON(tf)
}

type entradaListar struct {
	ResponsavelID, ClienteID, ProcessoID, AudienciaID, Status string
	Fatal                                                     *bool
	Pagina                                                    *int64
}

// filtros aplica as mesmas regras da rota (só "eu" fica de fora: o agente não tem usuário); inválido devolve false.
func (in entradaListar) filtros() (tarefa.Filtros, int32, bool) {
	var f tarefa.Filtros
	ok := uuidOpcional(in.ResponsavelID, &f.ResponsavelID) && uuidOpcional(in.ClienteID, &f.ClienteID) &&
		uuidOpcional(in.ProcessoID, &f.ProcessoID) && uuidOpcional(in.AudienciaID, &f.AudienciaID)
	if in.Status != "" {
		f.Status, ok = pgtype.Text{String: in.Status, Valid: true}, ok && tarefa.StatusValido(in.Status)
	}
	if in.Fatal != nil {
		f.Fatal = pgtype.Bool{Bool: *in.Fatal, Valid: true}
	}
	pagina := int64(1)
	if in.Pagina != nil {
		pagina, ok = *in.Pagina, ok && *in.Pagina >= 1 && *in.Pagina <= paginaMaxima
	}
	return f, int32(pagina), ok
}

func uuidOpcional(s string, destino *pgtype.UUID) bool { return s == "" || destino.Scan(s) == nil }

// listarTarefas devolve a página do escritório da conversa, até 50 por vez, como a rota.
func (t *Turno) listarTarefas(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var in entradaListar
	if err := json.Unmarshal(entrada, &in); err != nil {
		return recusa("Filtros das tarefas inválidos."), nil
	}
	f, pagina, ok := in.filtros()
	if !ok {
		return recusa("Filtros das tarefas inválidos."), nil
	}
	p, err := tarefa.Listar(ctx, t.Pool, e.tenant, f, pagina)
	if err != nil {
		slog.WarnContext(ctx, "agente: listar tarefas", "erro", err)
		return recusa("Não deu para ler as tarefas agora."), nil
	}
	return emJSON(p)
}
