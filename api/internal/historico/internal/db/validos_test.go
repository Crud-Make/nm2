package db

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// visiveis devolve, para cada caminho de consulta (contar, agrupar, listar, valores dos filtros), quantos registros
// a pessoa vê com estes clientes e espaços válidos.
func visiveis(t *testing.T, q *Queries, tenant, foto pgtype.UUID, admin bool, clientes, espacos []pgtype.UUID) [4]int {
	t.Helper()
	ctx := t.Context()
	var n [4]int
	n[0] = int(contar(t, q, ContarRegistrosHistoricosParams{TenantID: tenant, FotografiaID: foto, EhAdmin: admin,
		ClientesValidos: clientes, EspacosVisiveis: espacos}))
	grupos, err := q.AgruparRegistrosHistoricos(ctx, AgruparRegistrosHistoricosParams{TenantID: tenant,
		FotografiaID: foto, EhAdmin: admin, Dimensao: "espaco", ClientesValidos: clientes, EspacosVisiveis: espacos})
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range grupos {
		n[1] += int(g.Total)
	}
	lista, err := q.ListarRegistrosHistoricos(ctx, ListarRegistrosHistoricosParams{TenantID: tenant,
		FotografiaID: foto, EhAdmin: admin, Ordenar: "linha", Limite: 10, ClientesValidos: clientes,
		EspacosVisiveis: espacos})
	if err != nil {
		t.Fatal(err)
	}
	n[2] = len(lista)
	valores, err := q.ValoresDosFiltrosHistoricos(ctx, ValoresDosFiltrosHistoricosParams{TenantID: tenant,
		FotografiaID: foto, EhAdmin: admin, ClientesValidos: clientes, EspacosVisiveis: espacos})
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range valores {
		n[3] += int(v.Total)
	}
	return n
}

// novoUsuario grava um admin do escritório: o evento de permissão da 0237 exige o autor, e validada_por tem FK.
func novoUsuario(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'Pessoa', 'admin', 'h') RETURNING id`, tenant).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func novoUUID(t *testing.T, pool *pgxpool.Pool) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), "SELECT uuidv7()").Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// Spec 094, Fase 2, item 1: cliente identificado fora de clientes_validos (excluído, inexistente ou de outro
// escritório) e espaço fora de espacos_visiveis restringem em todos os caminhos; nil não libera nada; admin vê tudo.
func TestConsultaHistorica_ClienteEEspacoValidos(t *testing.T) {
	pool := testebanco.Pool(t)
	q := New(pool)
	tenant, foto := fotografiaDeTeste(t, pool, novoSha(t, pool))
	cliente, espaco, outro := novoUUID(t, pool), novoUUID(t, pool), novoUUID(t, pool)
	if n, err := q.ValidarPermissoesEmLote(t.Context(), ValidarPermissoesEmLoteParams{TenantID: tenant,
		FotografiaID: foto, Ids: []string{"abc", "def"}, MexeEspaco: true, EspacoEstado: "identificada",
		EspacoID: espaco, MexeArea: true, AreaEstado: "liberada_admin", Areas: []string{}, MexeCliente: true,
		ClienteEstado: "identificada", ClienteID: cliente, MexeDirecao: true, DirecaoEstado: "liberada_admin",
		UsuarioID: novoUsuario(t, pool, tenant), Versao: 1}); err != nil || n != 2 {
		t.Fatalf("validar: %d (%v)", n, err)
	}
	um := func(id pgtype.UUID) []pgtype.UUID { return []pgtype.UUID{id} }
	casos := []struct {
		nome              string
		admin             bool
		clientes, espacos []pgtype.UUID
		quer              int
	}{
		{"tudo válido", false, um(cliente), um(espaco), 2},
		{"clientes_validos nil", false, nil, um(espaco), 0},
		{"cliente excluído (fora da lista)", false, um(outro), um(espaco), 0},
		{"espacos_visiveis nil", false, um(cliente), nil, 0},
		{"espaço fora dos visíveis", false, um(cliente), um(outro), 0},
		{"admin sem listas", true, nil, nil, 2},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			// valores dos filtros: um candidato (espaco) por registro, então o total também é 2 ou 0.
			n := visiveis(t, q, tenant, foto, c.admin, c.clientes, c.espacos)
			if n != [4]int{c.quer, c.quer, c.quer, c.quer} {
				t.Fatalf("contar, agrupar, listar, valores = %v; queria %d em todos", n, c.quer)
			}
		})
	}
}
