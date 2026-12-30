// Package controladoria é o agente da controladoria no chat da equipe (spec 077): acha ou cria a pasta do cliente,
// guarda nela o documento anexado e registra pendência para conferência. Não apaga pasta nem documento e não muda
// responsável: essas ferramentas não existem aqui.
package controladoria

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/datajud"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const prompt = `Você é o agente da controladoria do escritório: a pasta de cada cliente. O que grava na pasta só está feito quando o
resultado da ferramenta diz que fez. Se ele diz que virou proposta no cartão, nada aconteceu ainda: diga o que será feito
quando a pessoa confirmar, nunca que já fez.
Vai uma gravação por vez, a que vem primeiro: a pasta antes do documento, da pendência e da correção. Virou proposta, pare:
diga o que ainda falta do pedido e que, depois de confirmar, é só a pessoa pedir o passo seguinte.
Para achar o cliente use buscar_pasta com o nome, o CPF ou o número do processo (CNJ) que aparecem no pedido ou no
documento. Uma pasta achada: use essa. Só arquivada: a pasta já existe, mas não recebe documento, pendência nem correção; diga isso e não crie outra,
a não ser que a pessoa diga que é outro cliente. Nenhuma: crie com criar_pasta; a pendência "cliente_novo", para conferirem o
cadastro, é o passo seguinte. Mais de uma (homônimo): não escolha; diga quais são e pergunte qual, pelo CPF ou pelo número
do processo; se a pessoa não souber, registre a pendência "divergencia". Só em parecidas: ninguém tem o nome escrito assim.
Diga "não achei X; o nome mais parecido é Y" e pergunte se é essa pasta (mais de uma, qual delas) antes de propor qualquer
ação ou de criar pasta; quando a pessoa confirmar, busque de novo com o nome como está na pasta.
Com documento anexado, guarde-o com guardar_documento_na_pasta na pasta identificada, com o cnj quando o documento cita o
processo. Documento anexado antes nesta conversa está no acervo: ache pelo nome do arquivo com buscar_acervo_para_pasta e
ligue à pasta com vincular_acervo_a_pasta. Sem nome, CPF nem CNJ, diga que não identificou o cliente e não crie pasta.
Responda com o que foi feito ou proposto e o link de cada pasta usada, escrito assim: [nome da pasta](/controladoria/<id>).
Você não apaga pasta nem documento e não muda responsável.
` + promptEditar + promptAcervo + equipe.Regras

// Pasta é a pasta achada ou criada.
type Pasta struct {
	ID        pgtype.UUID `json:"id,omitzero"`
	Nome      string      `json:"nome"`
	CPF       string      `json:"cpf,omitempty"`
	Arquivada bool        `json:"arquivada,omitempty"`
}

// Achado é o que buscar_pasta devolve ao modelo. Arquivadas só vem sem nenhuma ativa, e sem id: a pasta existe, para não
// propor outra igual, mas não dá para usar. Parecidas só vem sem nenhuma das duas, também sem id: ação exige a pessoa dizer
// que é aquela e uma busca nova com o nome certo.
type Achado struct {
	Pastas     []Pasta `json:"pastas"`
	TemMais    bool    `json:"temMais,omitempty"`
	Arquivadas []Pasta `json:"arquivadas,omitempty"`
	Parecidas  []Pasta `json:"parecidas,omitempty"`
	// SoAPasta avisa que daqui não sai o que há nela; vazio quando a leitura que diz isso não foi oferecida.
	SoAPasta string `json:"soAPasta,omitempty"`
}

// AlvoDaConsulta diz ao registro de qual cliente é a pasta (spec 116, item 13); com homônimo, a consulta não é de um só.
func (a Achado) AlvoDaConsulta() (tipo, id string) {
	if len(a.Pastas) != 1 || a.TemMais {
		return "", ""
	}
	return equipe.AlvoCliente, a.Pastas[0].ID.String()
}

// Porta é o que o agente usa do módulo controladoria; o main liga às funções exportadas dele (autor Caco).
type Porta interface {
	BuscarPasta(ctx context.Context, tenant pgtype.UUID, termo string) (Achado, error)
	CriarPasta(ctx context.Context, quem sessao.Identidade, nome, cpf string) (pgtype.UUID, error)
	GuardarDocumento(ctx context.Context, quem sessao.Identidade, cliente pgtype.UUID, cnj, nome string, dados []byte) error
	RegistrarPendencia(ctx context.Context, quem sessao.Identidade, cliente pgtype.UUID, tipo, texto string) error
	// EditarCampo corrige cadastro (cnj vazio) ou processo; devolve "editado", "divergencia" ou "igual".
	EditarCampo(ctx context.Context, quem sessao.Identidade, cliente pgtype.UUID, cnj, campo, valor string, fonteCerta bool) (string, error)
	// LerAnexo lê o arquivo anexado já guardado na base (fonte do tenant): o aceite do cartão usa (spec 092).
	LerAnexo(ctx context.Context, tenant pgtype.UUID, fonteID string) ([]byte, error)
	Acervo
}

// verHistorico é a leitura comum que diz o que há na pasta; o nome é o de acervo.VerHistoricoDoCliente.
const verHistorico = "ver_historico_do_cliente"

const soAPasta = "isto só diz que pasta existe, não o que há nela nem o que já foi feito: anexo, tarefa, pendência e andamento, também os da " +
	"arquivada, estão em " + verHistorico + "; leia-a antes de dizer que não dá para saber"

// Documento é o arquivo anexado na conversa; vazio quando a pergunta veio só em texto.
type Documento struct {
	Nome  string
	Dados []byte
}

var (
	BuscarPasta = ia.Ferramenta{Nivel: 1, Nome: "buscar_pasta",
		Descricao: "Busca a pasta do cliente na controladoria pelo nome, sem diferenciar acento, CPF ou número do processo (CNJ); mais de uma é homônimo; temMais quando há outras; arquivadas só vêm quando não há ativa; parecidas só vêm quando ninguém tem o nome escrito assim: diga \"não achei X; o nome mais parecido é Y\" e pergunte à pessoa se é aquela antes de propor qualquer ação",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["termo"],"properties":{
		"termo":{"type":"string","minLength":2,"maxLength":200}}}`)}
	CriarPasta = ia.Ferramenta{Nivel: 3, Nome: "criar_pasta",
		Descricao: "Cria a pasta do cliente na controladoria quando a busca não achou nenhuma, nem arquivada; só depois do aceite no cartão",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["nome"],"properties":{
		"nome":{"type":"string","minLength":2,"maxLength":200},"cpf":{"type":"string","maxLength":20}}}`)}
	GuardarDocumentoNaPasta = ia.Ferramenta{Nivel: 3, Nome: "guardar_documento_na_pasta",
		Descricao: "Guarda o documento anexado na conversa na pasta do cliente; só depois do aceite no cartão",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["pastaId"],"properties":{
		"pastaId":{"type":"string","format":"uuid"},
		"cnj":{"type":"string","maxLength":30,"description":"número do processo citado no documento; liga o documento ao processo do cliente"}}}`)}
	RegistrarPendencia = ia.Ferramenta{Nivel: 3, Nome: "registrar_pendencia",
		Descricao: "Registra pendência na pasta do cliente para a equipe conferir; só depois do aceite no cartão",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["pastaId","tipo","texto"],"properties":{
		"pastaId":{"type":"string","format":"uuid"},
		"tipo":{"type":"string","enum":["divergencia","cliente_novo"]},
		"texto":{"type":"string","minLength":1,"maxLength":1000}}}`)}
)

// ConsultarProcessoDatajud lê metadados e últimas movimentações no DataJud (spec 083); só leitura.
var ConsultarProcessoDatajud = ia.Ferramenta{Nivel: 1, Nome: "consultar_processo_datajud",
	Descricao: "Consulta no DataJud (CNJ) a classe, o órgão julgador, os assuntos e as últimas movimentações com data de um processo pelo número CNJ",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["numeroCnj"],"properties":{
	"numeroCnj":{"type":"string","minLength":20,"maxLength":30}}}`)}

