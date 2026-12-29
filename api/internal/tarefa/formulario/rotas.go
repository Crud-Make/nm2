package formulario

import (
	"context"
	"errors"
	"mime"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// corpo-max do contrato no POST e no PATCH do formulário; o envio público em JSON fica nele, e o multipart no corpoMaxEnvio.
const corpoMaxFormulario = 65536

// RotasClickNMFormularios entrega os formulários do ClickNM (spec 055-F): as do gestor, a capa e as três públicas.
func RotasClickNMFormularios(v sessao.Validador, b tarefa.Transacional, pf PortasFormulario) []rota.Rota {
	p := func(papel sessao.Papel, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, papel, limite.Novo(porMinuto, time.Minute), h)
	}
	at, ge := sessao.Atendente, sessao.Gestor
	porIP := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.LimitarPorIP(limite.Novo(porMinuto, time.Minute), h)
	}
	const lista, um, publico = "/v1/clicknm/listas/{id}/formularios", "/v1/clicknm/formularios/{id}", "/v1/publico/formulario/{token}"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: lista, Handler: p(at, 120, listarFormulariosHTTP(b))},
		{Metodo: http.MethodPost, Caminho: lista, Handler: tarefa.LimitarCorpo(corpoMaxFormulario, p(ge, 30, criarFormularioHTTP(b)))},
		{Metodo: http.MethodGet, Caminho: um, Handler: p(at, 120, formularioHTTP(b, "ver formulário", VerFormulario))},
		{Metodo: http.MethodPatch, Caminho: um, Handler: tarefa.LimitarCorpo(corpoMaxFormulario, p(ge, 60, editarFormularioHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: um, Handler: p(ge, 30, apagarFormularioHTTP(b))},
		{Metodo: http.MethodPost, Caminho: um + "/publicar", Handler: p(ge, 30, formularioHTTP(b, "publicar formulário", PublicarFormulario))},
		{Metodo: http.MethodPost, Caminho: um + "/despublicar", Handler: p(ge, 30, formularioHTTP(b, "despublicar formulário", DespublicarFormulario))},
		{Metodo: http.MethodPost, Caminho: um + "/novo-token", Handler: p(ge, 10, formularioHTTP(b, "trocar token do formulário", NovoTokenFormulario))},
		{Metodo: http.MethodPost, Caminho: um + "/capa", Handler: tarefa.LimitarCorpo(corpoMaxCapaFormulario, p(ge, 20, subirCapaFormularioHTTP(b, pf.Arquivos)))},
		{Metodo: http.MethodDelete, Caminho: um + "/capa", Handler: p(ge, 20, apagarCapaFormularioHTTP(b, pf.Arquivos))},
		{Metodo: http.MethodGet, Caminho: publico, Handler: porIP(60, verFormularioPublicoHTTP(b))},
		{Metodo: http.MethodPost, Caminho: publico, Handler: porIP(30, tarefa.LimitarCorpo(corpoMaxEnvio, enviarFormularioHTTP(b, pf)))},
		{Metodo: http.MethodGet, Caminho: publico + "/capa", Handler: porIP(60, verCapaPublicaHTTP(b, pf.Arquivos))},
	}
}

// responderFormulario é o responderOuFalhar com os erros do formulário (404 e o limite de envios).
func responderFormulario(w http.ResponseWriter, r *http.Request, onde string, status int, corpo any, err error) {
	switch {
	case errors.Is(err, ErrFormularioNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, tituloFormularioNaoEncontrado)
	case errors.Is(err, ErrMuitosEnvios):
		sessao.Recusar(w, janelaEnviosPor)
	default:
		tarefa.ResponderOuFalhar(w, r, onde, status, corpo, err)
	}
}

// formularioDoCaminho lê o {id}; inválido é 404, como o inexistente.
func formularioDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloFormularioNaoEncontrado)
		return id, false
	}
	return id, true
}

