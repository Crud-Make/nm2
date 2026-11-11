package bi

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Spec 039-A, itens 8 a 10: a leitura só sob clique, só com contagens, no provedor e no teto; falha vira erroLeitura.

const leituraBoa = "```json\n{\"titulo\":\"Semana de pouco movimento e uma pessoa sem resposta\"," +
	"\"leitura\":\"Entraram menos mensagens.\",\"destaque\":null}\n```"

func TestLeituraSoSobClique(t *testing.T) {
	m := novaMesa(t)
	m.modelo.texto = leituraBoa
	m.pedir(t, "a", http.MethodGet, "/v1/bi/semana?inicio=2026-10-26", "", nil)
	m.pedir(t, "a", http.MethodGet, "/v1/bi/semanas", "", nil)
	if n := len(m.modelo.pedidos); n != 0 {
		t.Fatalf("GET chamou a IA %d vezes, quero 0", n)
	}
	var res ResultadoLeitura
	if st := m.pedir(t, "a", http.MethodPost, "/v1/bi/semana/leitura", `{"inicio":"2026-10-26"}`, &res); st != http.StatusOK {
		t.Fatalf("POST = %d", st)
	}
	if len(m.modelo.pedidos) != 1 || res.Leitura == nil || res.Leitura.Titulo == "" || res.Leitura.Destaque != nil || res.ErroLeitura != "" {
		t.Errorf("leitura = %+v, erro %q; pedidos %d", res.Leitura, res.ErroLeitura, len(m.modelo.pedidos))
	}
}

func TestLeituraRecebeSoContagens(t *testing.T) {
	m := novaMesa(t)
	m.modelo.texto = leituraBoa
	c := m.conversa(t, "a", "Joana Pereira", "2026-10-27 09:00")
	m.mensagem(t, "a", c, "cliente", "2026-10-27 09:00")
	m.pedir(t, "a", http.MethodPost, "/v1/bi/semana/leitura", `{"inicio":"2026-10-26"}`, nil)
	p := m.modelo.pedidos[0]
	enviado := p.Estavel + p.Volatil + fmt.Sprint(p.Mensagens)
	for _, proibido := range []string{"Joana", "conteudo-da-mensagem", c.String()} {
		if strings.Contains(enviado, proibido) {
			t.Errorf("o pedido ao provedor leva %q", proibido)
		}
	}
	if !strings.Contains(enviado, "Ficaram sem resposta: 1") || !strings.Contains(enviado, "ainda não disponível") {
		t.Errorf("o pedido não leva as contagens e os blocos ausentes: %s", enviado)
	}
}

func TestLeituraUsaProvedorChaveETeto(t *testing.T) {
	m := novaMesa(t)
	m.modelo.texto = leituraBoa
	m.pedir(t, "a", http.MethodPost, "/v1/bi/semana/leitura", `{"inicio":"2026-10-26"}`, nil)
	if p := m.modelo.pedidos[0]; p.Modelo != ia.ModeloRapido || p.Estavel != instrucaoLeitura {
		t.Errorf("pedido = %s, quero o modelo rápido da Anthropic com a instrução da leitura", p.Modelo)
	}
	if m.somado != 0.2 {
		t.Errorf("gasto somado no teto = %v, quero 0.2", m.somado)
	}
}

func TestLeituraFalhaVoltaNumeros(t *testing.T) {
	casos := []struct {
		nome    string
		err     error
		texto   string
		estouro bool
		motivo  string
	}{
		{"TestLeituraIAForaDoAr", ia.ErrIndisponivel, "", false, motivoForaDoAr},
		{"TestLeituraChaveInvalida", fmt.Errorf("x: %w", ia.ErrChaveRecusada), "", false, motivoSemChave},
		{"TestLeituraTetoEstourado", nil, leituraBoa, true, motivoTeto},
		{"recusa do modelo", ia.ErrRecusado, "", false, motivoSemLeitura},
		{"texto fora do formato", nil, "não sei", false, motivoSemLeitura},
		{"falha qualquer", errors.New("x"), "", false, motivoSemLeitura},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m := novaMesa(t)
			m.modelo.err, m.modelo.texto, m.estouro = c.err, c.texto, c.estouro
			conv := m.conversa(t, "a", "Ana", "2026-10-27 09:00")
			m.mensagem(t, "a", conv, "cliente", "2026-10-27 09:00")
			var res ResultadoLeitura
			if st := m.pedir(t, "a", http.MethodPost, "/v1/bi/semana/leitura", `{"inicio":"2026-10-26"}`, &res); st != http.StatusOK {
				t.Fatalf("POST = %d, quero 200", st)
			}
			if res.Leitura != nil || res.ErroLeitura != c.motivo || res.Relatorio.Movimento.Recebidas != 1 {
				t.Errorf("leitura %+v, erro %q, recebidas %d; quero erro %q e os números", res.Leitura, res.ErroLeitura,
					res.Relatorio.Movimento.Recebidas, c.motivo)
			}
			if c.estouro && len(m.modelo.pedidos) != 0 {
				t.Error("teto estourado e a IA foi chamada")
			}
		})
	}
}

func TestLeitura_LimitePorTenant(t *testing.T) {
	m := novaMesa(t)
	m.modelo.texto = leituraBoa
	for i := range leiturasPorMinuto {
		if st := m.pedir(t, "a", http.MethodPost, "/v1/bi/semana/leitura", `{"inicio":"2026-10-26"}`, nil); st != http.StatusOK {
			t.Fatalf("leitura %d = %d", i+1, st)
		}
	}
	if st := m.pedir(t, "a", http.MethodPost, "/v1/bi/semana/leitura", `{"inicio":"2026-10-26"}`, nil); st != http.StatusTooManyRequests {
		t.Errorf("leitura %d = %d, quero 429", leiturasPorMinuto+1, st)
	}
	if st := m.pedir(t, "b", http.MethodPost, "/v1/bi/semana/leitura", `{"inicio":"2026-10-26"}`, nil); st != http.StatusOK {
		t.Errorf("escritório B = %d, quero 200: o limite é de cada um", st)
	}
}

func TestLeitura_CorpoForaDoContrato(t *testing.T) {
	m := novaMesa(t)
	if st := m.pedir(t, "a", http.MethodPost, "/v1/bi/semana/leitura", `{"inicio":"2026-10-26","x":1}`, nil); st != http.StatusBadRequest {
		t.Errorf("campo a mais = %d, quero 400", st)
	}
	grande := `{"inicio":"` + strings.Repeat("a", corpoMaxLeitura) + `"}`
	if st := m.pedir(t, "a", http.MethodPost, "/v1/bi/semana/leitura", grande, nil); st != http.StatusRequestEntityTooLarge {
		t.Errorf("corpo grande = %d, quero 413", st)
	}
}