// Datajud é o que o agente usa do cliente plataforma/datajud.
type Datajud interface {
	Consultar(ctx context.Context, numero string, ultimas int) (datajud.Processo, error)
}

// Agente lança na controladoria pelo modelo.
type Agente struct {
	porta   Porta
	modelo  ia.Modelo
	datajud Datajud
}

// ComDatajud liga a ferramenta consultar_processo_datajud; nil a deixa de fora.
func (a *Agente) ComDatajud(d Datajud) *Agente { a.datajud = d; return a }

// New recebe a porta da controladoria e o modelo da plataforma.
func New(p Porta, m ia.Modelo) *Agente { return &Agente{porta: p, modelo: m} }

// ResponderEquipe atende o pedido em texto (sem documento).
// No aceite de um cartão com anexo (spec 092), o documento vem da referência guardada no roteiro.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	doc := Documento{}
	if pt := equipe.DoPortao(ctx); pt != nil && pt.Anexo != nil {
		dados, err := a.porta.LerAnexo(ctx, p.Quem.TenantID, pt.Anexo.FonteID)
		if err != nil {
			return equipe.Resposta{}, fmt.Errorf("ler anexo do cartão: %w", err)
		}
		doc = Documento{Nome: pt.Anexo.Nome, Dados: dados}
	}
	return a.Lancar(ctx, p, doc)
}

