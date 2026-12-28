package conhecimento

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoEnvioCanal é o corpo-max do PUT da base (2 MB).
const corpoEnvioCanal = 2 << 20

// enviarBaseCanalHTTP valida o envio na borda; a regra (hash, versão, idempotência) fica no EnviarBaseCanal.
func (s *Servico) enviarBaseCanalHTTP(w http.ResponseWriter, r *http.Request) {
	chave := r.PathValue("chave")
	var corpo struct {
		Nome            string   `json:"nome"`
		Texto           string   `json:"texto"`
		Sha256          string   `json:"sha256"`
		RestritaDirecao bool     `json:"restritaDirecao"`
		Areas           []string `json:"areas"`
	}
	if !lerJSON(w, r, &corpo) {
		return
	}
	nome := strings.TrimSpace(corpo.Nome)
	if !padraoChaveBase.MatchString(chave) || nome == "" || utf8.RuneCountInString(nome) > 120 || strings.TrimSpace(corpo.Texto) == "" ||
		!padraoSha256.MatchString(corpo.Sha256) || len(corpo.Areas) > 20 || !sessao.AreasValidas(corpo.Areas) {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	e := EnvioCanal{Chave: chave, Nome: nome, Texto: corpo.Texto, Sha256: corpo.Sha256, RestritaDirecao: corpo.RestritaDirecao, Areas: corpo.Areas}
	b, alterada, err := s.EnviarBaseCanal(r.Context(), quem, tokenCanalDe(r.Context()), e)
	if err != nil {
		logCanal(r.Context(), "enviar recusado", chave, corpo.Sha256)
		falharCanal(w, r, err)
		return
	}
	b.Alterada = &alterada
	logCanal(r.Context(), "enviar", chave, corpo.Sha256)
	responder(w, http.StatusOK, b)
}
