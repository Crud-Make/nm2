package historico

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// RotasPermissoes entrega a lista e a validação em lote das permissões, a trilha dos eventos de permissão, a
// reconciliação e a revisão dos sanitizados, todas só do admin.
func (m *Modulo) RotasPermissoes(v sessao.Validador) []rota.Rota {
	adm := func(n int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(n, time.Minute), h)
	}
	const caminho = "/v1/historico/fotografias/{id}/"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: caminho + "permissoes", Handler: adm(60, m.listarPermissoesHTTP)},
		{Metodo: http.MethodPut, Caminho: caminho + "permissoes", Handler: sessao.LimitarCorpo(65536, adm(30, m.validarPermissoesHTTP))},
		{Metodo: http.MethodGet, Caminho: caminho + "reconciliacao", Handler: adm(12, m.reconciliarHTTP)},
		{Metodo: http.MethodGet, Caminho: caminho + "revisao", Handler: adm(60, m.listarRevisaoHTTP)},
		{Metodo: http.MethodPost, Caminho: caminho + "revisao", Handler: sessao.LimitarCorpo(65536, adm(30, m.revisarHTTP))},
		{Metodo: http.MethodGet, Caminho: caminho + "permissoes/eventos", Handler: adm(60, m.listarEventosHTTP)},
	}
}

// permPagina lê o id do caminho e o tamanho (1 a 100, padrão 50); erro já respondido.
func permPagina(w http.ResponseWriter, r *http.Request) (pgtype.UUID, int, bool) {
	var foto pgtype.UUID
	if foto.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, "Fotografia não encontrada")
		return foto, 0, false
	}
	tamanho := 50
	if s := r.URL.Query().Get("tamanho"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 100 {
			sessao.Problema(w, http.StatusBadRequest, "tamanho deve ser de 1 a 100")
			return foto, 0, false
		}
		tamanho = n
	}
	if len(r.URL.Query().Get("cursor")) > 1000 {
		sessao.Problema(w, http.StatusBadRequest, "cursor inválido")
		return foto, 0, false
	}
	return foto, tamanho, true
}

func (m *Modulo) listarPermissoesHTTP(w http.ResponseWriter, r *http.Request) {
	foto, tamanho, ok := permPagina(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	q := r.URL.Query()
	p, err := m.ListarPermissoes(r.Context(), quem, foto, q.Get("situacao"), q.Get("cursor"), tamanho)
	m.permAuditar(r, quem, Auditoria{Ferramenta: "listar_permissoes_historicas", FotografiaID: foto, Itens: len(p.Itens),
		Parametros: permParametros(map[string]any{"situacao": q.Get("situacao"), "tamanho": tamanho})}, err)
	permResponder(w, r, "listar permissões do histórico", p, err)
}

func (m *Modulo) validarPermissoesHTTP(w http.ResponseWriter, r *http.Request) {
	foto, _, ok := permPagina(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	var l LotePermissoes
	if !m.fotografiaAntesDoCorpo(w, r, quem, foto, "validar_permissoes_historicas") || !lerCorpoComChave(w, r, &l) {
		return
	}
	res, err := m.ValidarPermissoes(r.Context(), quem, foto, l)
	m.permAuditar(r, quem, Auditoria{Ferramenta: "validar_permissoes_historicas", FotografiaID: foto,
		Itens: int(res.Atualizados), Fontes: res.ids, Parametros: permParametros(map[string]any{
			"versaoLida": l.VersaoPermissoes, "versaoNova": res.VersaoPermissoes, "espaco": l.Espaco, "area": l.Area,
			"cliente": l.Cliente, "direcao": l.Direcao})}, err)
	permResponder(w, r, "validar permissões do histórico", res, err)
}

func (m *Modulo) reconciliarHTTP(w http.ResponseWriter, r *http.Request) {
	foto, tamanho, ok := permPagina(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	q := r.URL.Query()
	rec, err := m.Reconciliar(r.Context(), quem, foto, q.Get("categoria"), q.Get("cursor"), tamanho)
	ids := make([]string, 0, len(rec.Itens))
	for _, it := range rec.Itens {
		ids = append(ids, it.IDExterno)
	}
	m.permAuditar(r, quem, Auditoria{Ferramenta: "reconciliar_fotografia", FotografiaID: foto, Itens: len(rec.Itens),
		Fontes: ids, Assinatura: rec.Assinatura, Parametros: permParametros(map[string]any{"categoria": q.Get("categoria"),
			"tamanho": tamanho})}, err)
	permResponder(w, r, "reconciliar fotografia", rec, err)
}

// permAuditar grava a chamada da rota com origem http; o resultado sai do erro (negada, recusada ou erro).
func (m *Modulo) permAuditar(r *http.Request, quem sessao.Identidade, a Auditoria, err error) {
	if m.auditar == nil {
		return
	}
	a.Origem, a.Resultado = "http", "ok"
	var inval ErrPedidoInvalido
	switch {
	case errors.Is(err, ErrNaoEncontrado):
		a.Resultado, a.Motivo = "negada", "fotografia não encontrada"
	case errors.Is(err, ErrPermissoesMudaram):
		a.Resultado, a.Motivo = "recusada", "versão das permissões mudou"
	case errors.Is(err, ErrCursorInvalido):
		a.Resultado, a.Motivo = "recusada", "cursor inválido"
	case errors.As(err, &inval):
		a.Resultado, a.Motivo = "recusada", inval.Motivo
	case err != nil:
		a.Resultado, a.Motivo = "erro", "falha interna"
	}
	m.auditar(r.Context(), quem, a)
}

// permParametros serializa os parâmetros normalizados (só estados, ids e números; nunca nome de cliente).
func permParametros(v map[string]any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

// permResponder traduz os erros do módulo; o resto é 500 com o detalhe só no log.
func permResponder(w http.ResponseWriter, r *http.Request, onde string, corpo any, err error) {
	var inval ErrPedidoInvalido
	switch {
	case err == nil:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(corpo)
	case errors.Is(err, ErrNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "Fotografia não encontrada")
	case errors.Is(err, ErrPermissoesMudaram):
		sessao.Problema(w, http.StatusConflict, "As permissões mudaram; recarregue e valide de novo")
	case errors.Is(err, ErrCursorInvalido):
		sessao.Problema(w, http.StatusBadRequest, "cursor inválido")
	case errors.As(err, &inval):
		sessao.Problema(w, http.StatusBadRequest, inval.Motivo)
	default:
		slog.ErrorContext(r.Context(), onde, "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "Erro interno")
	}
}
