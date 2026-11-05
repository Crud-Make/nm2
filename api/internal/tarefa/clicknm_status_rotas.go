package tarefa

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpo-max do contrato nas rotas de status do ClickNM.
const (
	corpoMaxAjusteStatus = 8192
	corpoMaxModelo       = 1024
	corpoMaxLugar        = 512
)

// tipoDoCaminho traduz o {donoTipo} do caminho para o tipo do nó.
var tipoDoCaminho = map[string]string{"espacos": noEspaco, "pastas": noPasta, "listas": noLista}

// RotasClickNMStatus entrega status por nó, templates e o lugar da tarefa (spec 055-A1, itens 3 a 6).
func RotasClickNMStatus(v sessao.Validador, b Transacional) []rota.Rota {
	proteger := func(minimo sessao.Papel, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, minimo, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/{donoTipo}/{id}/status", Handler: proteger(sessao.Atendente, 120, verStatusHTTP(b))},
		{Metodo: http.MethodPut, Caminho: "/v1/clicknm/{donoTipo}/{id}/status", Handler: limitarCorpo(corpoMaxAjusteStatus, proteger(sessao.Gestor, 30, ajustarStatusHTTP(b)))},
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/modelos-status", Handler: proteger(sessao.Atendente, 120, listarModelosHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/modelos-status", Handler: limitarCorpo(corpoMaxModelo, proteger(sessao.Gestor, 30, salvarModeloHTTP(b)))},
		{Metodo: http.MethodPut, Caminho: "/v1/clicknm/tarefas/{id}/lugar", Handler: limitarCorpo(corpoMaxLugar, proteger(sessao.Atendente, 30, lugarHTTP(b)))},
	}
}

func noDoCaminho(w http.ResponseWriter, r *http.Request) (string, pgtype.UUID, bool) {
	tipo, ok := tipoDoCaminho[r.PathValue("donoTipo")]
	id, okID := idDoCaminho(w, r)
	if okID && !ok {
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
	}
	return tipo, id, ok && okID
}

func verStatusHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tipo, id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		c, err := VerStatus(r.Context(), b, quem, tipo, id)
		if err != nil {
			falharClickNM(w, r, "ver status", err)
			return
		}
		responder(w, http.StatusOK, c)
	}
}

func ajustarStatusHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tipo, id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		var p PedidoStatus
		if err := lerCorpo(r, &p); err != nil || p.Proprios == nil || (*p.Proprios && p.Status == nil) || len(p.Status) > 50 || len(p.Mapa) > 50 {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		c, err := AjustarStatus(r.Context(), b, quem, tipo, id, p)
		if err != nil {
			falharClickNM(w, r, "ajustar status", err)
			return
		}
		responder(w, http.StatusOK, c)
	}
}

func listarModelosHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		m, err := ListarModelos(r.Context(), b, tenant)
		if err != nil {
			falharClickNM(w, r, "listar modelos", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": m})
	}
}

func salvarModeloHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Nome     string      `json:"nome"`
			DonoTipo string      `json:"donoTipo"`
			DonoID   pgtype.UUID `json:"donoId"`
		}
		tipos := map[string]bool{noEspaco: true, noPasta: true, noLista: true}
		if err := lerCorpo(r, &c); err != nil || !tipos[c.DonoTipo] || !c.DonoID.Valid {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		m, err := SalvarModelo(r.Context(), b, quem, c.Nome, c.DonoTipo, c.DonoID)
		if err != nil {
			falharClickNM(w, r, "salvar modelo", err)
			return
		}
		responder(w, http.StatusCreated, m)
	}
}

func lugarHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefaDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c struct {
			StatusID pgtype.UUID `json:"statusId"`
			ListaID  pgtype.UUID `json:"listaId"`
		}
		if err := lerCorpo(r, &c); err != nil || !c.StatusID.Valid {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		t, err := MudarLugar(r.Context(), b, quem, id, c.StatusID, c.ListaID)
		if err != nil {
			falharClickNM(w, r, "mudar lugar", err)
			return
		}
		responder(w, http.StatusOK, t)
	}
}

// falharClickNM responde 422 da regra (com faltam), 400 do pedido, 409 da corrida e cai no falhar do módulo.
func falharClickNM(w http.ResponseWriter, r *http.Request, onde string, err error) {
	if e, ok := errors.AsType[*ErrRegraStatus](err); ok {
		problema422(w, e)
		return
	}
	if errors.Is(err, ErrPedidoInvalido) {
		sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
		return
	}
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok && (pe.Code == "40001" || pe.Code == "40P01") {
		sessao.Problema(w, http.StatusConflict, "A tarefa mudou ao mesmo tempo; tente de novo")
		return
	}
	falhar(w, r, onde, err)
}

func problema422(w http.ResponseWriter, e *ErrRegraStatus) {
	corpo := map[string]any{"type": "about:blank", "title": e.Titulo, "status": http.StatusUnprocessableEntity}
	if len(e.Faltam) > 0 {
		corpo["faltam"] = e.Faltam
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusUnprocessableEntity)
	_ = json.NewEncoder(w).Encode(corpo) // cliente que já foi embora
}
