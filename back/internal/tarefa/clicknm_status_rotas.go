package tarefa

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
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

// donoDoCaminho lê o {donoTipo} e o {id}; um ou outro inválido é 404, como o inexistente.
func donoDoCaminho(w http.ResponseWriter, r *http.Request) (string, pgtype.UUID, bool) {
	tipo, ok := tipoDoCaminho[r.PathValue("donoTipo")]
	id, okID := noDoCaminho(w, r)
	if okID && !ok {
		sessao.Problema(w, http.StatusNotFound, tituloNoNaoEncontrado)
	}
	return tipo, id, ok && okID
}

func verStatusHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tipo, id, ok := donoDoCaminho(w, r)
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

// O PUT é idempotente pela semântica: o mesmo corpo dá o mesmo resultado (o mesmo lugar não publica de novo); a
// Idempotency-Key só tem o formato conferido, sem tabela.
func ajustarStatusHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := chaveValidaOuRecusa(w, r); !ok {
			return
		}
		tipo, id, ok := donoVisivel(w, r, b)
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
		chave, ok := chaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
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
		m, err := SalvarModelo(r.Context(), b, quem, c.Nome, c.DonoTipo, c.DonoID, chave)
		if err != nil {
			falharClickNM(w, r, "salvar modelo", err)
			return
		}
		responder(w, http.StatusCreated, m)
	}
}

// O PUT é idempotente pela semântica: o mesmo corpo dá o mesmo resultado (o mesmo lugar não publica de novo); a
// Idempotency-Key só tem o formato conferido, sem tabela.
func lugarHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := chaveValidaOuRecusa(w, r); !ok {
			return
		}
		id, ok := tarefaDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c struct {
			StatusID pgtype.UUID `json:"statusId"`
			ListaID  pgtype.UUID `json:"listaId"`
			Posicao  *Posicao    `json:"posicao"`
		}
		if err := lerCorpo(r, &c); err != nil || !c.StatusID.Valid {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		t, err := mudarLugar(r.Context(), b, quem, id, c.StatusID, c.ListaID, c.Posicao)
		if err != nil {
			falharClickNM(w, r, "mudar lugar", err)
			return
		}
		responder(w, http.StatusOK, t)
	}
}
