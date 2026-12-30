package migrations

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

// corte é uma fonte de um trecho só, com o fragmentador da versão dela antes e depois da migration.
type corte struct {
	arquivo, trecho string
	antes, depois   int
}

// A 0258 deixa no corte 5, para refazer, só a fonte com trecho mascarado; o PDF lido por inteiro não volta à leitura por IA.
func TestRefazTrechos_SoOMascarado(t *testing.T) {
	conferirCortes(t, 258, []corte{
		{"a.md", "Pinheiro: [CREDENCIAL_REMOVIDA]", 5, 5},
		{"b.md", "PJe senha: [protegida]", 5, 5},
		{"c.md", "Honorários da inicial", 5, 6},
		{"d.md", "Honorários da inicial", -5, -6},
		{"e.PDF", "senha: [CREDENCIAL_REMOVIDA]", 5, 6},
		{"f.pdf", "senha: [CREDENCIAL_REMOVIDA]", -5, -5},
		{"g.md", "senha: [CREDENCIAL_REMOVIDA]", 4, 4},
	})
}

// A 0259 deixa no corte 6, para refazer, só a fonte com marca, senha solta ou chave de serviço; o PDF segue a regra da 0258.
func TestRefazTrechos_SoOSuspeito(t *testing.T) {
	conferirCortes(t, 259, []corte{
		{"marca.md", "Pinheiro: [CREDENCIAL_REMOVIDA]", 6, 6},
		{"marca-antiga.md", "PJe senha: [protegida]", 6, 6},
		{"sem-dois-pontos.md", "A senha é Ficticia2030", 6, 6},
		{"ponto-e-virgula.md", "senha; X9", 6, 6},
		{"linha-de-baixo.md", "Senha do INSS\nFicticia2030", 6, 6},
		{"codigo.md", "Código de verificação 000000", 6, 6},
		{"solta.md", "Abc@123", 6, 6},
		{"simbolo-no-fim.md", "Abc2030@", 6, 6},
		{"sistema.md", "Meu INSS: ficticia2030", 6, 6},
		{"depois-do-cpf.md", "000.000.000-00 / Ficticia2030", 6, 6},
		{"sozinha.md", "Comentário\nfulano123\nfim", 6, 6},
		{"cpf.md", "CPF 000.000.000-00, nascido em 1980", 6, 7},
		{"chave.md", "O robô usa sk-" + strings.Repeat("a", 20), 6, 6},
		{"outra-chave.md", "O repositório usa glpat" + "-ficticia", 6, 6},
		{"honorarios.md", "Honorários da inicial", 6, 7},
		{"incorreta.md", "senha incorreta", 6, 7},
		{"passe.md", "São Sebastião do Passé - BA", 6, 7},
		{"em-parte.md", "Honorários da inicial", -6, -7},
		{"em-parte-suspeita.md", "senha; X9", -6, -6},
		{"inteiro.PDF", "senha; X9", 6, 7},
		{"em-parte.pdf", "senha; X9", -6, -6},
		{"corte-5.md", "Honorários da inicial", 5, 5},
	})
}

// conferirCortes grava os casos antes da migration e confere cada um ao aplicar e ao desfazer, duas vezes.
func conferirCortes(t *testing.T, migration int64, casos []corte) {
	t.Helper()
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()
	if _, err := provedor.UpTo(ctx, migration-1); err != nil {
		t.Fatalf("aplicar até a %04d: %v", migration-1, err)
	}
	versoes := gravarCortes(t, conn, casos)
	conferir := func(passo string, quer func(corte) int) {
		t.Helper()
		for i, c := range casos {
			var n int
			if err := conn.QueryRow(ctx, `SELECT fragmentador FROM versoes_conhecimento WHERE id = $1`, versoes[i]).Scan(&n); err != nil || n != quer(c) {
				t.Errorf("%s, %s: corte %d, %v; quer %d", passo, c.arquivo, n, err, quer(c))
			}
		}
	}
	for range 2 {
		if _, err := provedor.UpTo(ctx, migration); err != nil {
			t.Fatalf("aplicar %04d: %v", migration, err)
		}
		conferir("Up", func(c corte) int { return c.depois })
		if _, err := provedor.DownTo(ctx, migration-1); err != nil {
			t.Fatalf("desfazer %04d: %v", migration, err)
		}
		conferir("Down", func(c corte) int { return c.antes })
	}
}

// gravarCortes cria uma fonte, uma versão e um trecho por caso e devolve o id das versões, na ordem dos casos.
func gravarCortes(t *testing.T, conn *pgx.Conn, casos []corte) []string {
	t.Helper()
	tenant := inserir(t, conn, sqlTenant)
	pessoa := inserir(t, conn, sqlUsuario, tenant)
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
	return versoes
}
