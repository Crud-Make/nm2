package conhecimento

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
)

// Spec 103, item 2: só o material do escritório volta, com e sem o provedor de embedding. Todas as fontes têm o mesmo
// assunto, e as de fora são mais que o limite: filtrar depois da busca deixaria a tabela de fora.
func TestBuscarInstitucional_SoMaterialDoEscritorio(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	gravar := func(sql string, args ...any) {
		t.Helper()
		if _, err := b.pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	const texto = "Rotina da equipe, versão "
	nova := func(nome string) pgtype.UUID { t.Helper(); return b.indexada(t, b.a, nome, tipoDocumento, texto+nome) }
	arquivo := func(id pgtype.UUID, nome string) {
		t.Helper()
		gravar("UPDATE fontes_conhecimento SET nome_arquivo = $2 WHERE id = $1", id, nome)
	}
	nova("Tabela do escritório")
	arquivo(nova("Drive · Modelos/rotina.pdf"), "rotina.pdf")
	arquivo(nova("guia.pdf (2)"), "guia.pdf")
	b.indexada(t, b.b, "Do B", tipoDocumento, texto)

	var cliente, processo, importacao pgtype.UUID
	if err := b.pool.QueryRow(ctx, "INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente Fictício') RETURNING id", tenant).Scan(&cliente); err != nil {
		t.Fatal(err)
	}
	if err := b.pool.QueryRow(ctx, `WITH c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', 'x', 'Fictício') RETURNING id)
		INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por) SELECT $1, '00000000000000000001', id, 'equipe' FROM c RETURNING id`,
		tenant).Scan(&processo); err != nil {
		t.Fatal(err)
	}
	gravar("UPDATE fontes_conhecimento SET cliente_id = $2 WHERE id = $1", nova("Do cliente"), cliente)
	gravar("UPDATE fontes_conhecimento SET processo_id = $2 WHERE id = $1", nova("Do processo"), processo)
	nova("E-mail 01/02/2026 10:00 · Assunto · 18c2f3a4b5d6e7f8")
	b.indexada(t, b.a, "Mensagem renomeada", tipoDocumento, "E-mail recebido em 01/02/2026\n"+texto)
	longo := strings.Repeat("laudo ", 20) + ".pdf"
	arquivo(nova(longo[:80]+" · 18c2f3a4b5d6e7f8"), longo) // anexo de e-mail sem pasta
	nova("ClickUp · Lista / Tarefa")
	arquivo(nova("Drive · Exportação/lista.md"), "ClickUp-lista.md")
	b.indexada(t, b.a, "Drive · Backup/tarefas.md", tipoDocumento, "# Rotina da equipe\n\n**ID:** 86adx58y4\n\nTexto da tarefa.")
	arquivo(nova("Manual · Página.md"), "Manual · Página.md") // página de Doc, só o mapa da importação diz que é
	if err := b.pool.QueryRow(ctx, `INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome) VALUES ($1, 'clickup', '1', 'W') RETURNING id`, tenant).Scan(&importacao); err != nil {
		t.Fatal(err)
	}
	gravar(`WITH m AS (INSERT INTO midias (tenant_id, mime, nome_arquivo, estado, tamanho, sha256)
			VALUES ($1, 'text/plain', 'Manual · Página.md', 'disponivel', 1, 'x') RETURNING id)
		INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id) SELECT $1, 'clickup', 'pagina_doc', 'p1', id, $2 FROM m`, tenant, importacao)

	quer := []string{"Drive · Modelos/rotina.pdf", "Tabela do escritório", "guia.pdf (2)"}
	for _, falha := range []error{nil, embedding.ErrIndisponivel} {
		b.falso.err = falha
		r, err := b.s.BuscarInstitucional(ctx, tenant, "rotina da equipe 86adx58y4", 3)
		var fontes []string
		for _, i := range r.Itens {
			fontes = append(fontes, i.Fonte)
		}
		slices.Sort(fontes)
		if err != nil || !slices.Equal(fontes, quer) {
			t.Errorf("provedor %v: fontes = %q (%v), quero %q", falha, fontes, err, quer)
		}
	}
	b.falso.err = nil
	gravar("UPDATE fontes_conhecimento SET cliente_id = $2 WHERE tenant_id = $1", tenant, cliente)
	if r, err := b.s.BuscarInstitucional(ctx, tenant, "rotina da equipe", 3); err != nil || len(r.Itens) != 0 {
		t.Errorf("sem material do escritório = %+v (%v), quero vazio", r.Itens, err)
	}
}

// Item 8: o documento inteiro só entra se couber no teto; o que não cabe deixa os acertos da busca.
func TestBuscarInstitucional_DocumentoInteiroDentroDoTeto(t *testing.T) {
	b := novaBase(t)
	b.indexada(t, b.a, "Pequeno.md", tipoDocumento, manualDaEquipe(9))
	b.indexada(t, b.b, "Médio.md", tipoDocumento, manualDaEquipe(20))
	r, err := b.s.BuscarInstitucional(t.Context(), b.a.TenantID, perguntaAmpla, 8)
	if err != nil || citadas(r.Itens, 9) != 9 {
		t.Errorf("pequeno: %d de 9 (%v)", citadas(r.Itens, 9), err)
	}
	r, err = b.s.BuscarInstitucional(t.Context(), b.b.TenantID, perguntaAmpla, 8)
	soma := 0
	for _, i := range r.Itens {
		soma += utf8.RuneCountInString(i.Conteudo)
	}
	if err != nil || len(r.Itens) != 8 || soma > TetoInstitucional {
		t.Errorf("médio: %d trechos, %d caracteres (%v), quero só os 8 acertos", len(r.Itens), soma, err)
	}
}
