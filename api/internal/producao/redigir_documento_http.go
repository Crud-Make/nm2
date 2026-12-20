package producao

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpo-max do contrato: 300KB no redigir e 64KB no reescrever (spec 090), 8KB no ajustar (spec 093).
const (
	corpoMaxRedigir    = 300 * 1024
	corpoMaxReescrever = 64 * 1024
	corpoMaxAjustar    = 8192
)

// rotasDoCaco entrega o Caco da Produção Jurídica (specs 090 e 093), por sessão, papel e limite por sessão.
func (s *IAJuridica) rotasDoCaco(v sessao.Validador) []rota.Rota {
	redigir := sessao.Proteger(v, sessao.Atendente, limite.Novo(10, time.Minute), s.redigirHTTP)
	reescrever := sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), s.reescreverHTTP)
	ajustar := sessao.Proteger(v, sessao.Atendente, limite.Novo(20, time.Minute), s.ajustarHTTP)
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/documentos-producao/redigir", Handler: limitarCorpo(corpoMaxRedigir, redigir)},
		{Metodo: http.MethodPost, Caminho: "/v1/documentos-producao/{id}/reescrever-trecho", Handler: limitarCorpo(corpoMaxReescrever, reescrever)},
		{Metodo: http.MethodPost, Caminho: "/v1/documentos-producao/{id}/ajustar", Handler: limitarCorpo(corpoMaxAjustar, ajustar)},
	}
}

type corpoRedigir struct {
	Categoria     string         `json:"categoria"`
	TipoDocumento string         `json:"tipoDocumento"`
	Area          string         `json:"area"`
	Pedido        string         `json:"pedido"`
	ClienteID     string         `json:"clienteId"`
	ProcessoID    string         `json:"processoId"`
	Anexos        []AnexoRedigir `json:"anexos"`
}

func (s *IAJuridica) redigirHTTP(w http.ResponseWriter, r *http.Request) {
	var c corpoRedigir
	if err := lerCorpo(r, &c); err != nil {
		recusarCorpo(w, err)
		return
	}
	p := PedidoRedigir{Categoria: c.Categoria, TipoDocumento: c.TipoDocumento, Area: c.Area, Pedido: c.Pedido, Anexos: c.Anexos}
	if !uuidOpcional(c.ClienteID, &p.ClienteID) || !uuidOpcional(c.ProcessoID, &p.ProcessoID) {
		sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
		return
	}
	if chave := r.Header.Get("Idempotency-Key"); chave != "" {
		var u pgtype.UUID
		if u.Scan(chave) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key inválida")
			return
		}
		p.ChaveIdempotencia = u.String()
	}
	quem := identidade(r)
	p.AutorID = quem.UsuarioID
	d, err := s.Redigir(r.Context(), quem.TenantID, p)
	if err == nil {
		responder(w, http.StatusCreated, d)
		return
	}
	responderErroCaco(w, r, "redigir", err)
}

type corpoReescrever struct {
	Trecho    string `json:"trecho"`
	Instrucao string `json:"instrucao"`
}

func (s *IAJuridica) reescreverHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	var c corpoReescrever
	if err := lerCorpo(r, &c); err != nil {
		recusarCorpo(w, err)
		return
	}
	texto, err := s.ReescreverTrecho(r.Context(), identidade(r).TenantID, id, c.Trecho, c.Instrucao)
	if err == nil {
		responder(w, http.StatusOK, map[string]string{"texto": texto})
		return
	}
	responderErroCaco(w, r, "reescrever trecho", err)
}

type corpoAjustar struct {
	Instrucao string `json:"instrucao"`
}

func (s *IAJuridica) ajustarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	var c corpoAjustar
	if err := lerCorpo(r, &c); err != nil {
		recusarCorpo(w, err)
		return
	}
	a, err := s.AjustarDocumento(r.Context(), identidade(r).TenantID, id, c.Instrucao)
	if err == nil {
		responder(w, http.StatusOK, a)
		return
	}
	responderErroCaco(w, r, "ajustar documento", err)
}

// responderErroCaco traduz cada erro do Caco da Produção num status do contrato (spec 090, item 8).
func responderErroCaco(w http.ResponseWriter, r *http.Request, onde string, err error) {
	var eia *ErroIA
	switch {
	case errors.Is(err, ErrPedidoInvalido):
		sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
	case errors.Is(err, ErrInstrucaoVazia):
		sessao.Problema(w, http.StatusUnprocessableEntity, "Escreva o que o Caco deve ajustar.")
	case errors.Is(err, ErrAnexosGrandes):
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "Os anexos passam de 60.000 caracteres")
	case errors.Is(err, ErrNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "Documento não encontrado")
	case errors.Is(err, ErrClienteNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "Cliente não encontrado")
	case errors.Is(err, ErrProcessoNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "Processo não encontrado")
	case errors.Is(err, ErrTetoIA):
		sessao.Problema(w, http.StatusPaymentRequired, "O limite de gasto com IA do mês acabou")
	case errors.Is(err, context.DeadlineExceeded):
		slog.WarnContext(r.Context(), "caco produção: passou do prazo", "onde", onde)
		sessao.Problema(w, http.StatusGatewayTimeout, "O Caco demorou demais; nada foi gravado")
	case errors.As(err, &eia):
		slog.WarnContext(r.Context(), "caco produção: sem resposta", "onde", onde, "motivo", eia.Motivo, "erro", eia.causa)
		problemaIA(w, eia.Motivo)
	default:
		falhar(w, r, onde, err)
	}
}
