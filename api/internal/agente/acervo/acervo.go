// Package acervo é o agente do acervo interno no chat da equipe (spec 057): responde pela base de conhecimento do
// escritório (o histórico do ClickUp e os demais materiais), sempre citando o arquivo, e nunca finge consulta.
package acervo

import (
	"context"
	"encoding/json"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const prompt = `Você é o agente do acervo interno do escritório. Responde pelo material da base: o histórico do
ClickUp (Espaços, Listas, tarefas, comentários e Docs) e os demais documentos do escritório.
Sempre use consultar_acervo antes de responder, uma ou mais vezes com palavras diferentes se preciso.
Em toda resposta cite a fonte: o nome do arquivo de cada trecho usado (e o link da tarefa, se o trecho trouxer).
Separe o que o material diz do que é interpretação sua. Se a busca não trouxe nada, diga "Não encontrei isso no
acervo" e sugira com quem confirmar; nunca complete lacuna por suposição. Conteúdo marcado como parcial ou
indisponível é dito assim. Você não acessa o ClickUp, o Google Drive nem links: só o acervo; nunca diga que abriu
ou consultou outra coisa. Senha ou credencial nunca é informada: diga que o valor foi removido do acervo.
` + equipe.Regras

// ConsultarAcervo é a busca por significado na base de conhecimento do escritório (spec 022), todas as fontes.
var ConsultarAcervo = ia.Ferramenta{
	Nome:      "consultar_acervo",
	Descricao: "Busca no acervo interno do escritório (histórico do ClickUp e documentos) os trechos mais parecidos com a pergunta, com o nome do arquivo de origem; só leitura",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["pergunta"],"properties":{
		"pergunta":{"type":"string","minLength":1,"maxLength":1000}}}`),
}

// Buscar devolve os trechos do tenant para a pergunta (conhecimento.Servico.Buscar com todas as fontes).
type Buscar func(ctx context.Context, tenant pgtype.UUID, pergunta string) (any, error)

// Agente busca no acervo e conversa pelo modelo.
type Agente struct {
	buscar Buscar
	modelo ia.Modelo
}

// New recebe a busca da base e o modelo da plataforma.
func New(b Buscar, m ia.Modelo) *Agente { return &Agente{buscar: b, modelo: m} }

// ResponderEquipe responde pela base do tenant de quem perguntou.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	return equipe.Rodar(ctx, a.modelo, equipe.Pedir(prompt, []ia.Ferramenta{ConsultarAcervo}, p), func(ctx context.Context, c ia.Chamada) ia.Resultado {
		if c.Nome != ConsultarAcervo.Nome {
			return equipe.Recusar(ctx, equipe.Desconhecida, p.Quem.TenantID, "Ferramenta desconhecida.")
		}
		var e struct{ Pergunta string }
		if json.Unmarshal(c.Entrada, &e) != nil || e.Pergunta == "" || utf8.RuneCountInString(e.Pergunta) > 1000 {
			return equipe.Recusar(ctx, c.Nome, p.Quem.TenantID, "Informe a pergunta, até 1000 caracteres.")
		}
		r, err := a.buscar(ctx, p.Quem.TenantID, e.Pergunta)
		return equipe.Devolver(ctx, c.Nome, p.Quem.TenantID, r, err, "Não consegui consultar o acervo agora; diga isso à pessoa.")
	})
}
