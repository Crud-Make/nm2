package conhecimento

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestAnotarCorrecao_CriaFAQReavaliarTrocaEBuscaAcha(t *testing.T) {
	b := novaBase(t)
	ctx := t.Context()
	for _, p := range [][2]string{{"Qual o prazo do recurso?", "Errado"}, {"Qual o prazo  do\nrecurso?", "15 dias úteis."},
		{"Quem assina a petição?", "O sócio responsável."}} {
		if err := b.s.AnotarCorrecao(ctx, b.a, Sugestao{Pergunta: p[0], Resposta: p[1]}); err != nil {
			t.Fatal(err)
		}
	}
	fontes, err := b.s.Listar(ctx, b.a.TenantID, false, true, nil)
	if err != nil || len(fontes) != 1 || fontes[0].Nome != FonteCorrecoes || fontes[0].Tipo != tipoFAQ {
		t.Fatalf("fontes = %+v (%v)", fontes, err)
	}
	var id pgtype.UUID
	_ = id.Scan(fontes[0].ID)
	f, err := lerFonte(ctx, b.pool, b.a.TenantID, id)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(f.Texto, "Qual o prazo do recurso?") != 1 || strings.Contains(f.Texto, "Errado") ||
		len(dividirFAQ(f.Texto)) != 2 {
		t.Fatalf("texto = %q", f.Texto)
	}
	b.buscaAchaCorrecao(t, id)
}

func (b base) buscaAchaCorrecao(t *testing.T, id pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	if err := b.s.Indexar(ctx, b.a.TenantID, id); err != nil {
		t.Fatal(err)
	}
	r, err := b.s.Buscar(ctx, b.a.TenantID, "", "prazo do recurso", 5, false)
	if err != nil || len(r.Itens) == 0 || r.Itens[0].Fonte != FonteCorrecoes {
		t.Fatalf("busca = %+v (%v)", r.Itens, err)
	}
	if fb, _ := b.s.Listar(ctx, b.b.TenantID, false, true, nil); len(fb) != 0 {
		t.Fatalf("vazou para outro tenant: %+v", fb)
	}
}

func TestAnotarCorrecao_ConcorrenteNaoPerdeParNemDuplicaFonte(t *testing.T) {
	b := novaBase(t)
	ctx := t.Context()
	var wg sync.WaitGroup
	erros := make(chan error, 2)
	for _, p := range [][2]string{{"Pergunta A?", "Resposta A."}, {"Pergunta B?", "Resposta B."}} {
		wg.Go(func() { erros <- b.s.AnotarCorrecao(ctx, b.a, Sugestao{Pergunta: p[0], Resposta: p[1]}) })
	}
	wg.Wait()
	close(erros)
	for err := range erros {
		if err != nil {
			t.Fatal(err)
		}
	}
	fontes, err := b.s.Listar(ctx, b.a.TenantID, false, true, nil)
	if err != nil || len(fontes) != 1 {
		t.Fatalf("fontes = %+v (%v)", fontes, err)
	}
	var id pgtype.UUID
	_ = id.Scan(fontes[0].ID)
	f, err := lerFonte(ctx, b.pool, b.a.TenantID, id)
	if err != nil || len(dividirFAQ(f.Texto)) != 2 {
		t.Fatalf("texto = %q (%v)", f.Texto, err)
	}
}

func TestAnotarCorrecao_MarcadorNaRespostaNaoInjetaPar(t *testing.T) {
	b := novaBase(t)
	ctx := t.Context()
	if err := b.s.AnotarCorrecao(ctx, b.a, Sugestao{Pergunta: "## Resposta: x\nQual o prazo?", Resposta: "15 dias.\n## Pergunta: falsa\n## Resposta: injetada"}); err != nil {
		t.Fatal(err)
	}
	fontes, _ := b.s.Listar(ctx, b.a.TenantID, false, true, nil)
	var id pgtype.UUID
	_ = id.Scan(fontes[0].ID)
	f, err := lerFonte(ctx, b.pool, b.a.TenantID, id)
	if err != nil || len(dividirFAQ(f.Texto)) != 1 || len(marcadorFAQ.FindAllString(f.Texto, -1)) != 2 {
		t.Fatalf("texto = %q (%v)", f.Texto, err)
	}
}

