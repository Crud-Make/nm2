package acervo

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ListarPastaDrive lista uma pasta inteira do Drive, com subpastas, em blocos.
var ListarPastaDrive = ia.Ferramenta{
	Nivel:     1,
	Nome:      "listar_pasta_drive",
	Descricao: "Lista INTEIRA uma pasta do Google Drive e as subpastas, direto do Google, em blocos de ~200 itens: nome, tipo, tamanho, modificado, se já está no acervo (fonteId) ou por que foi pulado, e a contagem de cada pasta concluída. Se vier cursor, chame de novo com ele até acabar; só leitura",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["pasta"],"properties":{
		"pasta":{"type":"string","minLength":1,"maxLength":500,"description":"link ou id da pasta do Google Drive"},
		"cursor":{"type":"string","maxLength":20000,"description":"o cursor devolvido pelo bloco anterior"}}}`),
}

// LerDocumento abre um documento e devolve o texto completo, em partes.
var LerDocumento = ia.Ferramenta{
	Nivel:     1,
	Nome:      "ler_documento",
	Descricao: "Abre um documento e devolve o texto INTEGRAL extraído, em partes (parte N de M; peça as seguintes até a última). Aceita o fonteId do acervo, o link ou id do arquivo no Drive (se ainda não estiver no acervo, importa na hora) ou o nome do arquivo; só leitura",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["documento"],"properties":{
		"documento":{"type":"string","minLength":1,"maxLength":500,"description":"fonteId, link ou id do arquivo do Drive, ou nome"},
		"parte":{"type":"integer","minimum":1,"description":"padrão 1"}}}`),
}

// LeitorDrive lista pastas e lê documentos inteiros (módulo do Drive).
type LeitorDrive interface {
	ListarPasta(ctx context.Context, tenant pgtype.UUID, pastaID, cursor string) (drive.Listagem, error)
	LerDocumento(ctx context.Context, quem sessao.Identidade, ref string, parte int) (drive.Documento, error)
	AuditarPermitida(ctx context.Context, tenant pgtype.UUID, pasta string) (drive.Auditoria, error)
}

// situacaoLida é o que o modelo lê de estado_drive: indexado é só o que a busca já acha, e o que falta vem contado.
func situacaoLida(s drive.Situacao) map[string]any {
	return map[string]any{"conectada": s.Conectada, "endereco": s.Endereco, "arquivos": s.Arquivos, "indexadosNaBase": s.Prontos,
		"faltamOuFalharam": s.Arquivos - s.Prontos, "ultimoSincronizado": s.UltimoTratado, "erro": s.Erro}
}

// arquivosLidos é o que o modelo lê de buscar_arquivos_drive: não achar aqui não prova que o arquivo não está no Drive.
func arquivosLidos(fs []drive.ArquivoDrive) map[string]any {
	return map[string]any{"arquivos": fs, "temMais": len(fs) == drive.MaxArquivos,
		"onde": "só arquivos já importados para a base que quem perguntou pode ver"}
}

// foraDasPastas completa a frase da recusa de arquivo ou pasta fora das pastas permitidas (spec 089, item 4).
const foraDasPastas = " está fora das pastas do Drive liberadas para o Caco; a administração pode liberar a pasta em Conexões."

// ComLeitura liga listar_pasta_drive e ler_documento.
func (a *Agente) ComLeitura(l LeitorDrive) *Agente { a.leitor = l; return a }

// passosComLeitura: listar a pasta inteira e ler um documento em partes pedem várias rodadas.
const passosComLeitura = 12

func (a *Agente) chamarLeitura(ctx context.Context, c ia.Chamada, p equipe.Pedido) (ia.Resultado, bool) {
	t := p.Quem.TenantID
	if c.Nome == ListarPastaDrive.Nome {
		var e struct{ Pasta, Cursor string }
		if json.Unmarshal(c.Entrada, &e) != nil {
			return equipe.Recusar(ctx, c.Nome, t, "Informe o link ou o id da pasta do Drive."), false
		}
		id, ok := drive.ExtrairIDPasta(strings.TrimSpace(e.Pasta))
		if !ok {
			if id = strings.TrimSpace(e.Pasta); !idSolto(id) {
				return equipe.Recusar(ctx, c.Nome, t, "Isso não é um link de pasta do Google Drive; peça o link da pasta."), false
			}
		}
		l, err := a.leitor.ListarPasta(ctx, t, id, e.Cursor)
		if r, ok := erroDrive(ctx, c.Nome, t, err); ok {
			return r, false
		}
		return equipe.DevolverConteudo(ctx, c.Nome, t, "pasta do Drive "+id, l, err, "Não consegui listar a pasta agora; diga isso à pessoa."), err == nil
	}
	var e struct {
		Documento string
		Parte     int
	}
	if json.Unmarshal(c.Entrada, &e) != nil || strings.TrimSpace(e.Documento) == "" {
		return equipe.Recusar(ctx, c.Nome, t, "Informe o documento: fonteId, link do Drive ou nome."), false
	}
	d, err := a.leitor.LerDocumento(ctx, p.Quem, e.Documento, e.Parte)
	if r, ok := erroDrive(ctx, c.Nome, t, err); ok {
		return r, false
	}
	d.Texto = semCredencial(d.Texto)
	return equipe.DevolverConteudo(ctx, c.Nome, t, "documento "+d.FonteID, d, err, "Não consegui abrir o documento agora; diga isso à pessoa."), err == nil
}

func idSolto(s string) bool {
	_, ok := drive.ExtrairIDPasta("https://drive.google.com/drive/folders/" + s)
	return ok
}

// erroDrive traduz os erros conhecidos numa frase para a pessoa.
func erroDrive(ctx context.Context, ferramenta string, t pgtype.UUID, err error) (ia.Resultado, bool) {
	frase := ""
	switch {
	case err == nil:
		return ia.Resultado{}, false
	case errors.Is(err, drive.ErrDesconectado):
		frase = "O Google Drive não está conectado."
	case errors.Is(err, drive.ErrSemAcesso):
		frase = "A conta do Drive conectada não vê essa pasta: ela precisa ser compartilhada com a conta (veja estado_drive)."
	case errors.Is(err, drive.ErrForaDasPermitidas) && ferramenta == LerDocumento.Nome:
		frase = "Esse arquivo" + foraDasPastas
	case errors.Is(err, drive.ErrForaDasPermitidas):
		frase = "Essa pasta" + foraDasPastas
	case errors.Is(err, drive.ErrCursor):
		frase = "Cursor inválido: recomece a listagem sem cursor."
	case errors.Is(err, drive.ErrDocumentoSemAcesso): // spec 092, regra 1: nada do conteúdo, nem o nome
		equipe.Negar(ctx, ferramenta, equipe.MotivoSemAcesso, nil)
		return ia.Resultado{Conteudo: "Sem acesso: esse documento é de uma área que você não tem ou de um cliente com processamento travado.", Erro: true}, true
	case errors.Is(err, drive.ErrDocumentoNaoAchado):
		frase = "Não achei esse documento no acervo nem no Drive; peça o link do arquivo."
	case errors.Is(err, drive.ErrPulado):
		frase = "Esse arquivo não entra no acervo (" + strings.TrimPrefix(err.Error(), drive.ErrPulado.Error()+": ") + ")."
	default:
		return ia.Resultado{}, false
	}
	return equipe.Recusar(ctx, ferramenta, t, frase), true
}
