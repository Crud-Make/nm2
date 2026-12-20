package calculo

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// x-limites das operações da spec 094 no contrato.
const (
	corpoMaxCalcular = 256 << 10
	corpoMaxAnexar   = 256
	prazoCalcular    = 30 * time.Second
	prazoArquivo     = 60 * time.Second
)

// RotasCalculos entrega as seis operações da spec 094 com sessão, papel atendente, limite por sessão, corpo-max e
// timeout do contrato; o trabalho é do Servico, as mesmas chamadas do Caco.
func RotasCalculos(v sessao.Validador, s *Servico) []rota.Rota {
	proteger := func(maximo int64, porMinuto int, prazo time.Duration, h http.HandlerFunc) http.HandlerFunc {
		return limitarCorpo(maximo, sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), comPrazo(prazo, h)))
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/calculos/tipos", Handler: proteger(0, 120, 0, tiposHTTP(s))},
		{Metodo: http.MethodGet, Caminho: "/v1/calculos", Handler: proteger(0, 120, 0, listarCalculosHTTP(s))},
		{Metodo: http.MethodPost, Caminho: "/v1/calculos", Handler: proteger(corpoMaxCalcular, 30, prazoCalcular, calcularHTTP(s))},
		{Metodo: http.MethodGet, Caminho: "/v1/calculos/{id}", Handler: proteger(0, 120, 0, obterCalculoHTTP(s))},
		{Metodo: http.MethodGet, Caminho: "/v1/calculos/{id}/arquivo", Handler: proteger(0, 20, prazoArquivo, exportarCalculoHTTP(s))},
		{Metodo: http.MethodPost, Caminho: "/v1/calculos/{id}/anexar", Handler: proteger(corpoMaxAnexar, 20, prazoArquivo, anexarCalculoHTTP(s))},
	}
}

// comPrazo dá o timeout do contrato ao contexto da requisição; zero deixa como veio.
func comPrazo(prazo time.Duration, h http.HandlerFunc) http.HandlerFunc {
	if prazo == 0 {
		return h
	}
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancelar := context.WithTimeout(r.Context(), prazo)
		defer cancelar()
		h(w, r.WithContext(ctx))
	}
}

// responderErroDoCalculo traduz o erro do serviço para o ProblemaDoCalculo do contrato.
func responderErroDoCalculo(w http.ResponseWriter, r *http.Request, err error) {
	if c, ok := errors.AsType[*motor.ErroDeCampo](err); ok {
		problemaDeCampo(w, c.Campo, c.Motivo)
		return
	}
	if f, ok := errors.AsType[*motor.ErroDeIndices](err); ok {
		responderCom(w, http.StatusUnprocessableEntity, "application/problem+json", map[string]any{
			"status": http.StatusUnprocessableEntity, "title": "Índices faltando", "detail": detalheDosIndices(f), "faltando": f.Faltando})
		return
	}
	switch {
	case errors.Is(err, motor.ErrTipoDesconhecido):
		problemaDeCampo(w, "tipo", "tipo de cálculo desconhecido")
	case errors.Is(err, motor.ErrNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "calculo nao encontrado")
	case errors.Is(err, motor.ErrSemVinculo):
		sessao.Problema(w, http.StatusUnprocessableEntity, "Cálculo sem processo nem cliente")
	case errors.Is(err, motor.ErrPDFIndisponivel):
		sessao.Problema(w, http.StatusServiceUnavailable, "PDF indisponível agora; baixe o Word")
	case errors.Is(err, errFormatoInvalido):
		sessao.Problema(w, http.StatusBadRequest, "formato deve ser pdf, docx ou xlsx")
	case errors.Is(err, context.DeadlineExceeded):
		sessao.Problema(w, http.StatusServiceUnavailable, "o cálculo passou do tempo; tente de novo")
	default:
		slog.ErrorContext(r.Context(), "calculo: falha", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

func problemaDeCampo(w http.ResponseWriter, campo, motivo string) {
	responderCom(w, http.StatusUnprocessableEntity, "application/problem+json", map[string]any{
		"status": http.StatusUnprocessableEntity, "title": "Dado inválido", "detail": motivo, "campo": campo, "motivo": motivo})
}

// detalheDosIndices é "falta <série> de <mês>; o Banco Central ainda não publicou" (cenário 38).
func detalheDosIndices(f *motor.ErroDeIndices) string {
	partes := make([]string, 0, len(f.Faltando))
	for _, x := range f.Faltando {
		partes = append(partes, x.Serie+" de "+strings.Join(x.Meses, ", "))
	}
	return "falta " + strings.Join(partes, " e ") + "; o Banco Central ainda não publicou"
}
