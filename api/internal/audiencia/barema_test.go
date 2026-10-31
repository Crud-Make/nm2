package audiencia

import (
	"slices"
	"testing"
	"time"
)

// Cenário 4: um caso por regra do gerador.
func TestGerarBarema(t *testing.T) {
	casos := []struct {
		nome, tipo, posicao string
		total               int
		tem, naoTem         []string
	}{
		{"inicial sem processo", "inicial", "", 8, []string{ItemClienteCiente}, []string{"Contestação protocolada", "Margem de negociação definida"}},
		{"réu", "outras", "reu", 9, []string{"Contestação protocolada"}, []string{"Petição inicial protocolada"}},
		{"autor", "outras", "autor", 9, []string{"Petição inicial protocolada"}, []string{"Contestação protocolada"}},
		{"conciliação", "conciliacao", "outro", 10, []string{"Margem de negociação definida"}, []string{"Testemunhas orientadas"}},
		{"instrução", "instrucao_julgamento", "", 13, []string{"Rol de testemunhas protocolado"}, []string{"Margem de negociação definida"}},
		{"una tem os dois", "una", "", 15, []string{"Margem de negociação definida", "Testemunhas orientadas"}, nil},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			itens := gerarBarema(c.tipo, c.posicao)
			var rotulos []string
			for _, i := range itens {
				rotulos = append(rotulos, i.Rotulo)
			}
			if len(itens) != c.total || rotulos[len(rotulos)-1] != "Roteiro da audiência revisado" {
				t.Fatalf("barema = %v", rotulos)
			}
			for _, r := range c.tem {
				if !slices.Contains(rotulos, r) {
					t.Errorf("falta %q", r)
				}
			}
			for _, r := range c.naoTem {
				if slices.Contains(rotulos, r) {
					t.Errorf("sobra %q", r)
				}
			}
		})
	}
}

func TestPreparo(t *testing.T) {
	for _, c := range [][3]int64{{0, 0, 0}, {3, 1, 33}, {3, 2, 67}, {8, 8, 100}} {
		if got := preparo(c[0], c[1]); int64(got) != c[2] {
			t.Errorf("preparo(%d,%d) = %d, quero %d", c[0], c[1], got, c[2])
		}
	}
}

// Cenário 9: um caso por regra, na ordem do NM ONE.
func TestSemaforo(t *testing.T) {
	agora := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	dia := 24 * time.Hour
	casos := []struct {
		status      string
		falta       time.Duration
		pct         int
		pendentes   int64
		cor, rotulo string
	}{
		{"realizada", 10 * dia, 0, 3, "verde", "Realizada"},
		{"cancelada", 10 * dia, 100, 0, "cinza", "Cancelada"},
		{"redesignada", dia, 0, 0, "cinza", "Redesignada"},
		{"agendada", dia, 100, 0, "verde", "Preparação concluída"},
		{"agendada", 2 * dia, 100, 1, "vermelho", "Urgente"},
		{"agendada", -dia, 10, 0, "vermelho", "Urgente"},
		{"agendada", 5 * dia, 59, 0, "laranja", "Atenção"},
		{"agendada", 5 * dia, 60, 1, "amarelo", "Aguardando informações"},
		{"agendada", 10 * dia, 39, 0, "amarelo", "Aguardando informações"},
		{"agendada", 10 * dia, 40, 0, "azul", "Em preparação"},
	}
	for _, c := range casos {
		s := semaforo(c.status, agora.Add(c.falta), agora, c.pct, c.pendentes)
		if s.Cor != c.cor || s.Rotulo != c.rotulo {
			t.Errorf("%+v = %+v", c, s)
		}
	}
}
