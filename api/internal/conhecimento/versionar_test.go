package conhecimento

import "testing"

// Nome repetido nunca pede para renomear: mesmo hash reaproveita a fonte; hash diferente vira nova versão dela.
func TestEnviarNomeRepetido(t *testing.T) {
	b := novaBase(t)
	ctx := t.Context()
	v1 := []byte("%PDF-1.7 primeira")
	f1, err := b.s.Enviar(ctx, b.a, "contrato", "contrato.pdf", v1)
	if err != nil {
		t.Fatal(err)
	}

	igual, err := b.s.Enviar(ctx, b.a, "Contrato", "contrato.pdf", v1)
	if err != nil || igual.ID != f1.ID {
		t.Fatalf("mesmo hash deveria reaproveitar %s: %+v %v", f1.ID, igual, err)
	}

	v2 := []byte("%PDF-1.7 segunda")
	nova, err := b.s.Enviar(ctx, b.a, "contrato", "contrato-v2.pdf", v2)
	if err != nil || nova.ID != f1.ID || nova.Estado != estadoIndexando || nova.NomeArquivo != "contrato-v2.pdf" {
		t.Fatalf("hash diferente deveria virar nova versão de %s: %+v %v", f1.ID, nova, err)
	}
	var hash string
	if err := b.pool.QueryRow(ctx, `SELECT hash_conteudo FROM fontes_conhecimento WHERE id = $1`, f1.ID).Scan(&hash); err != nil || hash != hashDe(v2) {
		t.Fatalf("hash da fonte não foi trocado: %q %v", hash, err)
	}
	if dados, err := b.s.arquivos.ler(b.a.TenantID.String(), f1.ID); err != nil || string(dados) != string(v2) {
		t.Fatalf("arquivo da fonte não foi trocado: %q %v", dados, err)
	}

	// FAQ não tem versão de arquivo: o documento entra com sufixo.
	b.indexada(t, b.a, "faq", tipoFAQ, faqHonorarios)
	suf, err := b.s.Enviar(ctx, b.a, "faq", "faq.pdf", v1)
	if err != nil || suf.Nome != "faq (2)" {
		t.Fatalf("esperava o sufixo (2): %+v %v", suf, err)
	}
}
