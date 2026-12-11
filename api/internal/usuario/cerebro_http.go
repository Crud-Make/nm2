package usuario

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type estadoCerebroJSON struct {
	Definida      bool       `json:"definida"`
	SouDono       bool       `json:"souDono"`
	DestravadoAte *time.Time `json:"destravadoAte,omitempty"`
}

// RotasCerebro são as rotas da senha do segundo cérebro (spec 065); x-agente: nao.
func (m *Modulo) RotasCerebro() []rota.Rota {
	p := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return limitarCorpo(corpoMaxConfig, sessao.Proteger(m.validador, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h))
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/cerebro", Handler: p(120, m.verCerebroHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/cerebro/senha", Handler: p(5, m.definirCerebroHTTP)},
		{Metodo: http.MethodPut, Caminho: "/v1/cerebro/senha", Handler: p(5, m.trocarCerebroHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/cerebro/destravar", Handler: p(10, m.destravarCerebroHTTP)},
	}
}

func (m *Modulo) verCerebroHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	e, err := m.VerCerebro(r.Context(), quem)
	if err != nil {
		falharConfig(w, r, "ver cérebro", err)
		return
	}
	responderCerebro(w, e)
}

func (m *Modulo) definirCerebroHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	var p struct{ Senha string }
	if !lerJSON(w, r, &p) {
		return
	}
	m.concluirCerebro(w, r, m.DefinirCerebro(r.Context(), quem, p.Senha))
}

func (m *Modulo) trocarCerebroHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	var p struct{ SenhaAtual, SenhaNova string }
	if !lerJSON(w, r, &p) {
		return
	}
	m.concluirCerebro(w, r, m.TrocarCerebro(r.Context(), quem, p.SenhaAtual, p.SenhaNova))
}

func (m *Modulo) destravarCerebroHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	var p struct{ Senha string }
	if !lerJSON(w, r, &p) {
		return
	}
	ate, err := m.DestravarCerebro(r.Context(), quem, p.Senha)
	if err != nil {
		m.concluirCerebro(w, r, err)
		return
	}
	responderCerebro(w, EstadoCerebro{Definida: true, SouDono: true, DestravadoAte: &ate})
}

// concluirCerebro traduz o erro do caso de uso; sucesso sem corpo é 204. A senha nunca vai para o log.
func (m *Modulo) concluirCerebro(w http.ResponseWriter, r *http.Request, err error) {
	var esgotado errEsgotado
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.As(err, &esgotado):
		sessao.Recusar(w, esgotado.espera)
	case errors.Is(err, errSenhaAtual):
		sessao.Problema(w, http.StatusUnprocessableEntity, "Senha do segundo cérebro incorreta")
	case errors.Is(err, ErrSenhaFraca):
		sessao.Problema(w, http.StatusUnprocessableEntity, "A senha precisa ter de 8 a 128 caracteres e ser diferente do email")
	case errors.Is(err, errCerebroDefinida):
		sessao.Problema(w, http.StatusConflict, errCerebroDefinida.Error())
	case errors.Is(err, errCerebroSemSenha):
		sessao.Problema(w, http.StatusConflict, errCerebroSemSenha.Error())
	case errors.Is(err, errCerebroNaoDono):
		sessao.Problema(w, http.StatusForbidden, errCerebroNaoDono.Error())
	default:
		falharConfig(w, r, "senha do cérebro", err)
	}
}

func responderCerebro(w http.ResponseWriter, e EstadoCerebro) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(estadoCerebroJSON(e)) // cliente que já foi embora não é erro
}
