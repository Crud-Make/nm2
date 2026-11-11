package calculo

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// arquivo-max e corpo-max do contrato: 10 MB de arquivo e folga para o envelope do multipart.
const (
	arquivoMaxLeitura = 10 << 20
	corpoMaxLeitura   = arquivoMaxLeitura + 64<<10
)

var errArquivoDaLeitura = errors.New("envie um PDF ou uma foto (JPEG, PNG, WebP ou GIF) de até 10 MB")

// Rotas entrega a leitura de documento (spec 035, parte 2), com sessão, papel e 10 leituras por minuto.
func (l *Leitor) Rotas(v sessao.Validador) []rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(10, time.Minute), l.lerHTTP)
	return []rota.Rota{{Metodo: http.MethodPost, Caminho: "/v1/calculos/documentos-inss/leitura", Handler: limitarCorpo(corpoMaxLeitura, h)}}
}

func (l *Leitor) lerHTTP(w http.ResponseWriter, r *http.Request) {
	d, err := lerDocumento(r)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	if err != nil {
		sessao.Problema(w, http.StatusUnprocessableEntity, errArquivoDaLeitura.Error())
		return
	}
	id, _ := sessao.Ler(r.Context())
	p, err := l.LerDocumentoINSS(r.Context(), id.TenantID, d)
	if e, ok := errors.AsType[*ErroLeitura](err); ok {
		slog.WarnContext(r.Context(), "calculo: leitura sem resposta", "motivo", e.Motivo, "erro", e.causa)
		status := http.StatusUnprocessableEntity
		if e.Motivo == motivoFalha {
			status = http.StatusServiceUnavailable
		}
		responderCom(w, status, "application/problem+json",
			map[string]any{"status": status, "title": "A IA não leu o documento", "motivo": e.Motivo})
		return
	}
	if err != nil {
		responderErro(w, r, err)
		return
	}
	responderCom(w, http.StatusOK, "application/json", p)
}

// lerDocumento lê o campo arquivo e confere o tipo pelos bytes: PDF até 10 MB, foto no limite do provedor.
func lerDocumento(r *http.Request) (Documento, error) {
	f, _, err := r.FormFile("arquivo")
	if err != nil {
		return Documento{}, fmt.Errorf("ler documento: %w", err)
	}
	defer f.Close() //nolint:errcheck // só leitura
	dados, err := io.ReadAll(io.LimitReader(f, arquivoMaxLeitura+1))
	if err != nil {
		return Documento{}, fmt.Errorf("ler documento: %w", err)
	}
	return documentoAceito(dados)
}

// documentoAceito recusa vazio, acima de 10 MB e tipo fora de PDF e imagem que o provedor lê (spec 035, item 14).
func documentoAceito(dados []byte) (Documento, error) {
	tipo := http.DetectContentType(dados)
	ok := len(dados) > 0 && len(dados) <= arquivoMaxLeitura &&
		(tipo == ia.TipoPDF || ia.ImagemAceita(tipo, len(dados)))
	if !ok {
		return Documento{}, errArquivoDaLeitura
	}
	return Documento{Tipo: tipo, Dados: dados}, nil
}
