package main

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 107, item 2: os nomes vêm das cinco tabelas, sem acento e sem caixa, só do escritório de quem pergunta e só os que
// dividem palavra com o tema.
func TestNomesDoEscritorio(t *testing.T) {
	pool := testebanco.Pool(t)
	var tenant, outro pgtype.UUID
	for _, id := range []*pgtype.UUID{&tenant, &outro} {
		if err := pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Escritório 107') RETURNING id`).Scan(id); err != nil {
			t.Fatal(err)
		}
	}
	inserir := func(sql string, tenant pgtype.UUID, nome string) {
		t.Helper()
		if _, err := pool.Exec(t.Context(), sql, tenant, nome); err != nil {
			t.Fatal(err)
		}
	}
	const cliente = `INSERT INTO clientes (tenant_id, nome) VALUES ($1, $2)`
	inserir(cliente, tenant, "Conceição  Quixabeira")
	inserir(cliente, tenant, "Osvaldo Pires")
	inserir(cliente, outro, "Conceição Alheia")
	inserir(`INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', '5571900000107', $2)`, tenant, "BELTRANO (lead) 🌵")
	inserir(`INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash) VALUES ($1, uuidv7()::text || '@t.br', $2, 'atendente', 'x')`, tenant, "Sicrana Mota")

	const parte = `INSERT INTO processos (tenant_id, numero_cnj, parte_contraria) VALUES ($1, lpad((random() * 1e9)::bigint::text, 20, '0'), $2)`
	inserir(parte, tenant, "Fulgêncio Mourão e Varejo Azul Ltda")
	inserir(parte, tenant, "INSS")
	inserir(parte, tenant, "Instituto Nacional do Seguro Social")
	inserir(parte, outro, "Mourão Alheio")
	const candidato = `INSERT INTO candidatos (tenant_id, nome, whatsapp_e164, vaga) VALUES ($1, $2, '+5571900000107', 'Estágio')`
	inserir(candidato, tenant, "Genivaldo Tapuia")
	inserir(candidato, outro, "Tapuia Alheio")

	tema := "aposentadoria de conceicao quixabeira, beltrano e SICRANA contra mourao e tapuia no INSS seguro social"
	nomes, err := nomesDoEscritorio(pool)(t.Context(), tenant, minutas.PalavrasDoTema(tema))
	slices.Sort(nomes)
	if quer := []string{"BELTRANO (lead) 🌵", "Conceição  Quixabeira", "Fulgêncio Mourão", "Fulgêncio Mourão e Varejo Azul Ltda",
		"Genivaldo Tapuia", "Sicrana Mota", "Varejo Azul Ltda"}; err != nil || !slices.Equal(nomes, quer) {
		t.Fatalf("nomes = %q (%v), quer %q", nomes, err, quer)
	}
	if limpo, ok := minutas.TemaPublico("regras da aposentadoria de conceicao quixabeira", "", nomes); !ok || limpo != "regras da aposentadoria" {
		t.Errorf("tema = %q, %v", limpo, ok)
	}
}
