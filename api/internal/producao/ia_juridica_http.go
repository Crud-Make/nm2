package producao

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxIA é o corpo-max do contrato: pergunta, 12 falas e anexo, cada um até 24.000 caracteres.
const corpoMaxIA = 524288

// Rotas entrega a IA Jurídica (spec 034-C), protegida por sessão, papel e limite por sessão.
func (s *IAJuridica) Rotas(v sessao.Validador) []rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(20, time.Minute), s.perguntarHTTP)
	return append([]rota.Rota{{Metodo: http.MethodPost, Caminho: "/v1/ia-juridica/perguntar", Handler: limitarCorpo(corpoMaxIA, h)}},
		s.rotasDoCaco(v)...)
}

func (s *IAJuridica) perguntarHTTP(w http.ResponseWriter, r *http.Request) {
	var p Pergunta
	if err := lerCorpo(r, &p); err != nil {
		recusarCorpo(w, err)
		return
	}
	if len([]rune(p.Pergunta)) > maxAnexo || !historicoValido(p.Historico) {
		sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
		return
	}
	resposta, err := s.Perguntar(r.Context(), identidade(r).TenantID, p)
	var eia *ErroIA
	switch {
	case errors.Is(err, errPerguntaVazia):
		sessao.Problema(w, http.StatusUnprocessableEntity, tituloPerguntaVazia)
	case errors.As(err, &eia):
		slog.WarnContext(r.Context(), "ia jurídica: sem resposta", "motivo", eia.Motivo, "erro", eia.causa)
		problemaIA(w, eia.Motivo)
	case err != nil:
		falhar(w, r, "ia jurídica", err)
	default:
		responder(w, http.StatusOK, map[string]string{"resposta": resposta})
	}
}

// historicoValido confere o enum do papel e os 24.000 caracteres por fala do contrato.
func historicoValido(h []MensagemIA) bool {
	for _, m := range h {
		if m.Papel != "usuario" && m.Papel != "assistente" || len([]rune(m.Texto)) > maxAnexo {
			return false
		}
	}
	return true
}

// problemaIA responde 503 com o motivo (contrato); o motivo é sempre uma constante do código.
func problemaIA(w http.ResponseWriter, motivo string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusServiceUnavailable)
	corpo := `{"status":503,"title":"A IA não respondeu","motivo":` + strconv.Quote(motivo) + `}`
	_, _ = w.Write([]byte(corpo)) // cliente que já foi embora não é erro
}
