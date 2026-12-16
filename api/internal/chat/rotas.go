package chat

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpo-max das escritas no contrato.
const (
	corpoMaxDireta   = 1024
	corpoMaxConversa = 16384
	corpoMaxMensagem = maxTextoAgente*6 + 4096 // texto em JSON escapado (\uXXXX) + campos
)

const tituloNaoEncontrada = "Conversa não encontrada"

const caminhoReacao = "/v1/chat/mensagens/{id}/reacoes/{emoji}"

// errCorpoGrande vira 413: corpo sem Content-Length que passou do limite na leitura.
var errCorpoGrande = errors.New("corpo grande demais")

// Rotas entrega a conversa de texto do chat (spec 041-A) e as reações (041-B), com sessão, papel e o limite por sessão do contrato.
func Rotas(v sessao.Validador, b Transacional, nomes Nomes) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/chat/conversas", Handler: proteger(120, listarHTTP(b, nomes))},
		{Metodo: http.MethodGet, Caminho: "/v1/chat/nao-lidas", Handler: proteger(120, naoLidasHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/chat/mencoes", Handler: proteger(120, mencoesHTTP(b, nomes))}, // spec 074, cenário 10
		{Metodo: http.MethodPost, Caminho: "/v1/chat/diretas", Handler: limitarCorpo(corpoMaxDireta, proteger(30, diretaHTTP(b, nomes)))},
		{Metodo: http.MethodPost, Caminho: "/v1/chat/conversas", Handler: limitarCorpo(corpoMaxConversa, proteger(30, criarHTTP(b, nomes)))},
		{Metodo: http.MethodPost, Caminho: "/v1/chat/conversas/{id}/lida", Handler: proteger(120, lidaHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/chat/conversas/{id}/mensagens", Handler: proteger(120, mensagensHTTP(b, nomes))},
		{Metodo: http.MethodPost, Caminho: "/v1/chat/conversas/{id}/mensagens", Handler: limitarCorpo(corpoMaxMensagem, proteger(60, enviarHTTP(b, nomes)))},
		{Metodo: http.MethodPut, Caminho: caminhoReacao, Handler: proteger(120, reagirHTTP(b, false))}, // spec 041-B, item 14
		{Metodo: http.MethodDelete, Caminho: caminhoReacao, Handler: proteger(120, reagirHTTP(b, true))},
	}
}

// limitarCorpo recusa com 413 o corpo grande antes da sessão; o sem Content-Length para na leitura (lerCorpo).
func limitarCorpo(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maximo)
		h(w, r)
	}
}

// lerCorpo decodifica o JSON recusando campo fora do contrato e responde 413 ou 400 quando falha.
func lerCorpo(w http.ResponseWriter, r *http.Request, destino any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(destino)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, errCorpoGrande.Error())
		return false
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "Dados do chat inválidos")
		return false
	}
	return true
}

// conversaDoCaminho lê o {id} e confere a participação antes de ler o corpo: quem não participa recebe 404.
func conversaDoCaminho(w http.ResponseWriter, r *http.Request, b Banco) (pgtype.UUID, sessao.Identidade, bool) {
	quem, _ := sessao.Ler(r.Context())
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		return id, quem, false
	}
	if err := conferirParticipacao(r.Context(), b, quem.TenantID, id, quem.UsuarioID); err != nil {
		falhar(w, r, "conferir participação", err)
		return id, quem, false
	}
	return id, quem, true
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("chat: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar responde ao erro do caso de uso: 422 de regra, 404 com o título e 500 sem detalhe no resto.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	if regra, ok := errors.AsType[*ErrRegra](err); ok {
		sessao.Problema(w, http.StatusUnprocessableEntity, regra.Titulo)
		return
	}
	if v, ok := errors.AsType[*ErrVinculo](err); ok {
		sessao.Problema(w, http.StatusNotFound, v.Titulo)
		return
	}
	if errors.Is(err, ErrNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		return
	}
	slog.ErrorContext(r.Context(), "chat: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}
