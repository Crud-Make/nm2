package migrations

import "testing"

// A 0258 deixa no corte 5, para refazer, só a fonte com trecho mascarado; o PDF lido por inteiro não volta à leitura por IA.
func TestRefazTrechos_SoOMascarado(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()
	if _, err := provedor.UpTo(ctx, 257); err != nil {
		t.Fatalf("aplicar até a 0257: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	pessoa := inserir(t, conn, `INSERT INTO usuarios (tenant_id, nome, email, senha_hash, papel) VALUES ($1, 'Ana', 'ana@exemplo.com', 'x', 'admin') RETURNING id`, tenant)
	casos := []struct {
		arquivo, trecho string
		antes, depois   int
	}{
		{"a.md", "Pinheiro: [CREDENCIAL_REMOVIDA]", 5, 5},
		{"b.md", "PJe senha: [protegida]", 5, 5},
		{"c.md", "Honorários da inicial", 5, 6},
		{"d.md", "Honorários da inicial", -5, -6},
		{"e.PDF", "senha: [CREDENCIAL_REMOVIDA]", 5, 6},
		{"f.pdf", "senha: [CREDENCIAL_REMOVIDA]", -5, -5},
		{"g.md", "senha: [CREDENCIAL_REMOVIDA]", 4, 4},
	}
	versoes := make([]string, len(casos))
	for i, c := range casos {
		versoes[i] = inserir(t, conn, `WITH f AS (INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, estado, hash_conteudo, nome_arquivo, criada_por)
				VALUES ($1, $3, 'documento', 'pronta', 'h', $3, $2) RETURNING id),
			v AS (INSERT INTO versoes_conhecimento (tenant_id, fonte_id, numero, modelo_embedding, hash_conteudo, fragmentador)
				SELECT $1, id, 1, 'm', 'h', $4 FROM f RETURNING id, fonte_id),
			t AS (INSERT INTO trechos_conhecimento (tenant_id, versao_id, fonte_id, posicao, conteudo, embedding)
				SELECT $1, id, fonte_id, 0, $5, array_fill(0.1::real, ARRAY[1536])::public.vector FROM v)
			SELECT id FROM v`, tenant, pessoa, c.arquivo, c.antes, c.trecho)
	}
	conferir := func(passo string, quer func(antes, depois int) int) {
		t.Helper()
		for i, c := range casos {
			var n int
			if err := conn.QueryRow(ctx, `SELECT fragmentador FROM versoes_conhecimento WHERE id = $1`, versoes[i]).Scan(&n); err != nil || n != quer(c.antes, c.depois) {
				t.Errorf("%s, %s: corte %d, %v; quer %d", passo, c.arquivo, n, err, quer(c.antes, c.depois))
			}
		}
	}
	for range 2 {
		if _, err := provedor.UpTo(ctx, 258); err != nil {
			t.Fatalf("aplicar 0258: %v", err)
		}
		conferir("Up", func(_, depois int) int { return depois })
		if _, err := provedor.DownTo(ctx, 257); err != nil {
			t.Fatalf("desfazer 0258: %v", err)
		}
		conferir("Down", func(antes, _ int) int { return antes })
	}
}
