package drive

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// arvoreFalsa é uma árvore do Drive em memória: pasta → filhos.
type arvoreFalsa map[string][]gdrive.Arquivo

func (f arvoreFalsa) Filhos(_ context.Context, id, _ string) ([]gdrive.Arquivo, string, error) {
	return f[id], "", nil
}

func (f arvoreFalsa) Arquivo(_ context.Context, id string) (gdrive.Arquivo, error) {
	return gdrive.Arquivo{ID: id, Nome: "alvo.md", Mime: "text/markdown"}, nil
}

func TestPercorrerVivoContaPorSubpastaESegueAtalho(t *testing.T) {
	pasta := gdrive.Arquivo{Mime: "application/vnd.google-apps.folder"}
	a, b, volta := pasta, pasta, pasta
	a.ID, a.Nome, b.ID, b.Nome, volta.ID, volta.Nome = "A", "Espaço A", "B", "Lista B", "A", "volta"
	atalho := gdrive.Arquivo{ID: "at", Nome: "atalho", Mime: "application/vnd.google-apps.shortcut"}
	atalho.Atalho.Alvo, atalho.Atalho.AlvoMime = "x9", "text/markdown"
	f := arvoreFalsa{
		"raiz": {{ID: "r1", Nome: "solto.md"}, a},
		"A":    {{ID: "a1", Nome: "t1.md"}, b, atalho},
		"B":    {{ID: "b1", Nome: "t2.md"}, volta},
	}
	achados, subpastas, parcial, err := percorrerVivo(context.Background(), f, "raiz")
	if err != nil || parcial || subpastas != 2 || len(achados) != 4 {
		t.Fatalf("achados=%v subpastas=%d parcial=%v err=%v", achados, subpastas, parcial, err)
	}
	quer := map[string][2]string{"r1": {"solto.md", ""}, "a1": {"Espaço A/t1.md", "Espaço A"},
		"x9": {"Espaço A/alvo.md", "Espaço A"}, "b1": {"Espaço A/Lista B/t2.md", "Espaço A"}}
	for _, x := range achados {
		if q := quer[x.id]; q[0] != x.caminho || q[1] != x.sub {
			t.Errorf("%s: caminho=%q sub=%q, quer %v", x.id, x.caminho, x.sub, q)
		}
	}
}

