package conversa

import (
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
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
	JanelaAbertaAte  *time.Time  `json:"janelaAbertaAte,omitempty"`
	ClienteBloqueado bool        `json:"clienteBloqueado"`
	Origem           string      `json:"origem,omitempty"`
	Etiquetas        []string    `json:"etiquetas"`
	TipoContato      string      `json:"tipoContato"`
	Parada           *paradaJSON `json:"parada,omitempty"`
	Agente           *pessoaJSON `json:"agente,omitempty"` // o agente criado; ausente = Atendimento geral (spec 029)
	Marcas
}

// paradaJSON é o campo parada do ConversaResumo; ausente quando a conversa está em dia.
type paradaJSON struct {
	Faixa  string    `json:"faixa"`
	Desde  time.Time `json:"desde"`
	Vez    string    `json:"vez"`
	Motivo string    `json:"motivo"`
}

type contatoJSON struct {
	ID       string `json:"id"`
	Nome     string `json:"nome"`
	Telefone string `json:"telefone,omitempty"`
	CPFFinal string `json:"cpfFinal,omitempty"`
}

type pessoaJSON struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// mensagemJSON é o schema Mensagem do contrato.
type mensagemJSON struct {
	ID        string     `json:"id"`
	Direcao   string     `json:"direcao"`
	Autor     string     `json:"autor,omitempty"`
	AutorNome string     `json:"autorNome,omitempty"`
	Tipo      string     `json:"tipo"`
	Texto     string     `json:"texto,omitempty"`
	Reacao    string     `json:"reacao,omitempty"`
	Status    string     `json:"status"`
	Erro      string     `json:"erro,omitempty"`
	Midia     *midiaJSON `json:"midia,omitempty"`
	EnviadaEm time.Time  `json:"enviadaEm"`
}

// midiaJSON é o schema Midia do contrato.
type midiaJSON struct {
	Disponivel  bool   `json:"disponivel"`
	Mime        string `json:"mime"`
	Tamanho     int64  `json:"tamanho"`
	NomeArquivo string `json:"nomeArquivo,omitempty"`
	Legenda     string `json:"legenda,omitempty"`
	Voz         bool   `json:"voz,omitempty"`
}

var nomeSemContato = map[string]string{"whatsapp": "Cliente do WhatsApp", "instagram": "Cliente do Instagram", "evolution": "Cliente do WhatsApp"}

// paraJSON monta a linha da caixa; nomes traz quem assumiu, lido antes numa consulta só.
func (c Resumo) paraJSON(nomes map[pgtype.UUID]string) conversaJSON {
	j := conversaJSON{
		ID: c.ID.String(), Canal: c.Canal, Previa: c.Previa, UltimaMensagemEm: c.UltimaMensagemEm,
		NaoLidas: c.NaoLidas, Atendimento: c.Atendimento, Motivo: c.Motivo, ClienteBloqueado: c.ClienteBloqueado, Origem: c.Origem,
		Contato: contatoJSON{ID: c.ContatoID.String(), Nome: c.ContatoNome, CPFFinal: c.ContatoCPFFinal}, Etiquetas: semNil(c.Etiquetas),
		TipoContato: c.TipoContato, Marcas: c.Marcas,
	}
	if c.AgenteID.Valid {
		j.Agente = &pessoaJSON{ID: c.AgenteID.String(), Nome: c.AgenteNome}
	}
	if c.Parada != nil {
		j.Parada = &paradaJSON{Faixa: c.Parada.Faixa, Desde: c.Parada.Desde, Vez: c.Parada.Vez, Motivo: c.Parada.Motivo}
	}
	if j.Contato.Nome == "" {
		j.Contato.Nome = nomeSemContato[c.Canal]
	}
	if c.Canal == "whatsapp" || c.Canal == "evolution" { // no Instagram o id externo é o IGSID, que não diz nada a ninguém
		j.Contato.Telefone = c.ContatoIDExterno
	}
	if !c.AguardandoDesde.IsZero() {
		j.AguardandoDesde = &c.AguardandoDesde
	}
	if c.AssumidaPor.Valid {
		j.AssumidaPor = &pessoaJSON{ID: c.AssumidaPor.String(), Nome: nomes[c.AssumidaPor]}
	}
	if !c.JanelaAbertaAte.IsZero() {
		j.JanelaAbertaAte = &c.JanelaAbertaAte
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

// statusDoContrato: na fila não tem nome no contrato; a tela a vê como enviando.
var statusDoContrato = map[string]string{
	"recebida": "recebida", "na_fila": "enviando", "enviando": "enviando", "enviada": "enviada",
	"entregue": "entregue", "lida": "lida", "tocada": "tocada", "falhou": "falhou",
}

// paraJSON monta a mensagem; nomes e midias vêm lidos antes, numa consulta só por página.
func (m Item) paraJSON(nomes map[pgtype.UUID]string, midias map[pgtype.UUID]midia.Info) mensagemJSON {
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
	if j.Status == string(Falhou) {
		j.Erro = m.motivo()
	}
	if i, ok := midias[m.ID]; ok {
		j.Midia = &midiaJSON{Disponivel: i.Disponivel, Mime: i.Mime, Tamanho: i.Tamanho,
			NomeArquivo: i.NomeArquivo, Legenda: i.Legenda, Voz: i.Voz}
	}
	return j
}

// motivo: o nosso envio grava a frase; o failed do webhook só traz o código.
func (m Item) motivo() string {
	if m.ErroMotivo != "" {
		return m.ErroMotivo
	}
	return meta.Motivo(m.ErroCodigo)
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
