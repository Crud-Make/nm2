package conhecimento

import (
	"bytes"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 105, itens 3 e 5: a fonte que estava no ar só com valores é refeita; sem a leitura por IA fica pronta com o
// motivo e sem os valores, a rodada automática não insiste, e o reindexar pedido pela pessoa lê a tabela.
func TestRefazer_TabelaComNomesEmImagem(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	id := b.indexada(t, b.a, "Preços.pdf", tipoDocumento, "R$ 111\nR$ 1.222\nR$ 211\nR$ 2.222")
	p, err := b.s.arquivos.receber(tenant.String(), bytes.NewReader(nomesEmImagem()))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Fechar()
	if err := b.s.arquivos.gravar(tenant.String(), id.String(), p); err != nil {
		t.Fatal(err)
	}
	if _, err := b.pool.Exec(ctx, `WITH v AS (UPDATE versoes_conhecimento SET fragmentador = 4 WHERE fonte_id = $1)
		UPDATE fontes_conhecimento SET nome_arquivo = 'precos.pdf' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}

	refazer := func() {
		t.Helper()
		if _, err := b.s.Refragmentar(ctx, 1000); err != nil {
			t.Fatal(err)
		}
	}
	refazer()
	if e := b.estado(t, b.a, id); e != estadoIndexando {
		t.Fatalf("a fonte antiga ficou %s", e)
	}
	motivo, texto, fragmentador := b.reindexada(t, id)
	if !strings.HasPrefix(motivo, "Lida em parte") || strings.Contains(texto, "R$") || fragmentador != -fragmentadorAtual {
		t.Fatalf("sem ia: motivo %q, fragmentador %d, texto %q", motivo, fragmentador, texto)
	}
	refazer()
	if e := b.estado(t, b.a, id); e != estadoPronta {
		t.Fatalf("a rodada insistiu na lida em parte: %s", e)
	}

	b.s.LigarMidia(&iaDeTabela{lidas: []string{tabelaLida}})
	motivo, texto, fragmentador = b.reindexada(t, id)
	if motivo != "" || !strings.Contains(texto, tabelaLida) || fragmentador != fragmentadorAtual {
		t.Fatalf("com ia: motivo %q, fragmentador %d, texto %q", motivo, fragmentador, texto)
	}
}

// reindexada roda o job e devolve o que ficou no ar.
func (b base) reindexada(t *testing.T, id pgtype.UUID) (motivo, texto string, fragmentador int16) {
	t.Helper()
	if err := b.s.Indexar(t.Context(), b.a.TenantID, id); err != nil {
		t.Fatal(err)
	}
	f, err := lerFonte(t.Context(), b.pool, b.a.TenantID, id)
	if err != nil || f.Estado != estadoPronta {
		t.Fatalf("estado %s (%v)", f.Estado, err)
	}
	ts, err := b.s.trechosAtivos(t.Context(), b.a.TenantID, id)
	if err != nil {
		t.Fatal(err)
	}
	for _, tr := range ts {
		texto += tr.conteudo + "\n"
	}
	return f.Motivo, texto, f.FragmentadorAtivo
}

// Spec 105, item 5: a refeita automática não manda ao modelo a página de documento que não é institucional; a do material
// institucional vai, e a outra espera o pedido da pessoa. O histórico chega ao Caco (spec 106, item 4), mas também espera.
func TestRefazer_SoOInstitucionalVaiAoModelo(t *testing.T) {
	for nome, vai := range map[string]bool{"Contrato do cliente.pdf": false, "CACO-Preços": true, "CACO-Histórico": false} {
		t.Run(nome, func(t *testing.T) {
			b := novaBase(t)
			ctx, tenant := t.Context(), b.a.TenantID
			id := b.indexada(t, b.a, nome, tipoDocumento, "R$ 111\nR$ 1.222\nR$ 211\nR$ 2.222")
			if nome == "CACO-Histórico" {
				b.marcar(t, id, situacaoHistorica, "")
			}
			p, err := b.s.arquivos.receber(tenant.String(), bytes.NewReader(nomesEmImagem()))
			if err != nil {
				t.Fatal(err)
			}
			defer p.Fechar()
			if err := b.s.arquivos.gravar(tenant.String(), id.String(), p); err != nil {
				t.Fatal(err)
			}
			if _, err := b.pool.Exec(ctx, `WITH v AS (UPDATE versoes_conhecimento SET fragmentador = 4 WHERE fonte_id = $1)
				UPDATE fontes_conhecimento SET nome_arquivo = 'precos.pdf' WHERE id = $1`, id); err != nil {
				t.Fatal(err)
			}
			b.s.LigarMidia(&iaDeTabela{lidas: []string{tabelaLida}})
			motivo, texto, _ := b.reindexada(t, id)
			if leu := strings.Contains(texto, tabelaLida); leu != vai || (motivo == "") != vai {
				t.Fatalf("foi ao modelo: %v, quero %v; motivo %q", leu, vai, motivo)
			}
			if motivo, texto, _ = b.reindexada(t, id); motivo != "" || !strings.Contains(texto, tabelaLida) {
				t.Fatalf("a pedido: motivo %q, texto %q", motivo, texto)
			}
		})
	}
}
