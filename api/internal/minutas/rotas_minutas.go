package minutas

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Corpo máximo de cada escrita, como no x-limites do contrato.
const (
	corpoMaxPedir    = 16 << 10
	corpoMaxSalvar   = 2 << 20
	corpoMaxSugestao = 32 << 10
)

// Rotas entrega as rotas das minutas (spec 019), protegidas por sessão, papel e limite por sessão.
func (m *Modulo) Rotas(v sessao.Validador) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	rotas := []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/minutas", Handler: proteger(120, m.listarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/minutas", Handler: limitarCorpo(corpoMaxPedir, proteger(10, m.pedirHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/minutas/painel", Handler: proteger(60, m.verPainelHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/minutas/{id}", Handler: proteger(120, m.verHTTP)},
		{Metodo: http.MethodDelete, Caminho: "/v1/minutas/{id}", Handler: proteger(30, m.apagarHTTP)},
		{Metodo: http.MethodPut, Caminho: "/v1/minutas/{id}/conteudo", Handler: limitarCorpo(corpoMaxSalvar, proteger(30, m.salvarHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/minutas/{id}/versoes", Handler: proteger(120, m.listarVersoesHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/minutas/{id}/versoes/{numero}", Handler: proteger(120, m.verVersaoHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/minutas/{id}/tentar-de-novo", Handler: proteger(30, m.tentarDeNovoHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/minutas/{id}/conversa", Handler: proteger(120, m.verConversaHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/minutas/{id}/conversa", Handler: limitarCorpo(corpoMaxMensagem, proteger(30, m.enviarMensagemHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/minutas/{id}/roteiro", Handler: proteger(120, m.verRoteiroHTTP)},
		{Metodo: http.MethodPut, Caminho: "/v1/minutas/{id}/roteiro", Handler: limitarCorpo(corpoMaxRoteiro, proteger(30, m.editarRoteiroHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/minutas/{id}/roteiro/aprovar", Handler: limitarCorpo(corpoMaxAprovar, proteger(30, m.aprovarRoteiroHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/minutas/{id}/descartar", Handler: proteger(30, m.descartarHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/minutas/{id}/docx", Handler: proteger(30, m.exportarDocxHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/minutas/{id}/sugestao", Handler: limitarCorpo(corpoMaxSugestao, proteger(20, m.sugerirHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/natjus/busca", Handler: proteger(10, m.buscarNatJusHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/pncp/contratos", Handler: proteger(20, m.buscarPNCPHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/minutas/{id}/consenso", Handler: limitarCorpo(corpoMaxConsenso, proteger(5, m.consensoHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/revisoes", Handler: proteger(120, m.listarRevisoesHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/revisoes", Handler: cortarCorpo(envioRevisao.maximo, proteger(5, m.pedirRevisaoHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/revisoes/{id}", Handler: proteger(120, m.verRevisaoHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/revisoes/{id}/tentar-de-novo", Handler: proteger(30, m.tentarRevisaoHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/habilidades", Handler: proteger(120, m.listarHabilidadesHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/habilidades", Handler: limitarCorpo(corpoMaxPedir, proteger(30, m.criarHabilidadeHTTP))},
		{Metodo: http.MethodPut, Caminho: "/v1/habilidades/{id}", Handler: limitarCorpo(corpoMaxPedir, proteger(30, m.editarHabilidadeHTTP))},
		{Metodo: http.MethodDelete, Caminho: "/v1/habilidades/{id}", Handler: proteger(30, m.desativarHabilidadeHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/perfis-escrita", Handler: proteger(120, m.listarPerfisHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/perfis-escrita", Handler: limitarCorpo(corpoMaxPerfil, proteger(30, m.criarPerfilHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/perfis-escrita/assistente", Handler: limitarCorpo(corpoMaxAssistente, proteger(5, m.proporPerfilHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/perfis-escrita/{id}", Handler: proteger(120, m.verPerfilHTTP)},
		{Metodo: http.MethodPut, Caminho: "/v1/perfis-escrita/{id}", Handler: limitarCorpo(corpoMaxPerfil, proteger(30, m.editarPerfilHTTP))},
		{Metodo: http.MethodDelete, Caminho: "/v1/perfis-escrita/{id}", Handler: proteger(30, m.apagarPerfilHTTP)},
	}
	return slices.Concat(rotas, m.rotasLotes(proteger), m.rotasEditor(v), m.rotasMalaDireta(v), m.rotasPromptsPDF(proteger), m.rotasTeses(proteger), m.rotasPesquisaProfunda(proteger))
}

// rotasLotes: o lote de minutas e a análise em lote (a mala direta tem as próprias).
func (m *Modulo) rotasLotes(proteger func(int, http.HandlerFunc) http.HandlerFunc) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/lotes", Handler: limitarCorpo(corpoMaxPedir, proteger(5, m.pedirLoteHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/lotes/{id}", Handler: proteger(120, m.verLoteHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/lotes/{id}/planilha", Handler: proteger(30, m.planilhaLoteHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/lotes/{id}/aprovar-molde", Handler: proteger(30, m.aprovarMoldeHTTP)},
	}
}

// limitarCorpo recusa com 413 o corpo declarado grande antes da sessão; o MaxBytesReader pega o que mente no tamanho.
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

// lerJSON responde 413 ou 400 e devolve falso quando o corpo não serve.
func lerJSON(w http.ResponseWriter, r *http.Request, destino any) bool {
	err := json.NewDecoder(r.Body).Decode(destino)
	var grande *http.MaxBytesError
	switch {
	case errors.As(err, &grande):
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
	case err != nil:
		sessao.Problema(w, http.StatusBadRequest, "json invalido")
	default:
		return true
	}
	return false
}

// idDaRota lê o {id}; malformado responde 404, como o que não existe no tenant.
func idDaRota(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "minuta nao encontrada")
		return id, false
	}
	return id, true
}

func identidade(r *http.Request) sessao.Identidade {
	id, _ := sessao.Ler(r.Context()) // o Proteger já garantiu a sessão
	return id
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("minutas: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// responderErro traduz os erros do caso de uso; o resto vira 500 sem detalhe.
func responderErro(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "minuta nao encontrada")
	case errors.Is(err, ErrVersaoVelha):
		sessao.Problema(w, http.StatusConflict, "a minuta mudou desde a versao base")
	case errors.Is(err, ErrSemDocumento):
		sessao.Problema(w, http.StatusConflict, "conversa nao tem documento")
	case errors.Is(err, ErrRespondendo):
		sessao.Problema(w, http.StatusConflict, "a resposta anterior ainda esta sendo escrita")
	case errors.Is(err, ErrEstado):
		sessao.Problema(w, http.StatusConflict, "o estado da minuta nao permite")
	case errors.Is(err, ErrPesquisaNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "pesquisa profunda nao encontrada")
	case errors.Is(err, ErrPesquisaNaoConcluida):
		sessao.Problema(w, http.StatusConflict, "a pesquisa profunda ainda nao terminou")
	default:
		slog.ErrorContext(r.Context(), "minutas: "+onde, "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

// problemaComDetalhe é o 409 do pedido que diz qual documento não está pronto (só o id, nunca o nome do arquivo).
func problemaComDetalhe(w http.ResponseWriter, status int, titulo, detalhe string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"status": status, "title": titulo, "detail": detalhe}) // cliente que já foi embora não é erro
}
