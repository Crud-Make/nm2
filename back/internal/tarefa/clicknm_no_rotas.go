package tarefa

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpo-max do contrato nas rotas do nó da 055-A2.
const (
	corpoMaxFuncoes = 1024
	corpoMaxCopiaNo = 256
)

// RotasClickNMNo entrega funções ligáveis, arquivar, lixeira, duplicar e templates de estrutura do espaço, pasta e
// lista (spec 055-A2, itens 2, 8 e 9): o gestor configura, o atendente lê as funções e os templates.
func RotasClickNMNo(v sessao.Validador, b Transacional) []rota.Rota {
	proteger := func(minimo sessao.Papel, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, minimo, limite.Novo(porMinuto, time.Minute), h)
	}
	gerir := func(h http.HandlerFunc) http.HandlerFunc { return proteger(sessao.Gestor, 30, h) }
	const no = "/v1/clicknm/{donoTipo}/{id}"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: no + "/funcoes", Handler: proteger(sessao.Atendente, 120, verFuncoesHTTP(b))},
		{Metodo: http.MethodPut, Caminho: no + "/funcoes", Handler: limitarCorpo(corpoMaxFuncoes, gerir(ajustarFuncoesHTTP(b)))},
		{Metodo: http.MethodPut, Caminho: no + "/arquivar", Handler: gerir(arquivarNoHTTP(b, true))},
		{Metodo: http.MethodPut, Caminho: no + "/desarquivar", Handler: gerir(arquivarNoHTTP(b, false))},
		{Metodo: http.MethodDelete, Caminho: no, Handler: gerir(apagarNoHTTP(b))},
		{Metodo: http.MethodPost, Caminho: no + "/restaurar", Handler: gerir(restaurarNoHTTP(b))},
		{Metodo: http.MethodPost, Caminho: no + "/duplicar", Handler: limitarCorpo(corpoMaxCopiaNo, proteger(sessao.Gestor, 10, duplicarNoHTTP(b)))},
		{Metodo: http.MethodPost, Caminho: no + "/salvar-como-template", Handler: limitarCorpo(corpoMaxCopiaNo, proteger(sessao.Gestor, 10, salvarTemplateHTTP(b)))},
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/modelos-estrutura", Handler: proteger(sessao.Atendente, 120, listarModelosEstruturaHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/lixeira", Handler: proteger(sessao.Gestor, 60, lixeiraHTTP(b))},
	}
}

func verFuncoesHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tipo, id, ok := donoDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		f, err := VerFuncoes(r.Context(), b, quem, tipo, id)
		if err != nil {
			falharClickNM(w, r, "ver funções", err)
			return
		}
		responder(w, http.StatusOK, f)
	}
}

// O PUT é idempotente pela semântica (o mesmo corpo não grava de novo); a Idempotency-Key só tem o formato conferido.
func ajustarFuncoesHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := chaveValidaOuRecusa(w, r); !ok {
			return
		}
		tipo, id, ok := donoVisivel(w, r, b)
		if !ok {
			return
		}
		var pedido map[string]bool
		if err := lerCorpo(r, &pedido); err != nil || len(pedido) == 0 {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		f, err := AjustarFuncoes(r.Context(), b, quem, tipo, id, pedido)
		if err != nil {
			falharClickNM(w, r, "ajustar funções", err)
			return
		}
		responder(w, http.StatusOK, f)
	}
}

func arquivarNoHTTP(b Transacional, arquivar bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := chaveValidaOuRecusa(w, r); !ok {
			return
		}
		tipo, id, ok := donoDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		n, err := ArquivarNo(r.Context(), b, quem, tipo, id, arquivar)
		if err != nil {
			falharClickNM(w, r, "arquivar nó", err)
			return
		}
		responder(w, http.StatusOK, n)
	}
}

func restaurarNoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := chaveValidaOuRecusa(w, r); !ok {
			return
		}
		tipo, id, ok := donoDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		n, err := RestaurarNo(r.Context(), b, quem, tipo, id)
		if err != nil {
			falharClickNM(w, r, "restaurar nó", err)
			return
		}
		responder(w, http.StatusOK, n)
	}
}

func lixeiraHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		itens, err := ListarLixeira(r.Context(), b, tenant, time.Now())
		if err != nil {
			falharClickNM(w, r, "lixeira", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": itens})
	}
}
