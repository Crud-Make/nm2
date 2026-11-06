package minutas

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"syscall"
)

// Mesma regra do captacao/webhook/endereco.go (spec 056-C1): o link nunca chega à rede interna.

// errIPProibido é a conexão barrada no IP de verdade, depois do DNS (barra o DNS rebinding).
var errIPProibido = errors.New("endereço aponta para a rede interna")

// errPortaProibida: só 80 e 443, inclusive depois de redirecionamento.
var errPortaProibida = errors.New("porta não permitida")

// faixasProibidas completa o que o netip não classifica: CGNAT (inclui a tailnet), benchmark, IPv4 compatível (::/96),
// descarte (100::/64), NAT64, 6to4, Teredo e 0.0.0.0/8;
// os túneis IPv6 embutem um IPv4 qualquer, inclusive interno.
var faixasProibidas = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("::/96"),
	netip.MustParsePrefix("100::/64"),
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

// controlarDiscagem roda em cada conexão, depois da resolução e antes de conectar: vale o IP de verdade.
func controlarDiscagem(_, endereco string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(endereco)
	if err != nil {
		return fmt.Errorf("endereço de discagem: %w", err)
	}
	if ipProibido(ap.Addr()) {
		return errIPProibido
	}
	if ap.Port() != 80 && ap.Port() != 443 {
		return errPortaProibida
	}
	return nil
}

// urlAceita: só http e https completos, sem usuário na URL; a porta e o IP são barrados na discagem.
func urlAceita(u *url.URL) bool {
	return (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
}
