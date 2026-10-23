package processo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// AvisoProcessoLigado avisa as outras telas do escritório que um processo ganhou (ou trocou de) cliente.
const AvisoProcessoLigado = "processo.ligado.v1"

// corpoMaxLigar é o corpo-max do contrato.
const corpoMaxLigar = 1024

// Ligado é o processo já ligado ao cliente.
type Ligado struct {
	ID        pgtype.UUID
	NumeroCNJ string
	Cliente   Cliente
}

// LigarAoCliente liga o processo inteiro ao contato; ligar de novo troca o cliente. Processo ou contato de outro
// tenant dão ErrNaoEncontrada. O aviso sai na mesma transação do UPDATE.
func LigarAoCliente(ctx context.Context, pool *pgxpool.Pool, tenantID, processoID, contatoID pgtype.UUID) (Ligado, error) {
	nomes, err := contato.Nomes(ctx, pool, tenantID, []pgtype.UUID{contatoID})
	if err != nil {
		return Ligado{}, err
	}
	nome, achou := nomes[contatoID]
	if !achou {
		return Ligado{}, ErrNaoEncontrada
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Ligado{}, fmt.Errorf("abrir transação: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // depois do commit não faz nada
	q := db.New(tx)
	p, err := q.LigarProcesso(ctx, db.LigarProcessoParams{TenantID: tenantID, ID: processoID, ContatoID: contatoID})
	if errors.Is(err, pgx.ErrNoRows) {
		return Ligado{}, ErrNaoEncontrada
	}
	if err != nil {
		return Ligado{}, fmt.Errorf("ligar processo: %w", err)
	}
	if err := q.AvisarProcessoLigado(ctx, db.AvisarProcessoLigadoParams{TenantID: tenantID, ProcessoID: processoID}); err != nil {
		return Ligado{}, fmt.Errorf("avisar %s: %w", AvisoProcessoLigado, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Ligado{}, fmt.Errorf("gravar ligação: %w", err)
	}
	return Ligado{ID: p.ID, NumeroCNJ: p.NumeroCnj, Cliente: Cliente{ID: contatoID, Nome: nome}}, nil
}

func ligarHTTP(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDaRota(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		if existe, err := db.New(pool).ProcessoExiste(r.Context(), db.ProcessoExisteParams{TenantID: tenant, ID: id}); err != nil {
			falhar(w, r, "conferir processo", err)
			return
		} else if !existe { // 404 antes de ler o corpo, como nas rotas da caixa
			sessao.Problema(w, http.StatusNotFound, "processo ou contato nao encontrado")
			return
		}
		var corpo struct {
			ContatoID string `json:"contatoId"`
		}
		var contatoID pgtype.UUID
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxLigar)).Decode(&corpo)
		if err != nil || contatoID.Scan(corpo.ContatoID) != nil {
			sessao.Problema(w, http.StatusBadRequest, "contato invalido")
			return
		}
		l, err := LigarAoCliente(r.Context(), pool, tenant, id, contatoID)
		if errors.Is(err, ErrNaoEncontrada) {
			sessao.Problema(w, http.StatusNotFound, "processo ou contato nao encontrado")
			return
		}
		if err != nil {
			falhar(w, r, "ligar processo", err)
			return
		}
		responder(w, map[string]any{
			"id": l.ID.String(), "numeroCnj": l.NumeroCNJ,
			"cliente": clienteJSON{ID: l.Cliente.ID.String(), Nome: l.Cliente.Nome},
		})
	}
}
