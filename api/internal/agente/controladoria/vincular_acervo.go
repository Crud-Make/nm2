package controladoria

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FonteAcervo é um arquivo do acervo importado (Drive, ClickUp ou enviado) que a pasta pode vincular.
type FonteAcervo struct {
	ID       string  `json:"id"`
	Nome     string  `json:"nome"`
	Origem   string  `json:"origem"`
	Cliente  *string `json:"clienteId"`
	Processo *string `json:"processoId"`
	Trecho   string  `json:"trecho"`
}

// acervoDaPasta é o que buscar_acervo_para_pasta devolve ao modelo.
type acervoDaPasta struct {
	Arquivos []FonteAcervo `json:"arquivos"`
	TemMais  bool          `json:"temMais"`
	pasta    pgtype.UUID
}

// AlvoDaConsulta diz ao registro para qual cliente se procurou (spec 116, item 13).
func (a acervoDaPasta) AlvoDaConsulta() (tipo, id string) {
	return equipe.AlvoCliente, a.pasta.String()
}

// ErrProcessamentoTravado é o cliente travado: os arquivos dele não se processam sem autorização expressa.
var ErrProcessamentoTravado = errors.New("processamento do cliente aguarda autorização")

// avisoTravado é o que o Caco responde quando o cliente está travado.
const avisoTravado = "O processamento deste cliente aguarda autorização do Dr. Carlos."

// Acervo é o que o agente usa para ligar arquivos do acervo à pasta (PR #635); o main liga à camada controladoria.
type Acervo interface {
	// BuscarAcervo devolve true quando há mais arquivos do que os devolvidos.
	BuscarAcervo(ctx context.Context, quem sessao.Identidade, cliente pgtype.UUID, q string) ([]FonteAcervo, bool, error)
	// VincularAcervo liga (desvincular=false) ou solta a fonte da pasta e registra a ação do Caco.
	VincularAcervo(ctx context.Context, quem sessao.Identidade, cliente, fonte, processo pgtype.UUID, desvincular bool) error
}

var (
	// BuscarAcervoParaPasta e VincularAcervoAPasta são as ferramentas x-agente da busca e do vínculo do acervo.
	BuscarAcervoParaPasta = novaFerramenta(1, "buscar_acervo_para_pasta",
		"Procura no acervo importado (Drive, ClickUp) os arquivos de um cliente por nome, pasta, CNJ ou texto, até 50; temMais quando há outros",
		`{"type":"object","additionalProperties":false,"required":["pastaId"],"properties":{
		"pastaId":{"type":"string","format":"uuid"},"q":{"type":"string","maxLength":200}}}`)
	VincularAcervoAPasta = novaFerramenta(3, "vincular_acervo_a_pasta",
		"Vincula (ou desvincula) um arquivo do acervo importado à pasta do cliente e, se vier, ao processo; só quando pedido, e só depois do aceite no cartão",
		`{"type":"object","additionalProperties":false,"required":["pastaId","fonteId"],"properties":{
		"pastaId":{"type":"string","format":"uuid"},"fonteId":{"type":"string","format":"uuid"},
		"processoId":{"type":"string","format":"uuid"},"desvincular":{"type":"boolean"}}}`)
)

const promptAcervo = `
Quando a pessoa pedir para vincular documentos do acervo (Drive, ClickUp) a um cliente: ache a pasta, use
buscar_acervo_para_pasta e vincule com vincular_acervo_a_pasta só os arquivos pedidos (processoId opcional); desvincular
só quando pedido. Nunca vincule por conta própria. Se a ferramenta disser que o processamento do cliente aguarda
autorização, não insista: repita o aviso à pessoa.`
