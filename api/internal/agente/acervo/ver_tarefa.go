package acervo

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// VerTarefaClickUp lê uma tarefa pelo ID do ClickUp ou do NM, com filtro exato no banco e sem embedding (spec 091, 3ª
// rodada, item 3, e spec 115, item 14c); a busca por significado (consultar_acervo) continua para a pesquisa ampla.
var VerTarefaClickUp = ia.Ferramenta{
	Nivel: 1,
	Nome:  "ver_tarefa_clickup",
	Descricao: "Lê UMA tarefa pelo ID, completa e exata: metadados, datas, etiquetas, campos, a tarefa de cima, as dependências, os " +
		"checklists, as subtarefas de todos os níveis, todos os comentários (o de subtarefa diz de qual é), anexos, histórico das " +
		"alterações (quem mudou o quê, de → para, e quem entrou e saiu de responsável) e, na que veio do ClickUp, o texto do " +
		"acervo. O que termina em DeFora é quantos não couberam; importadaEm é quando ela entrou no NM, sem a data de criação. " +
		"Aceita o ID do ClickUp e o da tarefa no NM. Use sempre que a pergunta trouxer o ID de uma tarefa ou pedir o histórico " +
		"completo dela.",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["id"],"properties":{
		"id":{"type":"string","minLength":1,"maxLength":40,"description":"ID da tarefa no ClickUp, ex. 86adx58y4, ou no NM, o que vem depois de aberto= no link"}}}`),
}

// TarefaPorIDBase lê a tarefa pelo ID do ClickUp ou do NM (a do NM, se quem pede a vê, e o texto do acervo), já
// mascarada; devolve ErrTarefaNaoEncontrada quando nenhum dos dois a tem.
type TarefaPorIDBase func(ctx context.Context, quem sessao.Identidade, id string) (any, error)

// ErrTarefaNaoEncontrada é o ID que não está no NM nem no acervo do tenant.
var ErrTarefaNaoEncontrada = errors.New("acervo: tarefa não encontrada no NM nem no acervo")

// ErrTarefaTravada é a tarefa de cliente com processamento travado, pedida por quem não é da direção.
var ErrTarefaTravada = errors.New("acervo: tarefa de cliente com processamento travado")

// ErrTarefaSemAcesso é a tarefa que só está em fonte de área que quem pede não tem (spec 092, regra 1).
var ErrTarefaSemAcesso = errors.New("acervo: tarefa só em fonte sem acesso")

// idDeTarefa é o ID do ClickUp como o marcador do export o aceita (controladoria/clickup_ler.go:21), até 40 caracteres; o
// UUID da tarefa do NM também cabe.
var idDeTarefa = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

const (
	// limiteVerTarefa cabe no laço do chat (equipe.Timeout): são só leituras no banco.
	limiteVerTarefa = 20 * time.Second
	naoLeuTarefa    = "Não consegui ler a tarefa agora; diga isso à pessoa."
)

// chamarVerTarefa roda ver_tarefa_clickup com a identidade de quem pergunta; ok diz se a tarefa veio (conta como material
// achado). O ID que não existe volta dito assim, nunca inventado.
func chamarVerTarefa(ctx context.Context, base TarefaPorIDBase, c ia.Chamada, p equipe.Pedido) (ia.Resultado, bool) {
	t := p.Quem.TenantID
	var e struct{ ID string }
	if json.Unmarshal(c.Entrada, &e) != nil {
		return equipe.Recusar(ctx, c.Nome, t, "Informe o ID da tarefa, do ClickUp ou do NM."), false
	}
	id := strings.TrimPrefix(strings.TrimSpace(e.ID), "#") // o ClickUp mostra o ID como #86adx58y4
	if !idDeTarefa.MatchString(id) {
		return equipe.Recusar(ctx, c.Nome, t, "Informe só o ID da tarefa (letras, dígitos, - ou _, até 40): o do ClickUp, ex. 86adx58y4, ou o do NM, que vem depois de aberto= no link."), false
	}
	ctx, cancelar := context.WithTimeout(ctx, limiteVerTarefa)
	defer cancelar()
	r, err := base(daDirecao(ctx, p.Quem), p.Quem, id) // o texto do acervo só das fontes que quem pede vê (spec 092)
	if errors.Is(err, ErrTarefaSemAcesso) {            // nada do conteúdo nem da fonte
		equipe.Negar(ctx, c.Nome, equipe.MotivoSemAcesso, nil)
		return ia.Resultado{Conteudo: "Sem acesso: a tarefa " + id + " está em material de uma área que você não tem ou de um cliente com processamento travado.", Erro: true}, false
	}
	if errors.Is(err, ErrTarefaTravada) {
		equipe.Negar(ctx, c.Nome, equipe.MotivoSemAcesso, nil)
		return ia.Resultado{Conteudo: "A tarefa " + id + " é de um cliente com processamento travado: o histórico dela é só da direção. Diga isso; não diga que ela não existe.", Erro: true}, false
	}
	if errors.Is(err, ErrTarefaNaoEncontrada) {
		naoAchada := map[string]string{"id": id, "resultado": "tarefa " + id + " não encontrada no NM nem no acervo"}
		return equipe.Devolver(ctx, c.Nome, t, naoAchada, nil, ""), false
	}
	return equipe.DevolverConteudo(ctx, c.Nome, t, "tarefa "+id, r, err, naoLeuTarefa), err == nil
}

// ComTarefaPorID liga ver_tarefa_clickup.
func (a *Agente) ComTarefaPorID(f TarefaPorIDBase) *Agente { a.tarefaPorID = f; return a }
