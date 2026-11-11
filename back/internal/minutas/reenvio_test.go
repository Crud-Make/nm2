package minutas

import (
	"net/http"
	"testing"
)

// Reenviar o mesmo arquivo que ficou ilegível volta a extraindo e agenda outra extração (documento e modelo).
func TestArquivos_ReenviarIlegivelExtraiDeNovo(t *testing.T) {
	bc := novaBancada(t)
	pdf := pdfComTexto("PETICAO INICIAL")
	enviarDoc := func() map[string]any {
		st, a := bc.enviarPDF(t, "a", bc.a.contato, pdf)
		if st != http.StatusCreated {
			t.Fatalf("enviar documento: %d %v", st, a)
		}
		return a
	}
	enviarModelo := func() map[string]any {
		corpo, tipo := form(t, "peca.docx", docxDeTeste(t, documentoXML), map[string]string{"nome": "Inicial"})
		st, m := bc.pedir(t, "a", http.MethodPost, "/v1/modelos-peca", corpo, tipo)
		if st != http.StatusCreated {
			t.Fatalf("enviar modelo: %d %v", st, m)
		}
		return m["arquivo"].(map[string]any)
	}
	for nome, enviar := range map[string]func() map[string]any{"documento": enviarDoc, "modelo": enviarModelo} {
		t.Run(nome, func(t *testing.T) {
			id := enviar()["id"]
			bc.ilegivelComJobConcluido(t, id)
			deNovo := enviar()
			if deNovo["id"] != id || deNovo["estado"] != arqExtraindo {
				t.Fatalf("reenvio = %v, quero o mesmo id em extraindo", deNovo)
			}
			if n := bc.jobsDeExtracao(t, id); n != 2 {
				t.Errorf("jobs de extração = %d, quero 2", n)
			}
		})
	}
}

// ilegivelComJobConcluido simula a extração que terminou sem ler o arquivo.
func (bc bancada) ilegivelComJobConcluido(t *testing.T, id any) {
	t.Helper()
	if _, err := bc.pool.Exec(t.Context(), `UPDATE arquivos_minuta SET estado = 'ilegivel', motivo = 'm' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	_, err := bc.pool.Exec(t.Context(), `UPDATE river_job SET state = 'completed', finalized_at = now()
		WHERE kind = 'minutas.extrair' AND args->>'arquivo_id' = $1`, id)
	if err != nil {
		t.Fatal(err)
	}
}

func (bc bancada) jobsDeExtracao(t *testing.T, id any) int {
	t.Helper()
	var n int
	if err := bc.pool.QueryRow(t.Context(), `SELECT count(*) FROM river_job WHERE kind = 'minutas.extrair' AND args->>'arquivo_id' = $1`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