// novoEscritorioDrive cria tenant, admin e conta do Drive.
func novoEscritorioDrive(t *testing.T, pool *pgxpool.Pool) (tenant, admin pgtype.UUID) {
	t.Helper()
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('drive') RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@x.com', 'u', 'admin', 'h' FROM tn RETURNING tenant_id, id),
		ct AS (INSERT INTO drive_contas (tenant_id, endereco, token_cifrado) SELECT id, 'c@x.com', '\x00' FROM tn)
		SELECT tenant_id, id FROM us`).Scan(&tenant, &admin)
	if err != nil {
		t.Fatal(err)
	}
	return tenant, admin
}

// arquivoNaBase grava o arquivo do Drive e, com estado, a fonte dele.
func arquivoNaBase(t *testing.T, pool *pgxpool.Pool, tenant, admin pgtype.UUID, id, estado, motivo, caminho string, em time.Time) {
	t.Helper()
	_, err := pool.Exec(t.Context(), `WITH f AS (INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, estado, hash_conteudo, criada_por)
			SELECT $1, 'Drive · ' || $2 || uuidv7()::text, 'documento', $3, 'h', $4 WHERE $3 <> '' RETURNING id)
		INSERT INTO drive_arquivos (tenant_id, arquivo_id, modificado_em, fonte_id, motivo, caminho)
		VALUES ($1, $2, $5, (SELECT id FROM f), nullif($6, ''), nullif($7, ''))`, tenant, id, estado, admin, em, motivo, caminho)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCruzarClassificaPeloEstadoESoDoTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	m := New(pool, nil, nil, nil, nil)
	tenant, admin := novoEscritorioDrive(t, pool)
	outro, outroAdmin := novoEscritorioDrive(t, pool)
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	arquivoNaBase(t, pool, tenant, admin, "pronto", "pronta", "", "ClickUp/A/pronto.md", t0)
	arquivoNaBase(t, pool, tenant, admin, "indexa", "indexando", "", "ClickUp/A/indexa.md", t0)
	arquivoNaBase(t, pool, tenant, admin, "semtexto", "sem_texto", "", "ClickUp/B/semtexto.md", t0)
	arquivoNaBase(t, pool, tenant, admin, "pulado", "", "acima de 25 MB", "", t0)
	arquivoNaBase(t, pool, tenant, admin, "velho", "arquivada", "", "ClickUp/B/velho.md", t0)
	arquivoNaBase(t, pool, tenant, admin, "fora", "pronta", "", "Pessoal/fora.md", t0)
	arquivoNaBase(t, pool, outro, outroAdmin, "novo", "pronta", "", "ClickUp/A/novo.md", t0) // de outro tenant
	achados := []achado{{id: "pronto", sub: "A"}, {id: "indexa", sub: "A"}, {id: "semtexto", sub: "B"},
		{id: "pulado"}, {id: "velho", sub: "B"}, {id: "novo", sub: "A"}}
	for i := range achados {
		achados[i].modificado = t0
	}
	achados[4].modificado = t0.Add(time.Hour) // versão nova no Drive de uma fonte arquivada
	var a Auditoria
	if err := m.cruzar(t.Context(), tenant, achados, &a); err != nil {
		t.Fatal(err)
	}
	quer := ContagemAuditoria{NoDrive: 6, Indexados: 1, Pendentes: 1, Falhas: 2, NaoImportados: 2}
	if a.ContagemAuditoria != quer {
		t.Fatalf("contagem %+v, quer %+v", a.ContagemAuditoria, quer)
	}
	if len(a.PorSubpasta) != 3 || a.PorSubpasta[0].Nome != raiz || a.PorSubpasta[1].Nome != "A" || a.PorSubpasta[1].NoDrive != 3 {
		t.Fatalf("por subpasta: %+v", a.PorSubpasta)
	}
	if len(a.Problemas) != 5 || a.Problemas[1].Motivo != "sem_texto" || a.Problemas[2].Motivo != "acima de 25 MB" {
		t.Fatalf("problemas: %+v", a.Problemas)
	}
	conferirPermitidas(t, m, tenant, outro)
}

// conferirPermitidas: sem pastas, foraDasPermitidas não vem; com "ClickUp", só a fonte de Pessoal/ fica fora.
func conferirPermitidas(t *testing.T, m *Modulo, tenant, outro pgtype.UUID) {
	t.Helper()
	if n, err := m.foraDasPermitidas(t.Context(), tenant); err != nil || n != nil {
		t.Fatalf("sem pastas permitidas: %v %v", n, err)
	}
	if err := m.gravarPastas(t.Context(), tenant, []PastaPermitida{{ID: "p1", Nome: "ClickUp"}}); err != nil {
		t.Fatal(err)
	}
	if n, err := m.foraDasPermitidas(t.Context(), tenant); err != nil || n == nil || *n != 1 {
		t.Fatalf("fora das permitidas: %v %v", n, err)
	}
	if p, err := m.VerPastas(t.Context(), outro); err != nil || len(p.Pastas) != 0 {
		t.Fatalf("pastas de outro tenant: %+v %v", p, err)
	}
}

// Spec 089, itens 1 e 2: fonte pronta de arquivo que mudou no Drive é versão nova, a que a importação traz; os milésimos do
// Google voltam iguais do Postgres.
func TestCruzar_FontePronta_VersaoNovaNaoContaComoIndexada(t *testing.T) {
	pool := testebanco.Pool(t)
	m := New(pool, nil, nil, nil, nil)
	tenant, admin := novoEscritorioDrive(t, pool)
	importada, err := time.Parse(time.RFC3339, "2026-12-01T10:00:00.987Z")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"igual", "mudou"} {
		arquivoNaBase(t, pool, tenant, admin, id, "pronta", "", "ClickUp/"+id+".md", importada)
	}
	achados := []achado{{id: "igual", modificado: importada}, {id: "mudou", modificado: importada.Add(time.Millisecond)}}
	var a Auditoria
	if err := m.cruzar(t.Context(), tenant, achados, &a); err != nil {
		t.Fatal(err)
	}
	if quer := (ContagemAuditoria{NoDrive: 2, Indexados: 1, NaoImportados: 1}); a.ContagemAuditoria != quer {
		t.Errorf("contagem %+v, quer %+v", a.ContagemAuditoria, quer)
	}
	if len(a.Problemas) != 1 || a.Problemas[0].Situacao != naoImportado || a.Problemas[0].Motivo != versaoNova {
		t.Errorf("problemas: %+v", a.Problemas)
	}
	regs, err := m.registros(t.Context(), tenant, achados)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range achados {
		if entra := precisa(true, regs[x.id].modificado, gdrive.Arquivo{ID: x.id, ModificadoEm: x.modificado}); entra != (x.id == "mudou") {
			t.Errorf("%s: a importação traz = %v", x.id, entra)
		}
	}
}
