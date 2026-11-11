package agente

import (
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

type versaoJSON struct {
	Numero       int32      `json:"numero"`
	Status       string     `json:"status"`
	Instrucoes   string     `json:"instrucoes"`
	Palavras     []string   `json:"palavras"`
	CriadaEm     time.Time  `json:"criadaEm"`
	CriadaPor    string     `json:"criadaPor,omitempty"`
	PublicadaEm  *time.Time `json:"publicadaEm,omitempty"`
	PublicadaPor string     `json:"publicadaPor,omitempty"`
	VetosPorTipo []Contagem `json:"vetosPorTipo"`
}

type agenteJSON struct {
	Papel            string       `json:"papel"`
	ID               *pgtype.UUID `json:"id,omitempty"`
	Nome             string       `json:"nome,omitempty"`
	Assunto          string       `json:"assunto,omitempty"`
	Exemplos         []string     `json:"exemplos,omitempty"`
	Numeros          *numerosJSON `json:"numeros,omitempty"`
	ArquivadoEm      *time.Time   `json:"arquivadoEm,omitempty"`
	Ligado           bool         `json:"ligado"`
	VersaoPublicada  int32        `json:"versaoPublicada"`
	Publicada        versaoJSON   `json:"publicada"`
	Rascunho         *versaoJSON  `json:"rascunho,omitempty"`
	PalavrasDoNicho  []string     `json:"palavrasDoNicho"`
	BloqueioPublicar string       `json:"bloqueioPublicar,omitempty"`
	ModoAssistido    bool         `json:"modoAssistido"`
}

func versaoParaJSON(v Versao) versaoJSON {
	j := versaoJSON{Numero: v.Numero, Status: v.Status, Instrucoes: v.Instrucoes, Palavras: v.Palavras,
		CriadaEm: v.CriadaEm, CriadaPor: v.CriadaPor, PublicadaPor: v.PublicadaPor, VetosPorTipo: v.VetosPorTipo}
	if j.VetosPorTipo == nil {
		j.VetosPorTipo = []Contagem{}
	}
	if !v.PublicadaEm.IsZero() {
		j.PublicadaEm = &v.PublicadaEm
	}
	return j
}

func paraJSON(a Agente) agenteJSON {
	j := agenteJSON{Papel: a.Papel, Ligado: a.Ligado, VersaoPublicada: a.Publicada.Numero,
		Publicada: versaoParaJSON(a.Publicada), PalavrasDoNicho: a.PalavrasDoNicho, BloqueioPublicar: a.BloqueioPublicar,
		ModoAssistido: a.ModoAssistido}
	if a.Rascunho != nil {
		r := versaoParaJSON(*a.Rascunho)
		j.Rascunho = &r
	}
	if a.Papel == PapelCriado {
		id, n := a.ID, a.Numeros.paraJSON()
		j.ID, j.Nome, j.Assunto, j.Exemplos, j.Numeros = &id, a.Cadastro.Nome, a.Cadastro.Assunto, a.Cadastro.Exemplos, &n
	}
	if !a.ArquivadoEm.IsZero() {
		j.ArquivadoEm = &a.ArquivadoEm
	}
	return j
}

func (m *Modulo) salvarRascunhoHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Instrucoes *string   `json:"instrucoes"`
		Palavras   *[]string `json:"palavras"`
	}
	if !m.agenteDoCaminho(w, r) || !lerCorpo(w, r, corpoMaxRascunho, &corpo) {
		return
	}
	if corpo.Instrucoes == nil || corpo.Palavras == nil {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	a, err := m.SalvarRascunho(r.Context(), quem.TenantID, quem.UsuarioID, r.PathValue("papel"), *corpo.Instrucoes, *corpo.Palavras)
	if err != nil {
		falhar(w, r, "salvar rascunho", err)
		return
	}
	responder(w, http.StatusOK, paraJSON(a))
}

func (m *Modulo) publicarHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	a, err := m.Publicar(r.Context(), quem.TenantID, quem.UsuarioID, r.PathValue("papel"))
	if err != nil {
		falhar(w, r, "publicar", err)
		return
	}
	responder(w, http.StatusOK, paraJSON(a))
}

func (m *Modulo) reverterHTTP(w http.ResponseWriter, r *http.Request) {
	if !m.agenteDoCaminho(w, r) {
		return
	}
	numero, err := strconv.ParseInt(r.PathValue("numero"), 10, 32)
	if err != nil || numero < 1 {
		sessao.Problema(w, http.StatusBadRequest, "numero invalido")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	a, err := m.Reverter(r.Context(), quem.TenantID, quem.UsuarioID, r.PathValue("papel"), int32(numero))
	if err != nil {
		falhar(w, r, "reverter", err)
		return
	}
	responder(w, http.StatusOK, paraJSON(a))
}

func (m *Modulo) historicoHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	vs, err := m.Historico(r.Context(), tenant, r.PathValue("papel"))
	if err != nil {
		falhar(w, r, "histórico", err)
		return
	}
	itens := make([]versaoJSON, 0, len(vs))
	for _, v := range vs {
		itens = append(itens, versaoParaJSON(v))
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}
