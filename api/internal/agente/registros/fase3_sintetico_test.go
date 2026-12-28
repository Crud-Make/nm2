package registros

import (
	"crypto/md5" //nolint:gosec // só informa o md5 do arquivo gerado, como a conferência do Thiago
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

// Gerador determinístico da Fase 3: 573 tarefas inventadas no formato do JSONL do ClickUp (as 15 chaves de
// jsonlSintetico), com lacunas de propósito (responsável nulo e lista vazia, prazo nulo e "não retornado", status com
// acento e caixa diferentes). Nenhum dado real.
var (
	f3SintEspacos = []string{"Jurídico", "Administrativo"}
	f3SintPastas  = []string{"Casos", "Rotina", "Arquivo"}
	f3SintListas  = []string{"Benefício Previdenciário", "Benefício Assistencial", "Trabalhista", "Cível", "Família", "Tributário"}
	f3SintStatus  = []string{"em andamento", "concluída", "aguardando perícia", "Em análise", "cancelada"}
	f3SintPessoas = []string{"Ana Souza", "Bruno Lima", "Carla Dias", "Davi Rocha", "Elisa Prado"}
)

func f3Sintetico(n int) []byte {
	var b strings.Builder
	for i := range n {
		id := fmt.Sprintf("f3s%04d", i+1)
		var resp any
		switch i % 11 {
		case 0:
			resp = nil
		case 1:
			resp = []any{}
		case 2:
			resp = []any{f3SintPessoas[i%5], f3SintPessoas[(i+1)%5], f3SintPessoas[i%5]} // repetido na mesma tarefa
		default:
			resp = []any{f3SintPessoas[(i/3)%5]}
		}
		var prazo any
		switch i % 13 {
		case 0:
			prazo = nil
		case 1:
			prazo = "não retornado pela origem."
		default:
			h := (i*5)%12 + 1
			ampm := map[bool]string{true: "AM", false: "PM"}[i%2 == 0]
			prazo = fmt.Sprintf("%02d/%02d/2025 %02d:%02d %s (America/Sao_Paulo)", i%12+1, (i*7)%28+1, h, (i*11)%60, ampm)
		}
		linha, _ := json.Marshal(map[string]any{
			"clickup_id": id, "titulo": "Tarefa sintética " + id, "espaco": f3SintEspacos[i%2], "pasta": f3SintPastas[(i/2)%3],
			"lista": f3SintListas[(i*5)%6], "status_historico": f3SintStatus[(i*3)%5], "prioridade_historica": nil,
			"inicio_historico": nil, "prazo_historico": prazo, "arquivada_historico": nil,
			"metadados_parciais": map[string]any{"origem": "sintetico"}, "link_original": "https://app.clickup.com/t/" + id,
			"fonte": "clickup", "validacao_operacional": "validada", "responsaveis_historicos": resp,
		})
		b.Write(linha)
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

// TestFase3GerarSintetico grava o JSONL sintético em NM_FASE3_GERAR e mostra as referências dele (para rodar o
// TestFase3Validacao sem o arquivo real). Sem a variável, pula.
func TestFase3GerarSintetico(t *testing.T) {
	destino := os.Getenv("NM_FASE3_GERAR")
	if destino == "" {
		t.Skip("sem NM_FASE3_GERAR")
	}
	dados := f3Sintetico(f3RefRegistros)
	if err := os.WriteFile(destino, dados, 0o600); err != nil { //nolint:gosec // caminho dado por quem roda (NM_FASE3_GERAR)
		t.Fatal(err)
	}
	m, s := md5.Sum(dados), sha256.Sum256(dados) //nolint:gosec // ver o import
	t.Logf("NM_FASE3_SHA256=%s NM_FASE3_MD5=%s NM_FASE3_BYTES=%d NM_FASE3_REGISTROS=%d",
		hex.EncodeToString(s[:]), hex.EncodeToString(m[:]), len(dados), f3RefRegistros)
}

// TestFase3SinteticoDeterministico: o gerador dá sempre os mesmos bytes, 573 linhas e IDs únicos, pelo leitor
// independente (roda sem banco).
func TestFase3SinteticoDeterministico(t *testing.T) {
	a, b := f3Sintetico(f3RefRegistros), f3Sintetico(f3RefRegistros)
	if string(a) != string(b) {
		t.Fatal("gerador não determinístico")
	}
	br := f3LerBruto(a)
	if br.linhas != f3RefRegistros || len(br.ids) != f3RefRegistros || br.ilegiveis != 0 || br.foraDe15 != 0 {
		t.Fatalf("sintético: linhas=%d ids=%d ilegiveis=%d fora=%d", br.linhas, len(br.ids), br.ilegiveis, br.foraDe15)
	}
}
