// Package controladoria é o agente da controladoria no chat da equipe (spec 077): acha ou cria a pasta do cliente,
// guarda nela o documento anexado e registra pendência para conferência. Não apaga pasta nem documento e não muda
// responsável: essas ferramentas não existem aqui.
package controladoria

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/datajud"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const prompt = `Você é o agente da controladoria do escritório: a pasta de cada cliente. Lança sozinho, sem pedir
confirmação (ordem do Thiago); tudo fica no histórico da pasta e pode ser corrigido lá.
Para achar o cliente use buscar_pasta com o nome, o CPF ou o número do processo (CNJ) que aparecem no pedido ou no
documento. Uma pasta achada: use essa. Nenhuma: crie com criar_pasta e registre pendência "cliente_novo" pedindo conferência
do cadastro. Mais de uma (homônimo): não escolha; registre pendência "divergencia" em cada uma e diga isso à pessoa.
Com documento anexado, guarde-o com guardar_documento_na_pasta na pasta identificada, com o cnj quando o documento cita o processo. Sem nome, CPF nem CNJ, diga que não
identificou o cliente e não crie pasta. Responda dizendo o que lançou e o link /controladoria/<id> de cada pasta usada.
Você não apaga pasta nem documento e não muda responsável.
` + promptEditar + promptAcervo + equipe.Regras

// Pasta é a pasta achada ou criada.
type Pasta struct {
	ID   pgtype.UUID `json:"id"`
	Nome string      `json:"nome"`
	CPF  string      `json:"cpf,omitempty"`
}

// Porta é o que o agente usa do módulo controladoria; o main liga às funções exportadas dele (autor Caco).
type Porta interface {
	BuscarPasta(ctx context.Context, tenant pgtype.UUID, termo string) ([]Pasta, error)
	CriarPasta(ctx context.Context, quem sessao.Identidade, nome, cpf string) (pgtype.UUID, error)
	GuardarDocumento(ctx context.Context, quem sessao.Identidade, cliente pgtype.UUID, cnj, nome string, dados []byte) error
	RegistrarPendencia(ctx context.Context, quem sessao.Identidade, cliente pgtype.UUID, tipo, texto string) error
	// EditarCampo corrige cadastro (cnj vazio) ou processo; devolve "editado", "divergencia" ou "igual".
	EditarCampo(ctx context.Context, quem sessao.Identidade, cliente pgtype.UUID, cnj, campo, valor string, fonteCerta bool) (string, error)
	// LerAnexo lê o arquivo anexado já guardado na base (fonte do tenant): o aceite do cartão usa (spec 092).
	LerAnexo(ctx context.Context, tenant pgtype.UUID, fonteID string) ([]byte, error)
	Acervo
}

// Documento é o arquivo anexado na conversa; vazio quando a pergunta veio só em texto.
type Documento struct {
	Nome  string
	Dados []byte
}

var (
	BuscarPasta = ia.Ferramenta{Nivel: 1, Nome: "buscar_pasta",
		Descricao: "Busca a pasta do cliente na controladoria pelo nome, CPF ou número do processo (CNJ); mais de uma é homônimo",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["termo"],"properties":{
		"termo":{"type":"string","minLength":2,"maxLength":200}}}`)}
	CriarPasta = ia.Ferramenta{Nivel: 3, Nome: "criar_pasta",
		Descricao: "Cria a pasta do cliente na controladoria quando a busca não achou nenhuma",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["nome"],"properties":{
		"nome":{"type":"string","minLength":2,"maxLength":200},"cpf":{"type":"string","maxLength":20}}}`)}
	GuardarDocumentoNaPasta = ia.Ferramenta{Nivel: 3, Nome: "guardar_documento_na_pasta",
		Descricao: "Guarda o documento anexado na conversa na pasta do cliente (origem agente)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["pastaId"],"properties":{
		"pastaId":{"type":"string","format":"uuid"},
		"cnj":{"type":"string","maxLength":30,"description":"número do processo citado no documento; liga o documento ao processo do cliente"}}}`)}
	RegistrarPendencia = ia.Ferramenta{Nivel: 3, Nome: "registrar_pendencia",
		Descricao: "Registra pendência na pasta do cliente para a equipe conferir",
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

// LancarDocumento roda o agente e, com documento, garante em código que ele vai para a pasta: se o modelo não chamou
// guardar_documento_na_pasta, guarda na última pasta (não homônima) que a rodada achou ou criou, senão na pasta padrão.
// Devolve a pasta onde o documento ficou (inválida se nenhuma).
func (a *Agente) LancarDocumento(ctx context.Context, p equipe.Pedido, doc Documento) (equipe.Resposta, pgtype.UUID, error) {
	r := &rodada{Agente: a, quem: p.Quem, doc: doc, vistas: map[pgtype.UUID]bool{}, homonimo: map[pgtype.UUID]bool{}}
	if p.ClienteID.Valid {
		r.vistas[p.ClienteID] = true
		p.Mensagens = append([]ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "Pasta aberta na tela (cliente padrão): " + p.ClienteID.String()}}, p.Mensagens...)
	}
	resp, err := equipe.Rodar(ctx, a.modelo, equipe.Pedir(prompt, a.ferramentas(doc), p), r.chamar)
	if len(doc.Dados) == 0 || r.guardou {
		return resp, r.usada, err
	}
	pasta, errG := r.guardarSozinho(ctx, p.ClienteID)
	if errG != nil {
		return resp, pasta, errors.Join(err, errG)
	}
	return resp, pasta, err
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
