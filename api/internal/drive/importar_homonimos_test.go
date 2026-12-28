package drive

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

const nomeContrato = "Drive · Casos/contrato.pdf"

// conferirPar exige uma fonte ativa por arquivo, com o nome próprio de cada um.
func (i importacaoFalsa) conferirPar(t *testing.T, onde string) (a, b fonteDrive) {
	t.Helper()
	a, _ = i.fonte(t, "a")
	b, _ = i.fonte(t, "b")
	if a.id == b.id || a.nome != nomeContrato || b.nome != nomeContrato+" (2)" || a.estado != "indexando" || b.estado != "indexando" {
		t.Fatalf("%s: a=%+v b=%+v", onde, a, b)
	}
	return a, b
}

func (i importacaoFalsa) rodarBem(t *testing.T) {
	t.Helper()
	if _, err := i.rodar(t); err != nil {
		t.Fatal(err)
	}
}

func (i importacaoFalsa) sql(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := i.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// Dois arquivos com o mesmo nome na pasta têm cada um a própria fonte, também com o mesmo conteúdo, e a versão nova de
// um não toca na do outro nem troca os nomes.
func TestHomonimosNaoDividemAFonte(t *testing.T) {
	for _, conteudoDoB := range []string{"outro", "igual"} {
		i := novaImportacao(t)
		i.por("a", "contrato.pdf", "igual", 1)
		i.por("b", "contrato.pdf", conteudoDoB, 1)
		i.rodarBem(t)
		a1, b1 := i.conferirPar(t, "entrada")

		i.por("b", "contrato.pdf", "segunda versão do b", 2)
		i.rodarBem(t)
		a2, b2 := i.conferirPar(t, "versão nova do segundo")
		if a2 != a1 || b2.hash == b1.hash {
			t.Fatalf("versão nova do segundo: a %+v → %+v, b %+v → %+v", a1, a2, b1, b2)
		}

		i.por("a", "contrato.pdf", "segunda versão do a", 2)
		i.rodarBem(t)
		a3, b3 := i.conferirPar(t, "versão nova do primeiro")
		if b3 != b2 || a3.hash == a2.hash {
			t.Fatalf("versão nova do primeiro: a %+v → %+v, b %+v → %+v", a2, a3, b2, b3)
		}

		// O primeiro sai da base: o segundo segue com o nome dele.
		i.sql(t, `UPDATE fontes_conhecimento SET estado = 'arquivada' WHERE id = $1`, a3.id)
		i.por("b", "contrato.pdf", "terceira versão do b", 3)
		i.rodarBem(t)
		if b, _ := i.fonte(t, "b"); b.nome != nomeContrato+" (2)" || b.estado != "indexando" {
			t.Fatalf("sem o primeiro: %+v", b)
		}
	}
}

// Fonte que não é de outro arquivo do Drive segue reaproveitada: perder o registro dos arquivos não duplica a base. O
// homônimo de outro escritório não conta.
func TestFonteSemDonoEReaproveitada(t *testing.T) {
	outro := novaImportacao(t)
	outro.por("x", "contrato.pdf", "do outro escritório", 1)
	outro.rodarBem(t)

	i := novaImportacao(t)
	i.por("a", "contrato.pdf", "do a", 1)
	i.por("b", "contrato.pdf", "do b", 1)
	i.rodarBem(t)
	a1, b1 := i.conferirPar(t, "entrada")
	i.sql(t, `DELETE FROM drive_arquivos WHERE tenant_id = $1`, i.quem.TenantID)
	i.rodarBem(t)
	if a2, b2 := i.conferirPar(t, "de novo"); a2 != a1 || b2 != b1 {
		t.Fatalf("duplicou: a %+v → %+v, b %+v → %+v", a1, a2, b1, b2)
	}
}

// O homônimo novo nasce com as marcas de acesso do primeiro, e a versão nova dele, com as próprias.
func TestHomonimoSoApertaAsMarcas(t *testing.T) {
	i := novaImportacao(t)
	marcar := func(id pgtype.UUID, restrita bool) {
		t.Helper()
		i.sql(t, `UPDATE fontes_conhecimento SET restrita_direcao = $2 WHERE id = $1`, id, restrita)
	}
	i.por("a", "contrato.pdf", "do a", 1)
	i.rodarBem(t)
	a, _ := i.fonte(t, "a")
	marcar(a.id, true)
	i.por("b", "contrato.pdf", "do b", 1)
	i.rodarBem(t)
	if _, b := i.conferirPar(t, "entrada"); !b.restrita {
		t.Fatalf("o homônimo nasceu aberto: %+v", b)
	}
	marcar(a.id, false)
	i.recusa["b"] = "403 cannotDownloadFile" // a versão recusada desliga o arquivo da fonte
	i.por("b", "contrato.pdf", "", 2)
	i.rodarBem(t)
	delete(i.recusa, "b")
	i.por("b", "contrato.pdf", "do b, liberado", 3)
	i.rodarBem(t)
	if _, b := i.conferirPar(t, "depois da recusa"); !b.restrita {
		t.Fatalf("a versão nova soltou a marca: %+v", b)
	}
}

// Fonte que dois arquivos já dividiam (importados antes de 28/12/2026): a versão nova de um sai para fonte própria e não derruba a do outro.
func TestFonteDivididaSeSeparaNaVersaoNova(t *testing.T) {
	i := novaImportacao(t)
	i.por("a", "contrato.pdf", "do a", 1)
	i.por("b", "contrato.pdf", "do b", 1)
	i.rodarBem(t)
	antes, _ := i.fonte(t, "a")
	i.sql(t, `UPDATE drive_arquivos SET fonte_id = $2 WHERE tenant_id = $1 AND arquivo_id = 'b'`, i.quem.TenantID, antes.id)
	i.sql(t, `UPDATE fontes_conhecimento SET estado = 'arquivada' WHERE tenant_id = $1 AND id <> $2`, i.quem.TenantID, antes.id)
	i.por("b", "contrato.pdf", "do b, versão 2", 2)
	i.rodarBem(t)
	if a, _ := i.conferirPar(t, "separadas"); a != antes {
		t.Fatalf("a fonte do primeiro mudou: %+v → %+v", antes, a)
	}
}
