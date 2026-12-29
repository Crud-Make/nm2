package conhecimento

import (
	"context"
	"fmt"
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
	drive := func(id pgtype.UUID, caminho string) {
		t.Helper()
		gravar(`INSERT INTO drive_arquivos (tenant_id, arquivo_id, modificado_em, fonte_id, nome, mime, caminho)
			VALUES ($1, $2::uuid::text, now(), $2::uuid, 'x', 'text/plain', NULLIF($3, ''))`, tenant, id, caminho)
	}
	drive(nova("Tabela do escritório"), "TREINAMENTO CACO/tabela.pdf")
	nova("CACO-XX-v1-Rotina")
	b.indexada(t, b.a, "Correções", tipoFAQ, "## P: rotina da equipe\n## R: "+texto)
	b.indexada(t, b.b, "CACO-do-B", tipoDocumento, texto)

	var cliente, processo pgtype.UUID
	if err := b.pool.QueryRow(ctx, "INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente Fictício') RETURNING id", tenant).Scan(&cliente); err != nil {
		t.Fatal(err)
	}
	if err := b.pool.QueryRow(ctx, `WITH c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', 'x', 'Fictício') RETURNING id)
		INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por) SELECT $1, '00000000000000000001', id, 'equipe' FROM c RETURNING id`,
		tenant).Scan(&processo); err != nil {
		t.Fatal(err)
	}
	gravar("UPDATE fontes_conhecimento SET cliente_id = $2 WHERE id = $1", nova("CACO-do-cliente"), cliente)
	gravar("UPDATE fontes_conhecimento SET processo_id = $2 WHERE id = $1", nova("CACO-do-processo"), processo)
	nova("anexo solto do chat.pdf")
	nova("E-mail 01/02/2026 10:00 · Assunto · 18c2f3a4b5d6e7f8")
	drive(nova("Drive sem pasta conhecida"), "")
	drive(nova("Drive de outra pasta"), "Outra pasta/TREINAMENTO CACO/x.pdf")
	drive(b.indexada(t, b.a, "Drive com tarefa", tipoDocumento, "# Rotina da equipe\n\n**ID:** 86adx58y4\n\nTexto da tarefa."), "TREINAMENTO CACO/tarefas.md")

	quer := []string{"CACO-XX-v1-Rotina", "Correções", "Tabela do escritório"}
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
	b.indexada(t, b.a, "CACO-Pequeno.md", tipoDocumento, manualDaEquipe(9))
	b.indexada(t, b.b, "CACO-Médio.md", tipoDocumento, manualDaEquipe(20))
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

// Spec 106, item 4: o histórico vai junto em toda área, depois do vigente e com a situação ao lado, com e sem o provedor de
// embedding. O vigente enche o limite: se os dois dividissem o espaço, um deles ficaria de fora.
func TestBuscarInstitucional_HistoricoDepoisDoVigente(t *testing.T) {
	b := novaBase(t)
	const texto = "Rotina da equipe, versão "
	nova := func(nome, situacao, valeAte string) pgtype.UUID {
		t.Helper()
		id := b.indexada(t, b.a, nome, tipoDocumento, texto+nome)
		b.marcar(t, id, situacao, valeAte)
		return id
	}
	nova("Vigente 1", situacaoOficial, "")
	nova("Vigente 2", situacaoOficial, "")
	nova("Marcada", situacaoHistorica, "2026-03-10")
	// As que podem vir são no máximo maxHistoricos em cada caso: a que passar indevida não fica escondida pelo limite.
	nova("Ninguém validou", situacaoNaoValidada, "")
	doCliente := nova("Do cliente", situacaoHistorica, "")
	b.gravar(t, "UPDATE fontes_conhecimento SET cliente_id = $2 WHERE id = $1", doCliente, b.clienteFicticio(t))
	b.gravar(t, "UPDATE fontes_conhecimento SET restrita_direcao = true WHERE id = $1", nova("Da direção", situacaoHistorica, ""))
	b.gravar(t, "UPDATE fontes_conhecimento SET areas = '{financeiro}' WHERE id = $1", nova("Do financeiro", situacaoOficial, "2026-04-20"))
	b.gravar(t, "UPDATE fontes_conhecimento SET situacao = 'historica' WHERE id = $1", b.indexada(t, b.b, "De outro escritório", tipoDocumento, texto))

	const v1, v2 = "Vigente 1: oficial", "Vigente 2: oficial"
	const marcada, vencida, daDirecao = "Marcada: histórica, valeu até 10/03/2026", "Do financeiro: histórica, valeu até 20/04/2026", "Da direção: histórica"
	conferir := func(nome string, ctx context.Context, quer ...string) {
		t.Helper()
		for _, falha := range []error{nil, embedding.ErrIndisponivel} {
			b.falso.err = falha
			r, err := b.s.BuscarInstitucional(ctx, b.a.TenantID, "rotina da equipe", 2)
			var got []string
			for _, i := range r.Itens {
				got = append(got, i.Fonte+": "+i.Situacao)
			}
			slices.Sort(got[:min(2, len(got))])
			slices.Sort(got[min(2, len(got)):])
			if err != nil || !slices.Equal(got, append([]string{v1, v2}, quer...)) {
				t.Errorf("%s, provedor %v: %q (%v), quero os dois vigentes e depois %q", nome, falha, got, err, quer)
			}
		}
		b.falso.err = nil
	}
	conferir("equipe", t.Context(), marcada)
	conferir("financeiro", ComAreas(t.Context(), []string{"financeiro"}), vencida, marcada)
	conferir("direção", ComDirecao(t.Context()), daDirecao, vencida, marcada)
	b.marcar(t, b.indexada(t, b.a, "Cópia antiga", tipoDocumento, texto+"Vigente 1"), situacaoHistorica, "")
	conferir("mesmo texto em duas cita a oficial", t.Context(), marcada)
}

// O teto do vigente segue o da spec 103: com ele cheio, o histórico ainda entra, e o bloco cabe no TetoInstitucional.
func TestBuscarInstitucional_HistoricoForaDoTetoDoVigente(t *testing.T) {
	b := novaBase(t)
	b.indexada(t, b.a, "CACO-Manual", tipoDocumento, manualDaEquipe(11))
	antes, err := b.s.BuscarInstitucional(t.Context(), b.a.TenantID, perguntaAmpla, 8)
	if err != nil {
		t.Fatal(err)
	}
	for n := range 5 {
		id := b.indexada(t, b.a, fmt.Sprintf("Antigo %d", n), tipoDocumento, fmt.Sprintf("Antigo %d. %s", n, strings.Repeat("Responsabilidades da equipe. ", 45)))
		b.marcar(t, id, situacaoHistorica, "")
	}
	embedadas := b.falso.chamadas.Load()
	r, err := b.s.BuscarInstitucional(t.Context(), b.a.TenantID, perguntaAmpla, 8)
	if n := b.falso.chamadas.Load() - embedadas; n != 1 {
		t.Errorf("embeddings = %d, quero só o da pergunta", n)
	}
	soma := 0
	for _, i := range r.Itens {
		soma += utf8.RuneCountInString(i.Conteudo)
	}
	if err != nil || len(r.Itens) != len(antes.Itens)+maxHistoricos || !slices.Equal(r.Itens[:len(antes.Itens)], antes.Itens) || soma > TetoInstitucional {
		t.Errorf("%d trechos, %d caracteres (%v), quero os %d vigentes de antes e mais %d", len(r.Itens), soma, err, len(antes.Itens), maxHistoricos)
	}
}
