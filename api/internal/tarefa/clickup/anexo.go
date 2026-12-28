package clickup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// Sufixos de host aceitos para anexos: o ClickUp e o S3 da Amazon, onde ele guarda os arquivos.
var hostsAnexoPadrao = []string{"clickup.com", "clickup-attachments.com", "amazonaws.com"}

// Só estes recebem o token; o S3 nunca.
var hostsComToken = []string{"clickup.com", "clickup-attachments.com"}

var faixaCGNAT = netip.MustParsePrefix("100.64.0.0/10")

// clienteAnexoSeguro recusa, na hora de conectar, IP privado, loopback e afins (vale também depois de DNS e redirect).
func clienteAnexoSeguro(c *Cliente) *http.Client {
	discador := &net.Dialer{Timeout: 10 * time.Second, Control: controlarIP}
	transporte := &http.Transport{
		DialContext:         discador.DialContext,
		TLSHandshakeTimeout: 10 * time.Second,
		ForceAttemptHTTP2:   true,
	}
	return &http.Client{
		Timeout:   timeoutAnexo,
		Transport: transporte,
		CheckRedirect: func(pedido *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return ErrAnexoRecusado
			}
			return c.validarURLAnexo(pedido.URL)
		},
	}
}

func controlarIP(_, endereco string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(endereco)
	if err != nil {
		return fmt.Errorf("endereço %q: %w", endereco, ErrAnexoRecusado)
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ipPublico(ip.Unmap()) {
		return ErrAnexoRecusado
	}
	return nil
}

func ipPublico(ip netip.Addr) bool {
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() &&
		!faixaCGNAT.Contains(ip)
}

func hostNaLista(host string, sufixos []string) bool {
	host = strings.ToLower(host)
	for _, s := range sufixos {
		if host == s || strings.HasSuffix(host, "."+s) {
			return true
		}
	}
	return false
}

func (c *Cliente) validarURLAnexo(u *url.URL) error {
	if u.Scheme != "https" || u.User != nil || !hostNaLista(u.Hostname(), c.hostsAnexo) {
		return ErrAnexoRecusado
	}
	return nil
}

// BaixarAnexo baixa o arquivo de um anexo (até MaxAnexo); devolve os bytes e o Content-Type.
func (c *Cliente) BaixarAnexo(ctx context.Context, endereco string) ([]byte, string, error) {
	u, err := url.Parse(endereco)
	if err != nil {
		return nil, "", ErrAnexoRecusado
	}
	if err := c.validarURLAnexo(u); err != nil {
		return nil, "", err
	}
	ctx, cancelar := context.WithTimeout(ctx, timeoutAnexo)
	defer cancelar()
	pedido, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, "", fmt.Errorf("clickup: montar pedido do anexo: %w", err)
	}
	if hostNaLista(u.Hostname(), hostsComToken) {
		pedido.Header.Set("Authorization", c.token)
	}
	resposta, err := c.anexo.Do(pedido)
	if err != nil {
		return nil, "", erroDeAnexo(err)
	}
	defer func() { _ = resposta.Body.Close() }()
	return lerAnexo(resposta)
}

func erroDeAnexo(err error) error {
	if errors.Is(err, ErrAnexoRecusado) {
		return fmt.Errorf("clickup: baixar anexo: %w", ErrAnexoRecusado)
	}
	return fmt.Errorf("clickup: baixar anexo: %w", errors.Join(ErrForaDoAr, errors.Unwrap(err)))
}

// lerAnexo: o 401 do servidor de arquivos é recusa do anexo, não do token, que a API acabou de aceitar.
func lerAnexo(resposta *http.Response) ([]byte, string, error) {
	switch {
	case resposta.StatusCode >= http.StatusInternalServerError:
		return nil, "", fmt.Errorf("clickup: anexo status %d: %w", resposta.StatusCode, ErrForaDoAr)
	case resposta.StatusCode != http.StatusOK:
		return nil, "", &ErrResposta{Status: resposta.StatusCode}
	case resposta.ContentLength > MaxAnexo:
		return nil, "", ErrGrande
	}
	dados, err := io.ReadAll(io.LimitReader(resposta.Body, MaxAnexo+1))
	if err != nil {
		return nil, "", fmt.Errorf("clickup: ler anexo: %w", errors.Join(ErrForaDoAr, err))
	}
	if len(dados) > MaxAnexo {
		return nil, "", ErrGrande
	}
	return dados, resposta.Header.Get("Content-Type"), nil
}
