package drive

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// ErrLimite avisa que o limite de uso da conta ou do projeto estourou: vale para todo arquivo, só resta tentar mais tarde.
var ErrLimite = errors.New("drive: limite de uso do google")

// Recusa é o Google negando aquele arquivo, e só ele: repetir o pedido não muda nada. O texto vai para a tela.
type Recusa string

func (r Recusa) Error() string { return "drive: " + string(r) }

const donoNaoDeixa Recusa = "o dono do arquivo não deixa baixar"

// recusas vai do reason do Google ao motivo. Os três cannotDownload* e exportSizeLimitExceeded não estão na página de
// erros (https://developers.google.com/workspace/drive/api/guides/handle-errors), mas a API os devolve (rclone,
// backend/drive). Fica fora o que não é do arquivo (domainPolicy) ou passa sozinho (downloadQuotaExceeded).
var recusas = map[string]Recusa{
	"cannotDownloadFile":               donoNaoDeixa,
	"insufficientFilePermissions":      donoNaoDeixa,
	"download_restricted_for_revision": donoNaoDeixa,
	"cannotDownloadAbusiveFile":        "o Google marcou o arquivo como perigoso e não deixa baixar",
	"exportSizeLimitExceeded":          "grande demais para o Google exportar (acima de 10 MB)",
	"fileNotExportable":                "o Google não exporta este tipo de arquivo",
	"fileNotDownloadable":              "o Google não exporta este tipo de arquivo",
	"badRequest":                       "o Google não exporta este tipo de arquivo", // 400: conversão não aceita
}

// erroHTTP é a resposta de erro do Google sem a mensagem do corpo, que traz id e pode trazer e-mail ou nome de arquivo.
type erroHTTP struct {
	status int
	reason string
}

func (e erroHTTP) Error() string { return fmt.Sprintf("drive respondeu %d (%q)", e.status, e.reason) }

// erroDaResposta lê o reason e separa o limite de uso, que vem como 429 ou 403.
func erroDaResposta(status int, corpo io.Reader) error {
	var r struct {
		Error struct {
			Errors []struct {
				Reason string `json:"reason"`
			} `json:"errors"`
		} `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(corpo, 64<<10)).Decode(&r) // corpo que não é JSON: sobra o código HTTP
	e := erroHTTP{status: status}
	if len(r.Error.Errors) > 0 {
		e.reason = r.Error.Errors[0].Reason
	}
	switch e.reason {
	case "rateLimitExceeded", "userRateLimitExceeded", "dailyLimitExceeded":
		return ErrLimite
	}
	if status == http.StatusTooManyRequests {
		return ErrLimite
	}
	return e
}

// recusado troca o erro de um download pela Recusa quando o Google nega aquele arquivo.
func recusado(err error) error {
	if e, ok := errors.AsType[erroHTTP](err); ok && recusas[e.reason] != "" {
		return recusas[e.reason]
	}
	return err
}
