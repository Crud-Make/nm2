package minutas

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// Limites do link (spec 056-C1): 15 s no total, 20 MB lidos, até 5 redirecionamentos.
const (
	prazoLink         = 15 * time.Second
	maximoLink        = 20 << 20
	redirecionamentos = 5
)

// linkRecusadoError vira 422 com o título e o motivo que a tela mostra; nada foi gravado.
type linkRecusadoError struct{ titulo, detalhe string }

func (e *linkRecusadoError) Error() string { return "link recusado: " + e.detalhe }

func recusarLink(titulo, detalhe string) error {
	return &linkRecusadoError{titulo: titulo, detalhe: detalhe}
}

// baixado é a resposta do site já lida, com o tipo de conteúdo decidido.
type baixado struct {
	mime  string // mimePDF ou text/html
	corpo []byte
}

// baixadorLink faz o GET; controle roda em cada conexão (o teste troca para aceitar o httptest em 127.0.0.1).
type baixadorLink struct {
	cliente *http.Client
	prazo   time.Duration // 15 s; o teste encurta
}

func novoBaixadorLink(controle func(network, address string, c syscall.RawConn) error) *baixadorLink {
	d := &net.Dialer{Timeout: 5 * time.Second, Control: controle}
	t := &http.Transport{DialContext: d.DialContext, TLSHandshakeTimeout: 5 * time.Second, DisableKeepAlives: true}
	return &baixadorLink{cliente: &http.Client{Transport: t, CheckRedirect: seguirRedirecionamento}, prazo: prazoLink}
}

// seguirRedirecionamento: cada salto passa pela mesma regra da URL; a discagem barra o IP.
func seguirRedirecionamento(r *http.Request, via []*http.Request) error {
	if len(via) >= redirecionamentos {
		return recusarLink("Link inacessível", "o site redireciona demais")
	}
	if !urlAceita(r.URL) {
		return recusarLink("Link não aceito", "o site redirecionou para um endereço que não é http nem https")
	}
	return nil
}

// baixar lê até 20 MB da página ou do PDF; qualquer falha vira linkRecusadoError com o motivo.
func (b *baixadorLink) baixar(ctx context.Context, bruta string) (baixado, error) {
	u, err := url.Parse(strings.TrimSpace(bruta))
	if err != nil || !urlAceita(u) {
		return baixado{}, recusarLink("Link não aceito", "use um endereço http ou https completo, sem usuário e senha")
	}
	ctx, cancelar := context.WithTimeout(ctx, b.prazo)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return baixado{}, recusarLink("Link não aceito", "endereço inválido")
	}
	req.Header.Set("Accept", "text/html, application/pdf")
	resp, err := b.cliente.Do(req)
	if err != nil {
		return baixado{}, motivoDaFalha(err)
	}
	defer resp.Body.Close() //nolint:errcheck // só leitura
	return lerResposta(resp)
}

func lerResposta(resp *http.Response) (baixado, error) {
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return baixado{}, recusarLink("Link inacessível", fmt.Sprintf("o site respondeu %d", resp.StatusCode))
	}
	tipo, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type")) // sem tipo cai no "não aceito"
	if tipo != mimePDF && tipo != "text/html" && tipo != "application/xhtml+xml" {
		return baixado{}, recusarLink("Tipo de link não aceito", "o link precisa ser uma página ou um PDF")
	}
	corpo, err := io.ReadAll(io.LimitReader(resp.Body, maximoLink+1))
	if err != nil {
		return baixado{}, motivoDaFalha(err)
	}
	if len(corpo) > maximoLink {
		return baixado{}, recusarLink("Link grande demais", "a página ou o PDF passa de 20 MB")
	}
	if tipo == mimePDF && !strings.HasPrefix(string(corpo[:min(len(corpo), 5)]), "%PDF-") {
		return baixado{}, recusarLink("Tipo de link não aceito", "o link diz ser PDF, mas o conteúdo não é")
	}
	if tipo != mimePDF {
		tipo = "text/html"
	}
	return baixado{mime: tipo, corpo: corpo}, nil
}

// motivoDaFalha traduz o erro de rede no motivo que a pessoa entende; o detalhe interno não sai.
func motivoDaFalha(err error) error {
	var recusa *linkRecusadoError
	var dns *net.DNSError
	switch {
	case errors.As(err, &recusa):
		return recusa
	case errors.Is(err, errIPProibido):
		return recusarLink("Link não aceito", "o endereço aponta para a rede interna")
	case errors.Is(err, errPortaProibida):
		return recusarLink("Link não aceito", "use a porta padrão do http ou do https")
	case errors.As(err, &dns):
		return recusarLink("Link inacessível", "endereço não encontrado")
	case errors.Is(err, context.DeadlineExceeded) || estourouPrazo(err):
		return recusarLink("Link inacessível", "o site demorou mais de 15 segundos")
	}
	return recusarLink("Link inacessível", "não deu para baixar o link")
}

func estourouPrazo(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}
