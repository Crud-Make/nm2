package chat

import (
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// campoMaximo é o teto de um campo de texto do multipart: 100000 caracteres ocupam até 400 KB.
const campoMaximo = 512 << 10

// anexarHTTP confere a participação antes de ler o corpo (404 a quem não participa) e responde 413, 422 ou a mensagem.
func anexarHTTP(b Transacional, nomes Nomes, arq ArquivosDoAnexo, ouvido Ouvido) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, quem, ok := conversaDoCaminho(w, r, b)
		if !ok {
			return
		}
		n, st, titulo := lerAnexo(r, arq, quem.TenantID)
		defer n.Arquivo.Fechar() // o que virou anexo já tem nome definitivo; o resto some
		if titulo != "" {
			sessao.Problema(w, st, titulo)
			return
		}
		m, criada, err := Anexar(r.Context(), b, nomes, arq, ouvido, quem, id, n)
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
// Com ou sem erro, quem chama fecha o n.Arquivo.
func lerAnexo(r *http.Request, arq ArquivosDoAnexo, tenant pgtype.UUID) (NovoAnexo, int, string) {
	var n NovoAnexo
	campos, err := lerPartes(r, arq, tenant, &n)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande || errors.Is(err, midia.ErrArquivoGrande) {
		return n, http.StatusRequestEntityTooLarge, errCorpoGrande.Error()
	}
	if _, disco := errors.AsType[*fs.PathError](err); disco {
		slog.ErrorContext(r.Context(), "chat: gravar anexo", "erro", err)
		return n, http.StatusInternalServerError, "erro interno"
	}
	if err != nil || n.Arquivo == nil {
		return n, http.StatusBadRequest, "Envie o arquivo no campo arquivo"
	}
	if !camposDoAnexo(campos, &n) {
		return n, http.StatusBadRequest, "Dados do chat inválidos"
	}
	if utf8.RuneCountInString(n.Texto) > maxTextoAgente || temNUL(n.Texto) { // 4000 fora da conversa do agente: paraGravar
		return n, http.StatusUnprocessableEntity, "Mensagem vai até 100000 caracteres"
	}
	return n, 0, ""
}

// lerPartes grava o arquivo no disco enquanto ele chega, sem cópia temporária, e devolve os campos de texto conhecidos.
func lerPartes(r *http.Request, arq ArquivosDoAnexo, tenant pgtype.UUID, n *NovoAnexo) (map[string]string, error) {
	partes, err := r.MultipartReader()
	if err != nil {
		return nil, err
	}
	campos := map[string]string{"texto": "", "idCliente": "", "pastaClienteId": "", "respostaAId": "", "duracaoSegundos": ""}
	for {
		p, err := partes.NextPart()
		if errors.Is(err, io.EOF) {
			return campos, nil
		}
		if err != nil {
			return nil, err
		}
		if p.FormName() == "arquivo" && p.FileName() != "" && n.Arquivo == nil {
			n.Nome = p.FileName()
			if n.Arquivo, err = arq.GravarParcial(tenant, p, anexoMaximo); err != nil {
				return nil, err
			}
			continue
		}
		if v, conhecido := campos[p.FormName()]; !conhecido || v != "" {
			continue
		}
		v, err := io.ReadAll(io.LimitReader(p, campoMaximo))
		if err != nil {
			return nil, err
		}
		campos[p.FormName()] = string(v)
	}
}

// camposDoAnexo lê os campos de texto do multipart; formato errado devolve false (400).
func camposDoAnexo(campos map[string]string, n *NovoAnexo) bool {
	n.Texto = strings.TrimSpace(campos["texto"])
	if n.IDCliente.Scan(campos["idCliente"]) != nil {
		return false
	}
	if s := campos["pastaClienteId"]; s != "" && n.PastaClienteID.Scan(s) != nil {
		return false
	}
	if s := campos["respostaAId"]; s != "" && n.RespostaAID.Scan(s) != nil {
		return false
	}
	if s := campos["duracaoSegundos"]; s != "" {
		d, err := strconv.ParseInt(s, 10, 32)
		if err != nil {
			return false
		}
		d32 := int32(d)
		n.Duracao = &d32
	}
	return true
}