// Lancar roda o agente com o documento anexado (se houver). Guardrails no código: guardar só com documento e numa
// pasta que a busca ou a criação desta rodada devolveu; homônimo não recebe documento.
func (a *Agente) Lancar(ctx context.Context, p equipe.Pedido, doc Documento) (equipe.Resposta, error) {
	r, _, err := a.LancarDocumento(ctx, p, doc)
	return r, err
}

// LancarDocumento roda o agente e, com documento, dentro do teto, garante em código que ele vai para a pasta: se o modelo
// não chamou guardar_documento_na_pasta, guarda na última pasta (não homônima) que a rodada achou ou criou, senão na pasta
// padrão. Acima do teto nada se grava sem o cartão mostrar (spec 092): a resposta avisa que o documento ficou de fora.
// Devolve a pasta onde o documento ficou (inválida se nenhuma).
func (a *Agente) LancarDocumento(ctx context.Context, p equipe.Pedido, doc Documento) (equipe.Resposta, pgtype.UUID, error) {
	r := &rodada{Agente: a, quem: p.Quem, doc: doc, vistas: map[pgtype.UUID]bool{}, homonimo: map[pgtype.UUID]bool{}}
	r.comHistorico = slices.ContainsFunc(p.Leituras, func(l equipe.LeituraComum) bool { return l.Ferramenta.Nome == verHistorico })
	if p.ClienteID.Valid {
		r.vistas[p.ClienteID] = true
		p.Mensagens = append([]ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "Pasta aberta na tela (cliente padrão): " + p.ClienteID.String()}}, p.Mensagens...)
	}
	ped, chamar := p.ComLeituras(equipe.Pedir(prompt, a.ferramentas(doc), p), r.chamar)
	resp, err := equipe.Rodar(ctx, a.modelo, ped, chamar)
	if len(doc.Dados) == 0 || r.guardou {
		return resp, r.usada, err
	}
	pasta, errG := r.guardarSozinho(ctx, p.ClienteID)
	if errG != nil {
		return resp, pasta, errors.Join(err, errG)
	}
	if err == nil && !pasta.Valid && !propoeGuardar(ctx) {
		resp.Aviso = fmt.Sprintf("O documento %q ainda não está na pasta do cliente: é só pedir para guardar.", doc.Nome)
		resp.Texto = strings.TrimSpace(resp.Texto + "\n\n" + resp.Aviso)
	}
	return resp, pasta, err
}

// propoeGuardar diz se o cartão desta resposta já é o de guardar o documento.
func propoeGuardar(ctx context.Context) bool {
	pt := equipe.DoPortao(ctx)
	return pt != nil && pt.Proposta != nil && strings.HasSuffix(pt.Proposta.Tipo, equipe.SepNivel+GuardarDocumentoNaPasta.Nome)
}

func (a *Agente) ferramentas(doc Documento) []ia.Ferramenta {
	fs := []ia.Ferramenta{BuscarPasta, CriarPasta, RegistrarPendencia, AtualizarCadastroCliente, AtualizarProcesso,
		BuscarAcervoParaPasta, VincularAcervoAPasta}
	if a.datajud != nil {
		fs = append(fs, ConsultarProcessoDatajud)
	}
	if len(doc.Dados) > 0 {
		fs = append(fs, GuardarDocumentoNaPasta)
	}
	return fs
}