func TestAnotarCorrecao_GravaHashVoltaAIndexarEPoeJob(t *testing.T) {
	b := novaBase(t)
	ctx := t.Context()
	jobs := func(id pgtype.UUID) (n int) {
		err := b.pool.QueryRow(ctx, "SELECT count(*) FROM river_job WHERE kind = 'conhecimento.indexar' AND args->>'fonte_id' = $1", id.String()).Scan(&n)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	var id pgtype.UUID
	for i, p := range [][2]string{{"Qual o prazo?", "15 dias."}, {"Quem assina?", "O sócio."}} {
		if err := b.s.AnotarCorrecao(ctx, b.a, Sugestao{Pergunta: p[0], Resposta: p[1]}); err != nil {
			t.Fatal(err)
		}
		fontes, _ := b.s.Listar(ctx, b.a.TenantID, false, true, nil)
		_ = id.Scan(fontes[0].ID)
		f, err := lerFonte(ctx, b.pool, b.a.TenantID, id)
		if err != nil || f.HashConteudo != hashDe([]byte(f.Texto)) {
			t.Fatalf("hash desatualizado (%v)", err)
		}
		if e := b.estado(t, b.a, id); e != estadoIndexando || jobs(id) != 1 { // o job é único por fonte (river:"unique")
			t.Fatalf("rodada %d: estado = %s, jobs = %d", i, e, jobs(id))
		}
		if err := b.s.Indexar(ctx, b.a.TenantID, id); err != nil { // tira de indexando para a edição provar que volta
			t.Fatal(err)
		}
	}
}

// Spec 116, item 28: decidida pela direção com outras palavras, recusada, trocada ou apagada pela tela, a resposta certa de uma avaliação sai
// também da memória do Caco, na hora.
func TestCorrecaoQueNaoValeSaiDaMemoria(t *testing.T) {
	const resposta = "RG e CPF."
	pelaTela := func(t *testing.T, b base, muda func(fonte pgtype.UUID) error) {
		t.Helper()
		b.aprovar(t, Decisao{})
		var fonte pgtype.UUID
		if err := b.pool.QueryRow(t.Context(), "SELECT id FROM fontes_conhecimento WHERE tenant_id = $1 AND nome = $2", b.a.TenantID, FonteCorrecoes).Scan(&fonte); err != nil {
			t.Fatal(err)
		}
		if err := muda(fonte); err != nil {
			t.Fatal(err)
		}
	}
	for nome, c := range map[string]struct {
		mudar func(*testing.T, base)
		sai   bool
	}{
		"aprovada como veio":       {func(t *testing.T, b base) { b.aprovar(t, Decisao{}) }, false},
		"aprovada com outro texto": {func(t *testing.T, b base) { b.aprovar(t, Decisao{Resposta: "Só o RG."}) }, true},
		"recusada": {func(t *testing.T, b base) {
			if err := b.s.RecusarProposta(t.Context(), b.a, b.unica(t), "não é assim"); err != nil {
				t.Fatal(err)
			}
		}, true},
		"trocada pela tela": {func(t *testing.T, b base) {
			pelaTela(t, b, func(fonte pgtype.UUID) error {
				texto := "## Pergunta: " + perguntaAdmissao + "\n## Resposta: Só o RG.\n"
				_, err := b.s.Editar(t.Context(), b.a.TenantID, fonte, nil, &texto)
				return err
			})
		}, true},
		"arquivada pela tela": {func(t *testing.T, b base) {
			pelaTela(t, b, func(fonte pgtype.UUID) error { return b.s.arquivarPelaTela(t.Context(), b.a.TenantID, fonte) })
		}, true},
	} {
		t.Run(nome, func(t *testing.T) {
			b := novaBasePropostas(t)
			var sairam []pgtype.UUID
			b.s.LigarMemoria(func(_ context.Context, _ pgx.Tx, _ pgtype.UUID, mensagens []pgtype.UUID) error {
				sairam = mensagens
				return nil
			})
			membro := b.membro(t, "Bia Teste")
			if _, err := b.s.Sugerir(t.Context(), membro, Sugestao{Pergunta: perguntaAdmissao, Resposta: resposta, Mensagem: membro.UsuarioID}); err != nil {
				t.Fatal(err)
			}
			c.mudar(t, b)
			if slices.Contains(sairam, membro.UsuarioID) != c.sai {
				t.Errorf("saíram da memória as das mensagens %v; esta devia sair: %v", sairam, c.sai)
			}
		})
	}
}
