package conversa

import (
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// conversaJSON é o schema ConversaResumo do contrato.
type conversaJSON struct {
	ID               string      `json:"id"`
	Canal            string      `json:"canal"`
	Contato          contatoJSON `json:"contato"`
	Previa           string      `json:"previa"`
	UltimaMensagemEm time.Time   `json:"ultimaMensagemEm"`
	NaoLidas         int32       `json:"naoLidas"`
	Atendimento      string      `json:"atendimento"`
	Motivo           string      `json:"motivo,omitempty"`
	AguardandoDesde  *time.Time  `json:"aguardandoDesde,omitempty"`
	AssumidaPor      *pessoaJSON `json:"assumidaPor,omitempty"`
}

type contatoJSON struct {
	ID       string `json:"id"`
	Nome     string `json:"nome"`
	Telefone string `json:"telefone,omitempty"`
}

type pessoaJSON struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// mensagemJSON é o schema Mensagem do contrato.
type mensagemJSON struct {
	ID        string    `json:"id"`
	Direcao   string    `json:"direcao"`
	Autor     string    `json:"autor,omitempty"`
	AutorNome string    `json:"autorNome,omitempty"`
	Tipo      string    `json:"tipo"`
	Texto     string    `json:"texto,omitempty"`
	Reacao    string    `json:"reacao,omitempty"`
	Status    string    `json:"status"`
	EnviadaEm time.Time `json:"enviadaEm"`
}

var nomeSemContato = map[string]string{"whatsapp": "Cliente do WhatsApp", "instagram": "Cliente do Instagram"}

// paraJSON monta a linha da caixa; nomes traz quem assumiu, lido antes numa consulta só.
func (c Resumo) paraJSON(nomes map[pgtype.UUID]string) conversaJSON {
	j := conversaJSON{
		ID: c.ID.String(), Canal: c.Canal, Previa: c.Previa, UltimaMensagemEm: c.UltimaMensagemEm,
		NaoLidas: c.NaoLidas, Atendimento: c.Atendimento, Motivo: c.Motivo,
		Contato: contatoJSON{ID: c.ContatoID.String(), Nome: c.ContatoNome},
	}
	if j.Contato.Nome == "" {
		j.Contato.Nome = nomeSemContato[c.Canal]
	}
	if c.Canal == "whatsapp" { // no Instagram o id externo é o IGSID, que não diz nada a ninguém
		j.Contato.Telefone = c.ContatoIDExterno
	}
	if !c.AguardandoDesde.IsZero() {
		j.AguardandoDesde = &c.AguardandoDesde
	}
	if c.AssumidaPor.Valid {
		j.AssumidaPor = &pessoaJSON{ID: c.AssumidaPor.String(), Nome: nomes[c.AssumidaPor]}
	}
	return j
}

// tiposDoContrato traduz o tipo gravado pela 001 para o do contrato; o que não está aqui vira nao_suportada.
var tiposDoContrato = map[string]string{
	"text": "texto", "image": "imagem", "audio": "audio", "video": "video", "document": "documento",
	"sticker": "figurinha", "location": "localizacao", "story_mention": "story_mencao",
	"apagada": "apagada", "midia_temporaria": "midia_temporaria",
}

var direcoesDoContrato = map[string]string{"entrada": "recebida", "saida": "enviada"}

// statusDoContrato: na fila e enviando ainda não têm nome no contrato; a tela os vê como enviada.
var statusDoContrato = map[string]string{
	"recebida": "recebida", "na_fila": "enviada", "enviando": "enviada", "enviada": "enviada",
	"entregue": "entregue", "lida": "lida", "falhou": "falhou",
}

// paraJSON monta a mensagem; nomes traz quem enviou, lido antes numa consulta só.
func (m Item) paraJSON(nomes map[pgtype.UUID]string) mensagemJSON {
	j := mensagemJSON{
		ID: m.ID.String(), Direcao: direcoesDoContrato[m.Direcao], Autor: m.Autor, Reacao: m.Reacao,
		Tipo: tiposDoContrato[m.Tipo], Status: statusDoContrato[m.Status], EnviadaEm: m.EnviadaEm,
	}
	if j.Tipo == "" {
		j.Tipo = "nao_suportada"
	}
	if j.Tipo == "texto" {
		j.Texto = textoDe(m.Conteudo)
	}
	if m.EnviadaPor.Valid {
		j.AutorNome = nomes[m.EnviadaPor]
	}
	return j
}

// textoDe acha o texto no corpo cru da Meta: "text.body" no WhatsApp, "text" no Instagram.
func textoDe(conteudo []byte) string {
	var corpo struct {
		Text json.RawMessage `json:"text"`
	}
	if json.Unmarshal(conteudo, &corpo) != nil {
		return ""
	}
	var instagram string
	if json.Unmarshal(corpo.Text, &instagram) == nil {
		return instagram
	}
	var whatsapp struct {
		Body string `json:"body"`
	}
	_ = json.Unmarshal(corpo.Text, &whatsapp) // sem body, texto vazio
	return whatsapp.Body
}
