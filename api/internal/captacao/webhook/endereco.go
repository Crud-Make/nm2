package webhook

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// URLRecusadaError vira 422: a URL não é https ou leva à rede interna; Motivo vai para a tela.
type URLRecusadaError struct{ Motivo string }

func (e *URLRecusadaError) Error() string { return "url recusada: " + e.Motivo }

// errIPProibido é o envio barrado no IP resolvido (DNS rebinding).
var errIPProibido = errors.New("endereço aponta para a rede interna")

// faixasProibidas completa o que o netip não classifica: CGNAT (inclui a tailnet), benchmark, NAT64, 6to4, Teredo e 0.0.0.0/8;
// os túneis IPv6 embutem um IPv4 qualquer, inclusive interno.
var faixasProibidas = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("2001::/32"),
}

// ipProibido recusa loopback, privado (inclui IPv6 ULA), link-local (inclui o metadado 169.254.169.254) e o que não é unicast global.
func ipProibido(a netip.Addr) bool {
	a = a.Unmap()
	if !a.IsGlobalUnicast() || a.IsPrivate() || a.IsLoopback() || a.IsLinkLocalUnicast() {
		return true
	}
	for _, p := range faixasProibidas {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// resolvedor é a fronteira com o DNS; o teste troca por um falso.
type resolvedor interface {
	LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error)
}

// validarURL roda no cadastro: só https, sem usuário na URL e nenhum IP resolvido na rede interna.
func validarURL(ctx context.Context, r resolvedor, bruta string) error {
	u, err := url.Parse(bruta)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return &URLRecusadaError{Motivo: "use um endereço https completo"}
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return &URLRecusadaError{Motivo: errIPProibido.Error()}
	}
	ips, err := resolver(ctx, r, host)
	if err != nil {
		return &URLRecusadaError{Motivo: "endereço não encontrado"}
	}
	for _, ip := range ips {
		if ipProibido(ip) {
			return &URLRecusadaError{Motivo: errIPProibido.Error()}
		}
	}
	return nil
}

func resolver(ctx context.Context, r resolvedor, host string) ([]netip.Addr, error) {
	if ip, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{ip}, nil
	}
	ctx, cancelar := context.WithTimeout(ctx, 5*time.Second)
	defer cancelar()
	ips, err := r.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, fmt.Errorf("resolver %s: %w", host, err)
	}
	if len(ips) == 0 {
		return nil, errors.New("sem endereço")
	}
	return ips, nil
}

// controlarDiscagem roda depois da resolução e antes de conectar: vale o IP de verdade, não o da validação.
func controlarDiscagem(_, endereco string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(endereco)
	if err != nil {
		return fmt.Errorf("endereço de discagem: %w", err)
	}
	if ipProibido(ap.Addr()) {
		return errIPProibido
	}
	return nil
}

// novoCliente não segue redirecionamento e barra IP interno na discagem; o prazo de 10 s vem do contexto do envio.
func novoCliente() *http.Client {
	d := &net.Dialer{Timeout: 5 * time.Second, Control: controlarDiscagem}
	t := &http.Transport{DialContext: d.DialContext, TLSHandshakeTimeout: 5 * time.Second, MaxIdleConnsPerHost: 2}
	return &http.Client{Transport: t, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
