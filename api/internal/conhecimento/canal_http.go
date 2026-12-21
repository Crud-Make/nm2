package conhecimento

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Padrões do contrato (EnvioBaseCanal e o parâmetro chave).
var (
	padraoChaveBase = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,79}$`)
	padraoSha256    = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func (s *Servico) criarChaveCanalHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Nome string `json:"nome"`
	}
	if !lerJSON(w, r, &corpo) {
		return
	}
	nome := strings.TrimSpace(corpo.Nome)
	if nome == "" || utf8.RuneCountInString(nome) > 80 {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	c, err := s.CriarChaveCanal(r.Context(), quem, nome)
	if err != nil {
		falhar(w, r, "criar chave do canal", err)
		return
	}
	responder(w, http.StatusCreated, c)
}

func (s *Servico) listarChavesCanalHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	itens, err := s.ListarChavesCanal(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "listar chaves do canal", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (s *Servico) revogarChaveCanalHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	if err := s.RevogarChaveCanal(r.Context(), tenant, id); err != nil {
		falhar(w, r, "revogar chave do canal", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// listarBasesCanalHTTP serve o admin e a máquina: o tenant vem da sessão ou da chave do canal.
func (s *Servico) listarBasesCanalHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	itens, err := s.ListarBasesCanal(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "listar bases do canal", err)
		return
	}
	if tokenCanalDe(r.Context()).Valid {
		logCanal(r.Context(), "listar", "", "")
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (s *Servico) arquivarBaseCanalHTTP(w http.ResponseWriter, r *http.Request) {
	chave := r.PathValue("chave")
	if !padraoChaveBase.MatchString(chave) {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	hash, err := s.ArquivarBaseCanal(r.Context(), tenant, chave)
	if err != nil {
		falhar(w, r, "arquivar base do canal", err)
		return
	}
	logCanal(r.Context(), "arquivar", chave, hash)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Servico) consultarCanalHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Pergunta string `json:"pergunta"`
	}
	if !lerJSON(w, r, &corpo) {
		return
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(corpo.Pergunta)); n < 3 || n > 500 {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	trechos, err := s.ConsultarCanal(r.Context(), tenant, corpo.Pergunta)
	if err != nil {
		falhar(w, r, "consultar canal", err)
		return
	}
	logCanal(r.Context(), "consultar", "", "")
	responder(w, http.StatusOK, map[string]any{"trechos": trechos})
}

// falharCanal: no envio, hash errado e nome repetido são 400 (o contrato do PUT não tem 409).
func falharCanal(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errHashCanal):
		sessao.Problema(w, http.StatusBadRequest, "sha256 nao confere com o texto")
	case errors.Is(err, errNomeRepetido):
		sessao.Problema(w, http.StatusBadRequest, "Ja existe um material com esse nome")
	default:
		falhar(w, r, "enviar base do canal", err)
	}
}
