package processo

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// corpo-max do contrato por rota (spec 026).
const (
	corpoMaxCadastrar = 4096
	corpoMaxEditar    = 2048
	corpoMaxLancar    = 16384
	corpoMaxLeitura   = 8192
	corpoMaxPrazo     = 256
)

// errCorpoGrande vira 413: corpo sem Content-Length que passou do limite na leitura.
var errCorpoGrande = errors.New("corpo grande demais")

// Rotas entrega as rotas da equipe (spec 004, parte B, e spec 026, partes A a C), protegidas por sessão, papel e
// limite por sessão. A fila enfileira o Leitor na transação da movimentação manual; contar vem da produção (painel).
func Rotas(v sessao.Validador, pool *pgxpool.Pool, fila *river.Client[pgx.Tx], contar ContadorDeProducao) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	com := func(maximo int64, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return limitarCorpo(maximo, proteger(porMinuto, h))
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/movimentacoes", Handler: proteger(240, listarHTTP(pool))},
		{Metodo: http.MethodGet, Caminho: "/v1/movimentacoes/por-advogado", Handler: proteger(120, porAdvogadoHTTP(pool))},
		{Metodo: http.MethodPost, Caminho: "/v1/movimentacoes/ciencia-em-lote", Handler: com(corpoMaxLote, 30, cienciaEmLoteHTTP(pool))},
		{Metodo: http.MethodPost, Caminho: "/v1/movimentacoes/{id}/ciencia", Handler: proteger(120, darCienciaHTTP(pool))},
		{Metodo: http.MethodDelete, Caminho: "/v1/movimentacoes/{id}/ciencia", Handler: proteger(120, desfazerCienciaHTTP(pool))},
		{Metodo: http.MethodGet, Caminho: "/v1/movimentacoes/{id}", Handler: proteger(240, verHTTP(pool))},
		{Metodo: http.MethodPut, Caminho: "/v1/processos/{id}/contato", Handler: com(corpoMaxLigar, 60, ligarHTTP(pool, fila))},
		{Metodo: http.MethodGet, Caminho: "/v1/processos", Handler: proteger(120, listarProcessosHTTP(pool))},
		{Metodo: http.MethodGet, Caminho: "/v1/processos/painel", Handler: proteger(120, painelHTTP(pool, contar))},
		{Metodo: http.MethodGet, Caminho: "/v1/processos/jurimetria", Handler: proteger(120, jurimetriaHTTP(pool))},
		{Metodo: http.MethodGet, Caminho: "/v1/processos/prazos", Handler: proteger(120, prazosHTTP(pool))},
		{Metodo: http.MethodPost, Caminho: "/v1/processos", Handler: com(corpoMaxCadastrar, 60, cadastrarHTTP(pool))},
		{Metodo: http.MethodGet, Caminho: "/v1/processos/{id}", Handler: proteger(120, verProcessoHTTP(pool))},
		{Metodo: http.MethodPatch, Caminho: "/v1/processos/{id}", Handler: com(corpoMaxEditar, 60, editarHTTP(pool))},
		{Metodo: http.MethodPost, Caminho: "/v1/processos/{id}/movimentacoes", Handler: com(corpoMaxLancar, 60, lancarHTTP(pool, fila))},
		{Metodo: http.MethodPut, Caminho: "/v1/movimentacoes/{id}/leitura", Handler: com(corpoMaxLeitura, 60, corrigirLeituraHTTP(pool, fila))},
		{Metodo: http.MethodPut, Caminho: "/v1/movimentacoes/{id}/prazo", Handler: com(corpoMaxPrazo, 60, definirPrazoHTTP(pool))},
		{Metodo: http.MethodPost, Caminho: "/v1/prazos/{id}/cumprir", Handler: proteger(60, cumprirHTTP(pool))},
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

// lerCorpo decodifica o JSON recusando campo fora do contrato (additionalProperties: false).
func lerCorpo(r *http.Request, destino any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(destino)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		return errCorpoGrande
	}
	return err
}

// recusarCorpo responde 413 ao corpo que passou do limite e 400 ao resto, com o título que a tela mostra.
func recusarCorpo(w http.ResponseWriter, err error, titulo string) {
	if errors.Is(err, errCorpoGrande) {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	sessao.Problema(w, http.StatusBadRequest, titulo)
}

// processoDaRota responde 404 antes de ler o corpo quando o processo não é do tenant (Security Gate).
func processoDaRota(w http.ResponseWriter, r *http.Request, b Banco) (pgtype.UUID, bool) {
	id, ok := idDaRota(w, r)
	if !ok {
		return id, false
	}
	tenant, _ := sessao.TenantID(r.Context())
	existe, err := db.New(b).ProcessoExiste(r.Context(), db.ProcessoExisteParams{TenantID: tenant, ID: id})
	if err != nil {
		falhar(w, r, "conferir processo", err)
		return id, false
	}
	if !existe {
		sessao.Problema(w, http.StatusNotFound, "Processo não encontrado")
	}
	return id, existe
}

// movimentacaoDaRota é o processoDaRota da movimentação.
func movimentacaoDaRota(w http.ResponseWriter, r *http.Request, b Banco) (pgtype.UUID, bool) {
	id, ok := idDaRota(w, r)
	if !ok {
		return id, false
	}
	tenant, _ := sessao.TenantID(r.Context())
	_, err := db.New(b).VerMovimentacao(r.Context(), db.VerMovimentacaoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		sessao.Problema(w, http.StatusNotFound, "Movimentação não encontrada")
		return id, false
	}
	if err != nil {
		falhar(w, r, "conferir movimentação", err)
		return id, false
	}
	return id, true
}

// idDaRota lê o {id}; malformado responde 404, como o que não existe no tenant.
func idDaRota(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return id, false
	}
	return id, true
}

func responder(w http.ResponseWriter, corpo any) {
	responderCom(w, http.StatusOK, corpo)
}

func responderCom(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("processo: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar loga o erro interno e responde 500 sem detalhe.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	slog.ErrorContext(r.Context(), "processo: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}
