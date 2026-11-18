package conversa

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Limites da spec 059 (regra 10), em caracteres, contados depois de tirar os espaços das pontas.
const (
	tituloRespostaMax = 80
	textoRespostaMax  = 4096
	atalhoRespostaMax = 40
	buscaRespostaMax  = 80
	corpoMaxResposta  = 8192
)

// Erros das respostas rápidas; a rota traduz cada um no status do contrato.
var (
	ErrRespostaNaoEncontrada = errors.New("resposta rápida não encontrada")
	ErrRespostaInvalida      = errors.New("resposta rápida inválida")
	ErrRespostaSemMudanca    = errors.New("resposta rápida sem mudança")
	ErrAtalhoRepetido        = errors.New("atalho já existe")
	ErrChaveComOutroCorpo    = errors.New("idempotency-key repetida com outro corpo")
	ErrSoGestorCompartilha   = errors.New("só gestor ou admin mexe na compartilhada")
)

// RespostaRapida é um texto pronto: pessoal de quem criou (DonoID) ou compartilhada do escritório (DonoID nulo).
type RespostaRapida struct {
	ID                     pgtype.UUID
	DonoID                 pgtype.UUID
	Titulo, Texto, Atalho  string
	CriadaEm, AtualizadaEm time.Time
}

// RespostaRapidaJSON é o esquema RespostaRapida do contrato; a ferramenta do agente devolve o mesmo.
type RespostaRapidaJSON struct {
	ID            string    `json:"id"`
	Titulo        string    `json:"titulo"`
	Texto         string    `json:"texto"`
	Atalho        string    `json:"atalho,omitempty"`
	Compartilhada bool      `json:"compartilhada"`
	CriadaEm      time.Time `json:"criadaEm"`
	AtualizadaEm  time.Time `json:"atualizadaEm"`
}

// JSON monta o corpo do contrato.
func (r RespostaRapida) JSON() RespostaRapidaJSON {
	return RespostaRapidaJSON{ID: r.ID.String(), Titulo: r.Titulo, Texto: r.Texto, Atalho: r.Atalho,
		Compartilhada: !r.DonoID.Valid, CriadaEm: r.CriadaEm, AtualizadaEm: r.AtualizadaEm}
}

// paraResposta converte a linha do banco; as queries devolvem as mesmas colunas.
func paraResposta(l db.RespostasRapida) RespostaRapida {
	return RespostaRapida{ID: l.ID, DonoID: l.DonoID, Titulo: l.Titulo, Texto: l.Texto, Atalho: l.Atalho.String,
		CriadaEm: l.CriadaEm.Time, AtualizadaEm: l.AtualizadaEm.Time}
}

// campoValido tira os espaços das pontas e confere 1..maximo caracteres.
func campoValido(s *string, maximo int) bool {
	*s = strings.TrimSpace(*s)
	n := utf8.RuneCountInString(*s)
	return n >= 1 && n <= maximo
}

// atalhoRepetido: 23505 de um dos dois únicos de atalho, pelo nome da constraint (regra 11).
func atalhoRepetido(err error) bool {
	pe, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pe.Code == "23505" && strings.HasPrefix(pe.ConstraintName, "uq_respostas_rapidas_atalho_")
}

// RotasRespostasRapidas devolve as rotas /v1/respostas-rapidas do contrato (spec 059).
func RotasRespostasRapidas(v sessao.Validador, b BancoTransacional) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/respostas-rapidas", Handler: proteger(60, listarRespostasHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/respostas-rapidas",
			Handler: limitarCorpo(corpoMaxResposta, proteger(30, criarRespostaHTTP(b)))},
		{Metodo: http.MethodPatch, Caminho: "/v1/respostas-rapidas/{id}",
			Handler: limitarCorpo(corpoMaxResposta, proteger(30, editarRespostaHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/respostas-rapidas/{id}", Handler: proteger(30, apagarRespostaHTTP(b))},
	}
}

// recusarResposta traduz o erro do caso de uso no status do contrato; o resto é 500 sem detalhe.
func recusarResposta(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrRespostaNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "resposta rapida nao encontrada")
	case errors.Is(err, ErrRespostaInvalida):
		sessao.Problema(w, http.StatusUnprocessableEntity, "titulo 1 a 80, texto 1 a 4096 e atalho 1 a 40 caracteres")
	case errors.Is(err, ErrRespostaSemMudanca):
		sessao.Problema(w, http.StatusBadRequest, "nada para mudar")
	case errors.Is(err, ErrAtalhoRepetido):
		sessao.Problema(w, http.StatusConflict, "Esse atalho já existe")
	case errors.Is(err, ErrChaveComOutroCorpo):
		sessao.Problema(w, http.StatusConflict, "Idempotency-Key repetida com outro corpo")
	case errors.Is(err, ErrSoGestorCompartilha):
		sessao.Problema(w, http.StatusForbidden, "so gestor ou admin cria resposta compartilhada")
	default:
		falhar(w, r, "resposta rapida", err)
	}
}

// lerJSON decodifica o corpo; acima do limite responde 413, JSON inválido 400.
func lerJSON(w http.ResponseWriter, r *http.Request, maximo int64, destino any) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maximo)).Decode(destino)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return false
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "json invalido")
		return false
	}
	return true
}

// respostaDaRota lê o {id}; malformado é 404, como o inexistente.
func respostaDaRota(r *http.Request) (pgtype.UUID, error) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		return id, ErrRespostaNaoEncontrada
	}
	return id, nil
}
