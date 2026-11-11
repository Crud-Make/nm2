package producao

import (
	"testing"
	"time"
)

func TestPreencher(t *testing.T) {
	valores := map[string]string{"cliente_nome": "Maria Souza", "cliente_rg": "  ", "processo_numero": "0001234-55.2026.8.26.0100"}
	casos := []struct {
		nome, conteudo, quero string
		faltando              int
	}{
		{"troca o que tem dado", "Eu, {{cliente_nome}}.", "Eu, Maria Souza.", 0},
		{"sem dado vira colchete", "RG {{cliente_cep}}", "RG [cliente_cep]", 1},
		{"só espaço conta como sem dado", "RG {{cliente_rg}}", "RG [cliente_rg]", 1},
		{"desconhecido vira colchete", "{{nao_existe}}", "[nao_existe]", 1},
		{"repetido troca todos", "{{cliente_nome}} e {{cliente_nome}}", "Maria Souza e Maria Souza", 0},
		{"mistura conta só os que faltam", "{{processo_numero}} {{processo_vara}} {{testemunhas_lista}}", "0001234-55.2026.8.26.0100 [processo_vara] [testemunhas_lista]", 2},
		{"chave com espaço não é marcador", "{{ cliente_nome }}", "{{ cliente_nome }}", 0},
		{"sem marcador fica igual", "texto livre", "texto livre", 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			texto, faltando := Preencher(c.conteudo, valores)
			if texto != c.quero || faltando != c.faltando {
				t.Errorf("Preencher(%q) = %q, %d; quero %q, %d", c.conteudo, texto, faltando, c.quero, c.faltando)
			}
		})
	}
}

func TestDataPorExtenso(t *testing.T) {
	if got := DataPorExtenso(time.Date(2026, time.March, 5, 0, 0, 0, 0, time.UTC)); got != "05 de março de 2026" {
		t.Errorf("DataPorExtenso = %q", got)
	}
}
