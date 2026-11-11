package processo

import (
	"errors"
	"math/big"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// Spec 026, cenário 29a: o processo sem cliente guarda o aviso; ligar depois põe o Aviso ao cliente na fila.

func lerComo(t *testing.T, pool *pgxpool.Pool, tenant, mov pgtype.UUID, situacao, tipo string) {
	t.Helper()
	_, err := db.New(pool).GravarLeitura(t.Context(), db.GravarLeituraParams{
		TenantID: tenant, MovimentacaoID: mov, Situacao: situacao, Tipo: textoDaLeitura(tipo),
		ResumoEquipe: texto("resumo"), ResumoCliente: texto("resumo"), Modelo: texto("modelo-teste"),
		CustoCentavos: pgtype.Numeric{Int: big.NewInt(0), Valid: true},
	})
	if err != nil {
		t.Fatal(err)
	}
}

// jobsDoAviso devolve as movimentações dos jobs movimentacao.avisar do tenant.
func jobsDoAviso(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) []string {
	t.Helper()
	linhas, err := pool.Query(t.Context(), `SELECT args->>'movimentacao_id' FROM river_job
		WHERE kind = 'movimentacao.avisar' AND args->>'tenant_id' = $1 ORDER BY id`, tenant.String())
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	var movs []string
	for linhas.Next() {
		var m string
		if err := linhas.Scan(&m); err != nil {
			t.Fatal(err)
		}
		movs = append(movs, m)
	}
	if err := linhas.Err(); err != nil {
		t.Fatal(err)
	}
	return movs
}

func TestLigarAoCliente_EnfileiraOAvisoQueEsperavaOCliente(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorioDeTeste(t, pool)
	dia1a := e.lancar(t, pool, dia(2026, 10, 1), "Despacho")
	lerComo(t, pool, e.tenant, dia1a, LeituraLida, "despacho")
	lerComo(t, pool, e.tenant, e.lancar(t, pool, dia(2026, 10, 1), "Juntada"), LeituraLida, "juntada")
	acordao := e.lancar(t, pool, dia(2026, 10, 1), "Acórdão")
	lerComo(t, pool, e.tenant, acordao, LeituraLida, "acordao")
	sentenca := e.lancar(t, pool, dia(2026, 10, 2), "Sentença")
	lerComo(t, pool, e.tenant, sentenca, LeituraLida, "sentenca")
	lerComo(t, pool, e.tenant, e.lancar(t, pool, dia(2026, 10, 3), "Ilegível"), LeituraAConferir, "")
	err := aviso.Abrir(t.Context(), pool, aviso.Novo{
		TenantID: e.tenant, Tipo: aviso.LigarProcesso, Gravidade: aviso.Atencao, RefTipo: "processo", RefID: e.processo,
		Titulo: "Ligar o processo a quem?", Corpo: "Candidatos: Maria, Mário.",
	})
	if err != nil {
		t.Fatal(err)
	}

	fila := filaDeTeste(t, pool)
	cliente := contatoDeTeste(t, pool, e.tenant, "Maria")
	if _, err := LigarAoCliente(t.Context(), pool, fila, e.tenant, e.processo, cliente); err != nil {
		t.Fatal(err)
	}
	// O Aviso junta as comuns do dia; cada mérito vai ao advogado pelo seu job; a "a conferir" fica fora.
	quero := []string{dia1a.String(), acordao.String(), sentenca.String()}
	if movs := jobsDoAviso(t, pool, e.tenant); !slices.Equal(movs, quero) {
		t.Errorf("jobs do aviso = %v; quero %v", movs, quero)
	}
	var abertos int
	err = pool.QueryRow(t.Context(), `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = $2 AND status = 'aberto'`,
		e.tenant, string(aviso.LigarProcesso)).Scan(&abertos)
	if err != nil || abertos != 0 {
		t.Errorf("avisos \"Ligar a quem?\" abertos = %d (%v); ligar devia resolver", abertos, err)
	}

	if _, err := LigarAoCliente(t.Context(), pool, fila, e.tenant, e.processo, contatoDeTeste(t, pool, e.tenant, "Mário")); err != nil {
		t.Fatal(err)
	}
	if movs := jobsDoAviso(t, pool, e.tenant); len(movs) != len(quero) {
		t.Errorf("depois de trocar o cliente, jobs do aviso = %v; quero o mesmo, sem duplicar", movs)
	}
	if _, err := LigarAoCliente(t.Context(), pool, fila, e.tenant, e.processo, cliente); err != nil {
		t.Fatal(err)
	}
	if _, err := LigarAoCliente(t.Context(), pool, fila, e.tenant, e.processo, cliente); err != nil {
		t.Fatal(err) // o mesmo cliente de novo: nada muda
	}
	if n := testebanco.Eventos(t, pool, e.tenant, AvisoProcessoLigado); n != 3 {
		t.Errorf("%s no barramento = %d, quero 3 (ligar, trocar, voltar; repetir não publica)", AvisoProcessoLigado, n)
	}
}

func TestLigarAoCliente_SegredoEOutroEscritorioNaoEnfileiram(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorioDeTeste(t, pool), novoEscritorioDeTeste(t, pool)
	if _, err := pool.Exec(t.Context(), `UPDATE processos SET segredo_justica = true WHERE id = $1`, a.processo); err != nil {
		t.Fatal(err)
	}
	lerComo(t, pool, a.tenant, a.lancar(t, pool, dia(2026, 10, 1), "Despacho"), LeituraLida, "despacho")
	fila := filaDeTeste(t, pool)

	if _, err := LigarAoCliente(t.Context(), pool, fila, a.tenant, a.processo, contatoDeTeste(t, pool, a.tenant, "Maria")); err != nil {
		t.Fatal(err)
	}
	if movs := jobsDoAviso(t, pool, a.tenant); len(movs) != 0 {
		t.Errorf("processo em segredo de justiça enfileirou aviso ao cliente: %v", movs)
	}
	_, err := LigarAoCliente(t.Context(), pool, fila, b.tenant, a.processo, contatoDeTeste(t, pool, b.tenant, "João"))
	if !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("B ligou o processo de A: %v", err)
	}
}
