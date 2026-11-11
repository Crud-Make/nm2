package meta

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// PrazoEnvio é o teto de uma chamada de envio à Graph API; o upload de mídia grande usa PrazoUpload.
const (
	PrazoEnvio  = 15 * time.Second
	PrazoUpload = 60 * time.Second
)

// respostaMax limita o que se lê da Graph API: a resposta de envio tem poucos bytes.
const respostaMax = 1 << 20

// ErrSemCredencial é o canal sem access token gravado: o envio falha sem chamar a Meta.
var ErrSemCredencial = errors.New("canal sem credencial da Meta")

// ErroEnvio é a recusa da Graph API; Codigo é o error.code e nunca vem com o token.
type ErroEnvio struct {
	Codigo  int32
	Status  int
	Detalhe string // error_user_msg ou message da Meta; fora de Error() e do log, só a tela do admin o mostra
}

func (e *ErroEnvio) Error() string {
	return fmt.Sprintf("meta recusou: código %d, http %d", e.Codigo, e.Status)
}

// Códigos da Graph API com nome: mudam o comportamento do envio.
const (
	CodigoAcessoVencido  int32 = 190
	CodigoJanelaFechada  int32 = 131047
	CodigoNaoEhWhatsApp  int32 = 131026
	CodigoMidiaNaoBaixou int32 = 131053
)

// motivos: frases da tela para os códigos de envio (whatsapp/support/error-codes, consultado em 23/10/2026).
var motivos = map[int32]string{
	0:                    "A conexão com a Meta expirou; reconecte a conta",
	CodigoAcessoVencido:  "A conexão com a Meta expirou; reconecte a conta",
	CodigoJanelaFechada:  "Janela de 24 h fechada: o cliente precisa escrever, ou use um template",
	CodigoNaoEhWhatsApp:  "O número não tem WhatsApp ou o app do cliente está desatualizado",
	CodigoMidiaNaoBaixou: "Arquivo com tipo ou formato não aceito pela Meta",
	3:                    "O app não tem permissão para enviar por este canal",
	10:                   "O app não tem permissão para enviar por este canal",
	100:                  "A Meta recusou um dado da mensagem",
	368:                  "A conta está restrita por violação de política da Meta",
	130429:               "Limite de envio atingido; tente de novo em instantes",
	131000:               "Erro desconhecido da Meta; tente de novo",
	131005:               "O app não tem permissão para enviar por este canal",
	131008:               "A Meta recusou um dado da mensagem",
	131009:               "A Meta recusou um dado da mensagem",
	131031:               "A conta está restrita por violação de política da Meta",
	131042:               "Problema com a forma de pagamento da conta do WhatsApp",
	131048:               "Número com restrição de envio por qualidade",
	131051:               "Tipo de mensagem não aceito",
	131056:               "Muitas mensagens seguidas para este cliente; aguarde um pouco",
	132000:               "A quantidade de variáveis não bate com o template na Meta; atualize a lista de templates e tente de novo",
	132012:               "O formato de uma variável não bate com o template na Meta; atualize a lista de templates e tente de novo",
	133010:               "Este número não está registrado na API do WhatsApp",
}

// Motivo é a frase em português para a tela; código desconhecido tem frase genérica.
func Motivo(codigo int32) string {
	if m, ok := motivos[codigo]; ok {
		return m
	}
	return "A Meta recusou a mensagem"
}

// Chamar faz a requisição já montada e decodifica a resposta de sucesso em saida.
func Chamar(cliente *http.Client, req *http.Request, saida any) error {
	resp, err := cliente.Do(req) //nolint:gosec // host fixo da Graph API (GraphURL); só ids do banco vão no caminho
	if err != nil {
		return fmt.Errorf("chamar graph api: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck // corpo já lido; fechar não falha de forma útil
	corpo, err := io.ReadAll(io.LimitReader(resp.Body, respostaMax))
	if err != nil {
		return fmt.Errorf("ler resposta da graph api: %w", err)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		var e struct {
			Error struct {
				Code        int32  `json:"code"`
				Message     string `json:"message"`
				UserMessage string `json:"error_user_msg"`
			} `json:"error"`
		}
		_ = json.Unmarshal(corpo, &e) // sem corpo de erro, o código fica 0 e o motivo é o genérico
		detalhe := e.Error.UserMessage
		if detalhe == "" {
			detalhe = e.Error.Message
		}
		return &ErroEnvio{Codigo: e.Error.Code, Status: resp.StatusCode, Detalhe: detalhe}
	}
	if err := json.Unmarshal(corpo, saida); err != nil {
		return fmt.Errorf("resposta da graph api ilegível: %w", err)
	}
	return nil
}

// Bearer põe o token no cabeçalho; o token não vai para URL nem log.
func Bearer(req *http.Request, token string) {
	req.Header.Set("Authorization", "Bearer "+token)
}
