package conhecimento

import (
	"strings"
	"testing"
)

// Spec 115, itens 13 e 18: trecho gravado antes da máscara de hoje. A auditoria conta um por um os textos com senha da
// bateria, nenhum dos sem senha, e o comando de máscara deixa a conta em zero.
func TestAuditar_BateriaDaMascara(t *testing.T) {
	b := novaBase(t)
	bat := lerBateria(t)
	fonte := b.indexada(t, b.a, "export.md", tipoDocumento, "Texto qualquer do escritório.")
	com := []string{"usei a chave AI" + "za" + strings.Repeat("C", 35) + " no teste"}
	for _, c := range bat.ComSenha {
		com = append(com, c.Texto)
	}
	for i, texto := range append(com, bat.SemSenha...) {
		if _, err := b.pool.Exec(t.Context(), `INSERT INTO trechos_conhecimento (tenant_id, fonte_id, versao_id, posicao, conteudo, embedding)
			SELECT tenant_id, fonte_id, versao_id, $2::integer, $3, embedding FROM trechos_conhecimento WHERE fonte_id = $1 AND posicao = 0`,
			fonte, i+1, texto); err != nil {
			t.Fatal(err)
		}
	}
	confere := func(quer int) {
		t.Helper()
		a, err := b.s.Auditar(t.Context(), b.a.TenantID)
		if err != nil || a.TrechosComCredencial != quer {
			t.Fatalf("trechos com credencial = %d, quer %d (erro %v)", a.TrechosComCredencial, quer, err)
		}
	}
	confere(len(com))
	if n, err := b.s.MascararSenhasExistentes(t.Context()); err != nil || n < len(com) { // conta também o de outro pacote, que divide o banco
		t.Fatalf("mascarados = %d, quer %d ou mais (erro %v)", n, len(com), err)
	}
	confere(0)
}
