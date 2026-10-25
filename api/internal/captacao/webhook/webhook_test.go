package webhook

import (
	"context"
	"errors"
	"net/netip"
	"testing"
)

// resolvedorFalso devolve o IP cadastrado para o nome; nome desconhecido não resolve.
type resolvedorFalso map[string]string

func (r resolvedorFalso) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	ip, ok := r[host]
	if !ok {
		return nil, errors.New("nxdomain")
	}
	return []netip.Addr{netip.MustParseAddr(ip)}, nil
}

func TestValidarURL(t *testing.T) {
	r := resolvedorFalso{"publico.example.com": "93.184.215.14", "interno.example.com": "10.0.0.5", "v6.example.com": "fd00::1"}
	casos := map[string]bool{
		"https://publico.example.com/nm":         true,
		"http://publico.example.com/nm":          false,
		"https://localhost/x":                    false,
		"https://api.localhost/x":                false,
		"https://127.0.0.1/x":                    false,
		"https://10.1.2.3/x":                     false,
		"https://192.168.0.10/x":                 false,
		"https://169.254.169.254/latest":         false,
		"https://[::1]/x":                        false,
		"https://[fe80::1]/x":                    false,
		"https://[fd12::1]/x":                    false,
		"https://100.102.255.64/x":               false,
		"https://interno.example.com/x":          false,
		"https://v6.example.com/x":               false,
		"https://naoexiste.example.com/x":        false,
		"https://user:senha@publico.example.com": false,
		"ftp://publico.example.com":              false,
		"https://[2002:a00:1::1]/x":              false,
		"https://[2001:0:4136:e378::1]/x":        false,
		"https://[64:ff9b:1::a00:1]/x":           false,
		"https://[2606:4700::1111]/x":            true,
	}
	for url, aceita := range casos {
		err := validarURL(t.Context(), r, url)
		if (err == nil) != aceita {
			t.Errorf("%s: erro = %v, quero aceita = %v", url, err, aceita)
		}
		if _, ok := errors.AsType[*URLRecusadaError](err); err != nil && !ok {
			t.Errorf("%s: erro %v não é URLRecusadaError (vira 422)", url, err)
		}
	}
}

func TestControleDaDiscagemBarraIPInterno(t *testing.T) {
	for endereco, barra := range map[string]bool{
		"127.0.0.1:443": true, "169.254.169.254:80": true, "[::1]:443": true, "[::ffff:10.0.0.1]:443": true, "93.184.215.14:443": false,
	} {
		err := controlarDiscagem("tcp4", endereco, nil)
		if errors.Is(err, errIPProibido) != barra {
			t.Errorf("%s: erro = %v, quero barrado = %v", endereco, err, barra)
		}
	}
}

func TestAssinaturaVetorFixo(t *testing.T) {
	const id = "0193a5b0-0000-7000-8000-000000000001"
	corpo := []byte(`{"a":1}`)
	if got, want := assinar(1700000000, id, corpo, [][]byte{[]byte("segredo")}),
		"t=1700000000,v1=fbfd54189a6d847949223ec3287e567d9c0144866bb8ecb53923caace9814030"; got != want {
		t.Errorf("assinatura = %s, quero %s", got, want)
	}
	got := assinar(1700000000, id, corpo, [][]byte{[]byte("segredo"), []byte("antigo")})
	want := "t=1700000000,v1=fbfd54189a6d847949223ec3287e567d9c0144866bb8ecb53923caace9814030," +
		"v1=f6ecf33b33d6704b6b612913106ec83407d2611d43e3315d0aa679253a7d6e46"
	if got != want {
		t.Errorf("com segredo anterior = %s, quero %s", got, want)
	}
}
