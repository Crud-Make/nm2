package historico

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoConsulta é o corpo-max do contrato nas rotas de consulta.
const corpoConsulta = 16 << 10

// RotasRegistros entrega contagem, lista e valores dos filtros (spec 094, cenários 17 a 26): papel atendente,
// 120 por minuto por sessão; desligada a chave, 404.
func (m *Modulo) RotasRegistros(v sessao.Validador) []rota.Rota {
	proteger := func(h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/historico/registros/contagem", Handler: sessao.LimitarCorpo(corpoConsulta, proteger(m.contagemHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/historico/registros/lista", Handler: sessao.LimitarCorpo(corpoConsulta, proteger(m.listaHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/historico/registros/valores-dos-filtros", Handler: proteger(m.valoresHTTP)},
	}
}

func (m *Modulo) contagemHTTP(w http.ResponseWriter, r *http.Request) {
	quem, c, ok := m.abrirConsulta(w, r, "contar_registros")
	if !ok {
		return
	}
	saida, err := m.Contar(r.Context(), quem, c)
	if err != nil {
		m.recusarConsulta(w, r, quem, "contar_registros", c.Base, err)
		return
	}
	m.auditarOK(r, quem, "contar_registros", parametrosDe(c, saida.FiltrosAplicados), saida.Base, saida.Fotografia,
		saida.Total, saida.Assinatura, nil)
	responderRegistros(w, http.StatusOK, saida)
}

func (m *Modulo) listaHTTP(w http.ResponseWriter, r *http.Request) {
	quem, c, ok := m.abrirConsulta(w, r, "listar_registros")
	if !ok {
		return
	}
	saida, err := m.Listar(r.Context(), quem, c)
	if err != nil {
		m.recusarConsulta(w, r, quem, "listar_registros", c.Base, err)
		return
	}
	ids := make([]string, 0, len(saida.Itens))
	for _, i := range saida.Itens {
		ids = append(ids, i.IDExterno)
	}
	m.auditarOK(r, quem, "listar_registros", parametrosDe(c, nil), saida.Base, saida.Fotografia, saida.Total,
		saida.Assinatura, ids)
	responderRegistros(w, http.StatusOK, saida)
}

func (m *Modulo) valoresHTTP(w http.ResponseWriter, r *http.Request) {
	quem, ok := m.conferirLigada(w, r, "valores_dos_filtros")
	if !ok {
		return
	}
	q := r.URL.Query()
	foto, err := lerUUID(q.Get("fotografiaId"))
	if err == nil {
		var v Valores
		if v, err = m.ValoresDosFiltros(r.Context(), quem, q.Get("entidade"), q.Get("base"), foto); err == nil {
			m.auditarOK(r, quem, "valores_dos_filtros", nil, q.Get("base"), nil, 0, "", nil)
			responderRegistros(w, http.StatusOK, v)
			return
		}
	}
	m.recusarConsulta(w, r, quem, "valores_dos_filtros", q.Get("base"), err)
}

// conferirLigada lê a chave a cada chamada: desligada responde 404, como rota inexistente (cenário 33).
func (m *Modulo) conferirLigada(w http.ResponseWriter, r *http.Request, ferramenta string) (sessao.Identidade, bool) {
	quem, _ := sessao.Ler(r.Context())
	ligada, err := m.Ligada(r.Context(), quem.TenantID)
	if err != nil {
		slog.ErrorContext(r.Context(), "historico: ler a chave", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return quem, false
	}
	if !ligada {
		m.auditarFalha(r, quem, ferramenta, "", "recusada", "consulta_estruturada_desligada")
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return quem, false
	}
	return quem, true
}

// abrirConsulta confere a chave e lê o corpo estrito (campo fora do contrato é 400; corpo grande, 413).
func (m *Modulo) abrirConsulta(w http.ResponseWriter, r *http.Request, ferramenta string) (sessao.Identidade, Consulta, bool) {
	var c Consulta
	quem, ok := m.conferirLigada(w, r, ferramenta)
	if !ok {
		return quem, c, false
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		var grande *http.MaxBytesError
		if errors.As(err, &grande) {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		} else {
			sessao.Problema(w, http.StatusBadRequest, "consulta invalida")
		}
		m.auditarFalha(r, quem, ferramenta, "", "erro", "consulta_invalida")
		return quem, c, false
	}
	return quem, c, true
}

func responderRegistros(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(corpo) // cliente que já foi embora não é erro
}
