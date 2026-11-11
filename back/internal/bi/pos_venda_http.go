package bi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxContato é o corpo-max do registro: ids, motivo, ocasião, canal e observação curta.
const corpoMaxContato = 4096

func (m *Modulo) posVendaHTTP(w http.ResponseWriter, r *http.Request) {
	janela := 30
	if s := r.URL.Query().Get("janela"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || !JanelasPosVenda[n] {
			sessao.Problema(w, http.StatusUnprocessableEntity, "A janela é de 7, 30, 60 ou 90 dias")
			return
		}
		janela = n
	}
	tenant, _ := sessao.TenantID(r.Context())
	p, err := m.PosVenda(r.Context(), tenant, janela)
	if err != nil {
		falhar(w, r, "painel do pós-venda", err)
		return
	}
	responder(w, p)
}

// limitarContato recusa com 413 o corpo grande antes da sessão, como limitarCorpo faz na leitura.
func limitarContato(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMaxContato {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, corpoMaxContato)
		h(w, r)
	}
}

func (m *Modulo) registrarContatoHTTP(w http.ResponseWriter, r *http.Request) {
	var n NovoContato
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&n); err != nil {
		recusarCorpo(w, err)
		return
	}
	id, _ := sessao.Ler(r.Context())
	c, err := m.RegistrarContato(r.Context(), id.TenantID, id.UsuarioID, n)
	switch {
	case errors.Is(err, ErrContatoInvalido):
		sessao.Problema(w, http.StatusUnprocessableEntity, "Motivo, ocasião ou canal inválido")
	case errors.Is(err, ErrJaRegistrado):
		sessao.Problema(w, http.StatusConflict, "Este contato já foi registrado")
	case errors.Is(err, ErrClienteNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "Cliente não encontrado")
	case err != nil:
		falhar(w, r, "registrar contato do pós-venda", err)
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(c); err != nil {
			slog.WarnContext(r.Context(), "bi: escrever resposta", "erro", err) // cliente que já foi embora
		}
	}
}
