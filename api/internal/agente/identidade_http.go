package agente

import (
	"net/http"
	"strconv"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxIdentidade é o x-limites do contrato: 20.000 caracteres de até 4 bytes cabem com folga.
const corpoMaxIdentidade = 131072

type versaoIdentidadeJSON struct {
	Versao    int32     `json:"versao"`
	Texto     string    `json:"texto"`
	CriadoPor string    `json:"criadoPor,omitempty"`
	CriadoEm  time.Time `json:"criadoEm"`
}

type identidadeJSON struct {
	Publicada *versaoIdentidadeJSON  `json:"publicada,omitempty"`
	Versoes   []versaoIdentidadeJSON `json:"versoes"`
}

// RotasIdentidade são as rotas da identidade do escritório (spec 062).
func (m *Modulo) RotasIdentidade(v sessao.Validador) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/identidade-escritorio",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), m.verIdentidadeHTTP)},
		{Metodo: http.MethodPut, Caminho: "/v1/identidade-escritorio",
			Handler: limitarCorpo(corpoMaxIdentidade, sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), m.salvarIdentidadeHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/identidade-escritorio/versoes/{versao}/restaurar",
			Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), m.restaurarIdentidadeHTTP)},
	}
}

func identidadeParaJSON(id Identidade) identidadeJSON {
	j := identidadeJSON{Versoes: make([]versaoIdentidadeJSON, 0, len(id.Versoes))}
	for _, v := range id.Versoes {
		j.Versoes = append(j.Versoes, versaoIdentidadeJSON(v))
	}
	if id.Publicada != nil {
		p := versaoIdentidadeJSON(*id.Publicada)
		j.Publicada = &p
	}
	return j
}

func (m *Modulo) verIdentidadeHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	id, err := m.VerIdentidade(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "ver identidade", err)
		return
	}
	responder(w, http.StatusOK, identidadeParaJSON(id))
}

func (m *Modulo) salvarIdentidadeHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Texto *string `json:"texto"`
	}
	if !lerCorpo(w, r, corpoMaxIdentidade, &corpo) {
		return
	}
	if corpo.Texto == nil {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	id, err := m.SalvarIdentidade(r.Context(), quem.TenantID, quem.UsuarioID, *corpo.Texto)
	if err != nil {
		falhar(w, r, "salvar identidade", err)
		return
	}
	responder(w, http.StatusOK, identidadeParaJSON(id))
}

func (m *Modulo) restaurarIdentidadeHTTP(w http.ResponseWriter, r *http.Request) {
	versao, err := strconv.ParseInt(r.PathValue("versao"), 10, 32)
	if err != nil || versao < 1 {
		sessao.Problema(w, http.StatusBadRequest, "versao invalida")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	id, err := m.RestaurarIdentidade(r.Context(), quem.TenantID, quem.UsuarioID, int32(versao))
	if err != nil {
		falhar(w, r, "restaurar identidade", err)
		return
	}
	responder(w, http.StatusOK, identidadeParaJSON(id))
}