func listarFormulariosHTTP(b tarefa.Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefa.NoDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		itens, err := ListarFormularios(r.Context(), b, quem, id)
		responderFormulario(w, r, "listar formulários", http.StatusOK, map[string]any{"itens": itens}, err)
	}
}

// criarFormularioHTTP acha a lista antes do corpo: a de outro tenant é 404, nunca 400.
func criarFormularioHTTP(b tarefa.Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chave, ok := tarefa.ChaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		lista, ok := tarefa.NoDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := tarefa.ListaVisivel(r.Context(), db.New(b), quem, lista); err != nil {
			tarefa.FalharClickNM(w, r, "achar lista do formulário", err)
			return
		}
		var e EntradaFormulario
		if err := tarefa.LerCorpo(r, &e); err != nil {
			tarefa.RecusarCorpo(w, err)
			return
		}
		f, err := CriarFormulario(r.Context(), b, quem, lista, e, chave)
		responderFormulario(w, r, "criar formulário", http.StatusCreated, f, err)
	}
}

func editarFormularioHTTP(b tarefa.Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := formularioDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := buscarFormulario(r.Context(), db.New(b), quem, id); err != nil {
			responderFormulario(w, r, "achar formulário", 0, nil, err)
			return
		}
		var e EntradaFormulario
		if err := tarefa.LerCorpo(r, &e); err != nil {
			tarefa.RecusarCorpo(w, err)
			return
		}
		f, err := EditarFormulario(r.Context(), b, quem, id, e)
		responderFormulario(w, r, "editar formulário", http.StatusOK, f, err)
	}
}

// formularioHTTP é o handler das rotas sem corpo que devolvem o formulário (ver, publicar, despublicar, novo token).
func formularioHTTP(b tarefa.Transacional, onde string, caso func(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, id pgtype.UUID) (Formulario, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := formularioDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		f, err := caso(r.Context(), b, quem, id)
		responderFormulario(w, r, onde, http.StatusOK, f, err)
	}
}

func apagarFormularioHTTP(b tarefa.Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := formularioDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		responderFormulario(w, r, "apagar formulário", http.StatusNoContent, nil, ApagarFormulario(r.Context(), b, quem, id))
	}
}

func verFormularioPublicoHTTP(b tarefa.Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, err := VerFormularioPublico(r.Context(), b, r.PathValue("token"))
		responderFormulario(w, r, "ver formulário público", http.StatusOK, f, err)
	}
}

// enviarFormularioHTTP acha o formulário antes do corpo: token ruim é 404 mesmo com corpo inválido.
func enviarFormularioHTTP(b tarefa.Transacional, pf PortasFormulario) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.PathValue("token")
		if _, err := formularioPorToken(r.Context(), b, token); err != nil {
			responderFormulario(w, r, "achar formulário público", 0, nil, err)
			return
		}
		e, err := lerEnvio(w, r)
		if err != nil {
			tarefa.RecusarCorpo(w, err)
			return
		}
		e.IP = sessao.IPDoCliente(r)
		resp, err := EnviarFormulario(r.Context(), b, pf, token, e)
		responderFormulario(w, r, "enviar formulário", http.StatusCreated, resp, err)
	}
}

// lerEnvio lê o multipart (com arquivo ou assinatura) ou o JSON puro da F1, este ainda no limite de 64 KB.
func lerEnvio(w http.ResponseWriter, r *http.Request) (EnvioPublico, error) {
	if tipo, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); tipo == "multipart/form-data" {
		e, arqs, err := lerEnvioMultipart(r)
		return EnvioPublico{Envio: e, Arquivos: arqs}, err
	}
	r.Body = http.MaxBytesReader(w, r.Body, corpoMaxFormulario)
	var e EnvioFormulario
	if err := tarefa.LerCorpo(r, &e); err != nil || e.Respostas == nil {
		return EnvioPublico{}, errors.Join(err, errors.New("envio sem respostas"))
	}
	return EnvioPublico{Envio: e}, nil
}
