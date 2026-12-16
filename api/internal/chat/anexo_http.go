package chat

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// anexarHTTP confere a participação antes de ler o corpo (404 a quem não participa) e responde 413, 422 ou a mensagem.
func anexarHTTP(b Transacional, nomes Nomes, arq ArquivosDoAnexo, ouvido Ouvido) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, quem, ok := conversaDoCaminho(w, r, b)
		if !ok {
			return
		}
		n, st, titulo := lerAnexo(r)
		if titulo != "" {
			sessao.Problema(w, st, titulo)
			return
		}
		m, criada, err := Anexar(r.Context(), b, nomes, arq, ouvido, quem, id, n)
		if errors.Is(err, ErrAnexoGrande) {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, errCorpoGrande.Error())
			return
		}
		if err != nil {
			falhar(w, r, "enviar anexo", err)
			return
		}
		status := http.StatusOK
		if criada {
			status = http.StatusCreated
		}
		responder(w, status, m)
	}
}

// lerAnexo lê o multipart (arquivo, idCliente, texto, respostaAId, duracaoSegundos) e devolve o status e o título do erro.
func lerAnexo(r *http.Request) (NovoAnexo, int, string) {
	f, cab, err := r.FormFile("arquivo")
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		return NovoAnexo{}, http.StatusRequestEntityTooLarge, errCorpoGrande.Error()
	}
	if err != nil {
		return NovoAnexo{}, http.StatusBadRequest, "Envie o arquivo no campo arquivo"
	}
	defer f.Close() //nolint:errcheck // só leitura
	dados, err := io.ReadAll(io.LimitReader(f, anexoMaximo+1))
	if err != nil {
		return NovoAnexo{}, http.StatusBadRequest, "Envie o arquivo no campo arquivo"
	}
	n := NovoAnexo{Dados: dados, Nome: cab.Filename}
	if !camposDoAnexo(r, &n) {
		return n, http.StatusBadRequest, "Dados do chat inválidos"
	}
	if utf8.RuneCountInString(n.Texto) > maxTextoAgente || temNUL(n.Texto) { // 4000 fora da conversa do agente: paraGravar
		return n, http.StatusUnprocessableEntity, "Mensagem vai até 100000 caracteres"
	}
	return n, 0, ""
}

// camposDoAnexo lê os campos de texto do multipart; formato errado devolve false (400).
func camposDoAnexo(r *http.Request, n *NovoAnexo) bool {
	n.Texto = strings.TrimSpace(r.FormValue("texto"))
	if n.IDCliente.Scan(r.FormValue("idCliente")) != nil {
		return false
	}
	if s := r.FormValue("pastaClienteId"); s != "" && n.PastaClienteID.Scan(s) != nil {
		return false
	}
	if s := r.FormValue("respostaAId"); s != "" && n.RespostaAID.Scan(s) != nil {
		return false
	}
	if s := r.FormValue("duracaoSegundos"); s != "" {
		d, err := strconv.ParseInt(s, 10, 32)
		if err != nil {
			return false
		}
		d32 := int32(d)
		n.Duracao = &d32
	}
	return true
}
