package controladoria

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Anexos da pasta do cliente (spec 031-D). O arquivo fica na mídia (decisão 008); aqui só o vínculo com a pasta.

// Arquivos é o que os anexos usam da mídia; o *midia.Modulo cumpre.
type Arquivos interface {
	GuardarAvulsa(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, dados []byte, mime, nome string) (pgtype.UUID, error)
	ApagarAvulsa(ctx context.Context, tx pgx.Tx, tenant, id pgtype.UUID) error
	RemoverArquivo(tenant, id pgtype.UUID) error
	ServirAvulsa(w http.ResponseWriter, r *http.Request, tenant, id pgtype.UUID, baixar bool)
}

// Limites do upload (x-limites do contrato): o documento da decisão 008 e os tipos que a pasta guarda.
const (
	anexoMaximo        = 100 << 20
	corpoMaxAnexo      = anexoMaximo + 64<<10 // o arquivo mais as partes do multipart
	corpoMaxRenomear   = 1024
	tituloAnexoAusente = "anexo nao encontrado"
)

var mimesAnexo = map[string]bool{
	"application/pdf": true, "image/jpeg": true, "image/png": true, "text/plain": true,
	"application/msword": true, "application/vnd.ms-excel": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":       true,
}

var origensAnexo = map[string]bool{"upload": true, "scanner": true, "celular": true, "whatsapp": true}

// Erros dos anexos que viram 404, 413, 415 e 422.
var (
	ErrAnexoNaoEncontrado = errors.New("anexo não encontrado")
	ErrAnexoGrande        = errors.New("anexo acima do limite")
	ErrAnexoTipo          = errors.New("tipo de anexo não aceito")
	ErrNomeVazio          = errors.New("nome vazio")
)

// Anexo é o schema AnexoCliente do contrato.
type Anexo struct {
	ID             string    `json:"id"`
	Nome           string    `json:"nome"`
	Origem         string    `json:"origem"`
	Versao         int32     `json:"versao"`
	Mime           string    `json:"mime"`
	Tamanho        int64     `json:"tamanho"`
	EnviadoPor     *string   `json:"enviadoPor,omitempty"`
	EnviadoPorNome string    `json:"enviadoPorNome,omitempty"`
	CriadoEm       time.Time `json:"criadoEm"`
	Tipo           string    `json:"tipo,omitempty"`
	ProcessoID     string    `json:"processoId,omitempty"`
}

// RotasAnexos entrega as rotas dos anexos da pasta, protegidas por sessão, papel e limite por sessão.
func RotasAnexos(v sessao.Validador, b Transacional, arq Arquivos) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/clientes/{id}/anexos", Handler: proteger(120, listarAnexosHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clientes/{id}/anexos", Handler: limitarCorpo(corpoMaxAnexo, proteger(30, enviarAnexoHTTP(b, arq)))},
		{Metodo: http.MethodPatch, Caminho: "/v1/anexos-cliente/{id}", Handler: limitarCorpo(corpoMaxRenomear, proteger(60, renomearAnexoHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/anexos-cliente/{id}", Handler: proteger(60, apagarAnexoHTTP(b, arq))},
		{Metodo: http.MethodGet, Caminho: "/v1/anexos-cliente/{id}/arquivo", Handler: proteger(120, arquivoAnexoHTTP(b, arq))},
	}
}

// idDoCaminho lê o {id}; inválido responde 404 como o inexistente.
func idDoCaminho(w http.ResponseWriter, r *http.Request, titulo string) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, titulo)
		return id, false
	}
	return id, true
}
