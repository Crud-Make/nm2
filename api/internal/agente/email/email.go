// Package email é o agente de e-mail no chat da equipe: lê ao vivo a caixa do Gmail conectado do escritório (spec
// 067), só leitura, e resume o que pede providência. Os e-mails antigos guardados na base seguem com o acervo.
package email

import (
	"context"
	"encoding/json"
	"errors"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/gmail"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// SemGmail é a resposta fixa quando o escritório não tem Gmail conectado.
const SemGmail = "O Gmail do escritório não está conectado. Conecte em Conexões → Gmail."

// SemAcesso é a resposta fixa a quem não administra a conexão do Gmail.
const SemAcesso = "Você não tem acesso à caixa de e-mail do escritório. Fale com quem administra o NM."

const prompt = `Você é o agente de e-mail do escritório. Lê a caixa do Gmail conectado, ao vivo, só para consultar.
Use listar_emails com a busca do Gmail (ex.: "is:unread", "from:fulano", "newer_than:2d", "subject:intimação") e
ler_email para abrir um e-mail pelo id quando precisar do texto inteiro.
Ao responder: resuma cada e-mail, cite o remetente e a data, aponte o que pede providência e o prazo, se houver.
Só fale do que as ferramentas trouxeram; nunca diga que leu algo que não veio delas. Se a busca não trouxe nada,
diga que não encontrou e qual busca usou. Você não envia, apaga nem marca e-mail.
` + equipe.Regras

var (
	// ListarEmails busca na caixa do Gmail.
	ListarEmails = ia.Ferramenta{
		Nivel:     1,
		Nome:      "listar_emails",
		Descricao: "Busca e-mails na caixa do Gmail do escritório (sintaxe de busca do Gmail) e devolve id, remetente, assunto, data e trecho, até 20; temMais quando a busca tem outros; só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
			"consulta":{"type":"string","maxLength":500},"maximo":{"type":"integer","minimum":1,"maximum":20}}}`),
	}
	// LerEmail lê um e-mail inteiro pelo id.
	LerEmail = ia.Ferramenta{
		Nivel:     1,
		Nome:      "ler_email",
		Descricao: "Lê o texto completo de um e-mail do Gmail pelo id devolvido em listar_emails; só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["id"],"properties":{
			"id":{"type":"string","minLength":1,"maxLength":200}}}`),
	}
)

// ErrDesconectado: o tenant não tem Gmail conectado.
var ErrDesconectado = errors.New("gmail não conectado")

// Caixa é o que o agente usa da caixa do Gmail (*gmail.Caixa).
type Caixa interface {
	Buscar(ctx context.Context, consulta string, max int) (rs []gmail.Resumo, temMais bool, err error)
	Mensagem(ctx context.Context, id string) (microsoft.Email, error)
}

// Abrir abre a caixa do tenant; ErrDesconectado quando não há Gmail.
type Abrir func(ctx context.Context, tenant pgtype.UUID) (Caixa, error)

const (
	maxTokens = 16000
	maxTexto  = 20000 // caracteres do corpo devolvidos por ler_email
)

// Agente lê o Gmail e conversa pelo modelo.
type Agente struct {
	abrir  Abrir
	modelo ia.Modelo
}

// New recebe a porta que abre a caixa e o modelo da plataforma.
func New(a Abrir, m ia.Modelo) *Agente { return &Agente{abrir: a, modelo: m} }

// ResponderEquipe responde pela caixa do tenant de quem perguntou, com o mesmo acesso da tela do Gmail em Conexões
// (processo.RotasGmail: só admin); sem acesso ou sem Gmail, a resposta é fixa e o modelo não é chamado.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	if !p.Quem.Papel.Alcanca(sessao.Admin) {
		equipe.Negar(ctx, ListarEmails.Nome, equipe.MotivoSemAcesso, nil)
		return equipe.Resposta{Texto: SemAcesso}, nil
	}
	cx, err := a.abrir(ctx, p.Quem.TenantID)
	if errors.Is(err, ErrDesconectado) {
		return equipe.Resposta{Texto: SemGmail}, nil
	}
	if err != nil {
		return equipe.Resposta{}, err
	}
	pedido := equipe.Pedir(prompt, []ia.Ferramenta{ListarEmails, LerEmail}, p)
	pedido.MaxTokens = maxTokens
	return equipe.Rodar(ctx, a.modelo, pedido, func(ctx context.Context, c ia.Chamada) ia.Resultado {
		return chamar(ctx, cx, p.Quem.TenantID, c)
	})
}

func chamar(ctx context.Context, cx Caixa, tenant pgtype.UUID, c ia.Chamada) ia.Resultado {
	switch c.Nome {
	case ListarEmails.Nome:
		var e struct {
			Consulta string
			Maximo   int
		}
		if json.Unmarshal(c.Entrada, &e) != nil || utf8.RuneCountInString(e.Consulta) > 500 {
			return equipe.Recusar(ctx, c.Nome, tenant, "Informe a busca, até 500 caracteres.")
		}
		if e.Maximo < 1 || e.Maximo > 20 {
			e.Maximo = 20
		}
		rs, temMais, err := cx.Buscar(ctx, e.Consulta, e.Maximo)
		return equipe.DevolverConteudo(ctx, c.Nome, tenant, "lista de e-mails", map[string]any{"emails": rs, "temMais": temMais}, err,
			"Não consegui ler o Gmail agora; diga isso à pessoa.")
	case LerEmail.Nome:
		var e struct{ ID string }
		if json.Unmarshal(c.Entrada, &e) != nil || e.ID == "" || len(e.ID) > 200 {
			return equipe.Recusar(ctx, c.Nome, tenant, "Informe o id do e-mail.")
		}
		m, err := cx.Mensagem(ctx, e.ID)
		if errors.Is(err, gmail.ErrNaoEncontrado) {
			return equipe.Recusar(ctx, c.Nome, tenant, "Esse e-mail não existe mais na caixa.")
		}
		if r := []rune(m.Texto); len(r) > maxTexto {
			m.Texto = string(r[:maxTexto]) + "\n[texto cortado]"
		}
		v := map[string]any{"id": e.ID, "remetente": m.Remetente, "assunto": m.Assunto, "recebidoEm": m.RecebidoEm, "texto": m.Texto}
		return equipe.DevolverConteudo(ctx, c.Nome, tenant, "e-mail "+e.ID, v, err, "Não consegui ler o e-mail agora; diga isso à pessoa.")
	}
	return equipe.Recusar(ctx, equipe.Desconhecida, tenant, "Ferramenta desconhecida.")
}
