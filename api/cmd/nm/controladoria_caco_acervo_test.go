package main

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

// Spec 116, item 37: o arquivo da exportação do ClickUp mistura clientes. Procurado na pasta de outro, ele não mostra nem confirma a quem não é
// da direção o que está na tarefa do cliente travado; o que não cita tarefa dele continua vindo.
func TestBuscarAcervo_SemTarefaDeClienteTravado(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	tarefa := importadateste.TarefaImportada(t, pool, tenant, ana, "cu1teste")
	clienteDaTarefa(t, pool, tenant, tarefa, false)
	importadateste.Gravar(t, pool, `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, hash_conteudo, criada_por, texto)
		VALUES ($1, 'ClickUp · geral.md', 'documento', 'h1', $2, '[Tarefa cu1teste] laudo do travado'),
		       ($1, 'Modelo de laudo', 'documento', 'h2', $2, 'laudo em branco')`, tenant, ana)
	var outro pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Outro') RETURNING id`, tenant).Scan(&outro); err != nil {
		t.Fatal(err)
	}
	for papel, quer := range map[sessao.Papel][]string{sessao.Atendente: {"Modelo de laudo"}, sessao.Gestor: {"Modelo de laudo"},
		sessao.Admin: {"ClickUp · geral.md", "Modelo de laudo"}} {
		fs, _, err := portaControladoria{pool: pool}.BuscarAcervo(t.Context(), sessao.Identidade{TenantID: tenant, UsuarioID: ana, Papel: papel}, outro, "laudo")
		nomes := []string{}
		for _, f := range fs {
			nomes = append(nomes, f.Nome)
		}
		if slices.Sort(nomes); err != nil || !slices.Equal(nomes, quer) {
			t.Errorf("%s: %v (%v), quer %v", papel, nomes, err, quer)
		}
	}
}
