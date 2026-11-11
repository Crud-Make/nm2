package funil

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/back/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// maxTokensParecer segura os campos do item 23 com folga.
const maxTokensParecer = 1500

// Motivos que a tela mostra quando não há parecer (itens 28 e 29).
const (
	motivoParecerTeto     = "O limite de uso do mês foi atingido"
	motivoParecerSemChave = "A chave da IA não está cadastrada ou foi recusada. Confira em Configurações, Chaves."
	motivoParecerForaDoAr = "O provedor não respondeu a tempo. Tente de novo em alguns minutos."
	motivoParecerFormato  = "A resposta veio num formato inesperado. Tente de novo."
)

// instrucaoParecer é a intenção do item 24, sem público ou área fixos no código: eles vêm do cadastro (029).
const instrucaoParecer = `Você ajuda a equipe de um escritório a decidir o próximo passo com um contato, lendo a conversa dele.
Regras: português simples, sem juridiquês; não invente nada que não esteja na conversa; não dê parecer jurídico nem opine
sobre o mérito do caso. Os fatos marcados são apoio: se contradisserem a conversa, vale a conversa.
A mensagem sugerida: tom sóbrio; nunca prometa resultado, valor ou prazo de decisão; nada de promoção, oferta, urgência
forçada ou emoji de propaganda; não ofereça serviço a quem não pediu; acolha antes de pedir; no máximo 4 linhas; uma
pergunta por vez. Se não houver o que dizer, deixe a mensagem vazia.
Etapa sugerida: só uma das chaves listadas em "Etapas do escritório" no pedido (ou vazio se não souber).
Responda só com um JSON: {"resumo": "2 ou 3 frases", "emQuePe": "", "oQueFalta": "", "pontosDeAtencao": [""],
"etapaSugerida": {"chave": "", "porque": ""}, "dicas": ["2 ou 3"], "mensagemSugerida": "",
"quandoFalar": "agora|pode_esperar|nao_cobrar", "limitacao": "o que a leitura não alcança"}`

// etapaParecer é a etapa como o modelo devolve: só a chave e o porquê.
type etapaParecer struct {
	Chave  string `json:"chave"`
	Porque string `json:"porque"`
}

// conteudoParecer é o que se guarda em pareceres_contato.conteudo (item 23).
type conteudoParecer struct {
	Resumo           string        `json:"resumo"`
	EmQuePe          string        `json:"emQuePe"`
	OQueFalta        string        `json:"oQueFalta"`
	PontosDeAtencao  []string      `json:"pontosDeAtencao"`
	EtapaSugerida    *etapaParecer `json:"etapaSugerida"`
	Dicas            []string      `json:"dicas"`
	MensagemSugerida string        `json:"mensagemSugerida"`
	QuandoFalar      string        `json:"quandoFalar"`
	Limitacao        string        `json:"limitacao"`
}

// EtapaSugerida é a etapa do escritório que o parecer sugere (item 25).
type EtapaSugerida struct {
	EtapaID string `json:"etapaId"`
	Chave   string `json:"chave"`
	Rotulo  string `json:"rotulo"`
	Porque  string `json:"porque"`
}

// ParecerSaida é o parecer do schema ParecerContato.
type ParecerSaida struct {
	Resumo           string         `json:"resumo"`
	EmQuePe          string         `json:"emQuePe"`
	OQueFalta        string         `json:"oQueFalta"`
	PontosDeAtencao  []string       `json:"pontosDeAtencao"`
	EtapaSugerida    *EtapaSugerida `json:"etapaSugerida,omitempty"`
	Dicas            []string       `json:"dicas"`
	MensagemSugerida string         `json:"mensagemSugerida"`
	QuandoFalar      string         `json:"quandoFalar"`
	Limitacao        string         `json:"limitacao"`
}

// saida liga a etapa sugerida à etapa ativa do escritório; a que ele não tem ligada é descartada (item 25).
func (c conteudoParecer) saida(etapas []Etapa) *ParecerSaida {
	s := &ParecerSaida{Resumo: c.Resumo, EmQuePe: c.EmQuePe, OQueFalta: c.OQueFalta, PontosDeAtencao: naoNulo(c.PontosDeAtencao),
		Dicas: naoNulo(c.Dicas), MensagemSugerida: c.MensagemSugerida, QuandoFalar: c.QuandoFalar, Limitacao: c.Limitacao}
	if c.EtapaSugerida == nil {
		return s
	}
	for _, e := range etapas {
		if e.Ativa && e.Chave == c.EtapaSugerida.Chave {
			s.EtapaSugerida = &EtapaSugerida{EtapaID: e.ID, Chave: e.Chave, Rotulo: e.Rotulo, Porque: c.EtapaSugerida.Porque}
		}
	}
	return s
}

func naoNulo(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

// cabecaCadastro antecede o cadastro do agente de Atendimento na parte volátil do pedido.
const cabecaCadastro = "Sobre o escritório, o público e a área (cadastro do agente de Atendimento):\n"

// pedidoParecer monta as etapas ativas do escritório, a conversa (mais antiga primeiro) e os fatos; o cadastro, quando
// há, entra como contexto (itens 24 e 25).
func pedidoParecer(msgs []db.UltimasMensagensRow, fatos []db.FatosDoContatoRow, cadastro string, etapas []Etapa) ia.Pedido {
	var b strings.Builder
	b.WriteString("Etapas do escritório (chave: rótulo):\n")
	for _, e := range etapas {
		if e.Ativa {
			fmt.Fprintf(&b, "- %s: %s\n", e.Chave, e.Rotulo)
		}
	}
	b.WriteString("\nConversa:\n")
	for _, m := range msgs {
		quem := "Cliente"
		if m.Direcao == "saida" {
			quem = "Escritório"
		}
		fmt.Fprintf(&b, "[%s] %s: %s\n", m.EnviadaEm.Time.Format("02/01 15:04"), quem, m.Texto)
	}
	if len(fatos) > 0 {
		b.WriteString("\nFatos marcados (apoio):\n")
		for _, f := range fatos {
			fmt.Fprintf(&b, "- %s: %s\n", f.Tipo, f.Resumo)
		}
	}
	volatil := ""
	if c := strings.TrimSpace(cadastro); c != "" {
		volatil = cabecaCadastro + c
	}
	return ia.Pedido{Modelo: ia.ModeloRapido, Estavel: instrucaoParecer, Volatil: volatil, MaxTokens: maxTokensParecer,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: b.String()}}}
}

// lerParecer aceita só o JSON com resumo e quandoFalar válidos (cenário 29).
func lerParecer(texto string) (conteudoParecer, bool) {
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 || fim < ini {
		return conteudoParecer{}, false
	}
	var c conteudoParecer
	if json.Unmarshal([]byte(texto[ini:fim+1]), &c) != nil {
		return conteudoParecer{}, false
	}
	c.Resumo, c.MensagemSugerida = strings.TrimSpace(c.Resumo), strings.TrimSpace(c.MensagemSugerida)
	return c, c.Resumo != "" && slices.Contains([]string{"agora", "pode_esperar", "nao_cobrar"}, c.QuandoFalar)
}
