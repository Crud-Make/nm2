// Package acervo é o agente do acervo interno no chat da equipe (spec 057): responde pela base de conhecimento do
// escritório (o histórico do ClickUp e os demais materiais), sempre citando o arquivo, e nunca finge consulta.
package acervo

import (
	"context"
	"encoding/json"
	"regexp"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const prompt = `Você é o agente do acervo interno do escritório. Responde pelo material da base: o histórico do
ClickUp (Espaços, Listas, tarefas, comentários e Docs), os documentos guardados na memória e os e-mails recebidos
(cada e-mail é um material "E-mail <data> · <assunto>").
Sempre use consultar_acervo antes de responder (com "cliente" quando a pergunta é sobre um cliente: nome, CPF ou CNJ), uma ou mais vezes com palavras diferentes se preciso.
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
		"pergunta":{"type":"string","minLength":1,"maxLength":1000},
		"cliente":{"type":"string","maxLength":200,"description":"nome, CPF ou CNJ quando a pergunta é sobre um cliente: busca só no material dele"}}}`),
}

// Trecho é o que a busca devolve: texto, nota e nome do arquivo.
type Trecho struct {
	Conteudo string  `json:"conteudo"`
	Nota     float64 `json:"nota"`
	Fonte    string  `json:"fonte"`
}

// Buscar devolve os trechos do tenant para a pergunta; com cliente (nome, CPF ou CNJ) ou pasta, só as fontes da
// pasta desse cliente quando ela é única (spec 077, item 2).
type Buscar func(ctx context.Context, tenant, pasta pgtype.UUID, cliente, pergunta string) ([]Trecho, error)

// maxTokens: o Dr. Carlos faz muitas perguntas de uma vez (Thiago, 16/12/2026: "ponha sem limite"); a API exige um teto.
const maxTokens = 16000

// SemAcervo é a resposta fixa quando nenhuma busca trouxe trecho: o modelo não responde com o que "sabe".
const SemAcervo = "Não encontrei isso no acervo. Confirme com quem cuida do assunto no escritório."

// credencial pega "senha: valor", "token=valor" e afins; o valor vira o marcador da sanitização do acervo.
var credencial = regexp.MustCompile(`(?i)\b(senha|password|pass|token|chave|login\s*/\s*senha|pin)(\s*(?:do|da|de)?\s*[\wÀ-ú]{0,20})?\s*[:=–-]\s*\S+`)

// semCredencial troca o valor de toda credencial do trecho antes de chegar ao modelo (guardrail, não só prompt).
func semCredencial(t string) string {
	return credencial.ReplaceAllString(t, "$1$2: [CREDENCIAL_REMOVIDA]")
}

// Agente busca no acervo e conversa pelo modelo.
type Agente struct {
	buscar Buscar
	modelo ia.Modelo
}

// New recebe a busca da base e o modelo da plataforma.
func New(b Buscar, m ia.Modelo) *Agente { return &Agente{buscar: b, modelo: m} }

// ResponderEquipe responde pela base do tenant de quem perguntou. Guardrail: sem nenhum trecho achado nas buscas
// desta resposta, o texto é SemAcervo, seja o que for que o modelo escreveu.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	achou := false
	pedido := equipe.Pedir(prompt, []ia.Ferramenta{ConsultarAcervo}, p)
	pedido.MaxTokens = maxTokens
	r, err := equipe.Rodar(ctx, a.modelo, pedido, func(ctx context.Context, c ia.Chamada) ia.Resultado {
		if c.Nome != ConsultarAcervo.Nome {
			return equipe.Recusar(ctx, equipe.Desconhecida, p.Quem.TenantID, "Ferramenta desconhecida.")
		}
		var e struct{ Pergunta, Cliente string }
		if json.Unmarshal(c.Entrada, &e) != nil || e.Pergunta == "" || utf8.RuneCountInString(e.Pergunta) > 1000 {
			return equipe.Recusar(ctx, c.Nome, p.Quem.TenantID, "Informe a pergunta, até 1000 caracteres.")
		}
		ts, err := a.buscar(ctx, p.Quem.TenantID, p.ClienteID, e.Cliente, e.Pergunta)
		for i := range ts {
			ts[i].Conteudo = semCredencial(ts[i].Conteudo)
		}
		achou = achou || (err == nil && len(ts) > 0)
		return equipe.Devolver(ctx, c.Nome, p.Quem.TenantID, ts, err, "Não consegui consultar o acervo agora; diga isso à pessoa.")
	})
	if err == nil && !achou {
		r.Texto = SemAcervo
	}
	return r, err
}
