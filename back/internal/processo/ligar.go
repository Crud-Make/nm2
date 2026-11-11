package processo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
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
// tenant dão ErrNaoEncontrada. O aviso em tempo real, o fim do "Ligar a quem?" e o Aviso ao cliente das leituras que
// esperavam o cliente saem na mesma transação do UPDATE (spec 026, cenário 29a).
func LigarAoCliente(ctx context.Context, pool *pgxpool.Pool, fila *river.Client[pgx.Tx], tenantID, processoID, contatoID pgtype.UUID) (Ligado, error) {
	nomes, err := contato.Nomes(ctx, pool, tenantID, []pgtype.UUID{contatoID})
	if err != nil {
		return Ligado{}, err
	}
	nome, achou := nomes[contatoID]
	if !achou {
		return Ligado{}, ErrNaoEncontrada
	}
	var p db.LigarProcessoRow
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		p, err = ligarNaTransacao(ctx, tx, fila, tenantID, processoID, contatoID)
		return err
	})
	if err != nil {
		return Ligado{}, err
	}
	return Ligado{ID: p.ID, NumeroCNJ: p.NumeroCnj, Cliente: Cliente{ID: contatoID, Nome: nome}}, nil
}

func ligarNaTransacao(ctx context.Context, tx pgx.Tx, fila *river.Client[pgx.Tx], tenantID, processoID, contatoID pgtype.UUID) (db.LigarProcessoRow, error) {
	q := db.New(tx)
	p, err := q.LigarProcesso(ctx, db.LigarProcessoParams{TenantID: tenantID, ID: processoID, ContatoID: contatoID})
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNaoEncontrada
	}
	if err != nil {
		return p, fmt.Errorf("ligar processo: %w", err)
	}
	if err := q.AvisarProcessoLigado(ctx, db.AvisarProcessoLigadoParams{TenantID: tenantID, ProcessoID: processoID}); err != nil {
		return p, fmt.Errorf("avisar %s: %w", AvisoProcessoLigado, err)
	}
	if err := aviso.Resolver(ctx, tx, tenantID, aviso.LigarProcesso, processoID); err != nil {
		return p, err
	}
	if p.Mudou { // ligar de novo ao mesmo cliente não é fato novo
		if err := publicarLigado(ctx, tx, tenantID, processoID, contatoID); err != nil {
			return p, err
		}
	}
	if p.Situacao != "ativo" || p.SegredoJustica {
		return p, nil
	}
	return p, avisarPendentes(ctx, tx, fila, tenantID, processoID)
}

// avisarPendentes enfileira o Aviso ao cliente das leituras lidas que esperavam o cliente: um job por dia para as
// comuns, porque o Aviso junta as do mesmo dia (cenário 34), e um por sentença ou acórdão, que o Aviso passa ao
// advogado sem mandar nada ao cliente (cenário 32).
func avisarPendentes(ctx context.Context, tx pgx.Tx, fila *river.Client[pgx.Tx], tenantID, processoID pgtype.UUID) error {
	ls, err := db.New(tx).LeiturasParaAvisar(ctx, db.LeiturasParaAvisarParams{TenantID: tenantID, ProcessoID: processoID})
	if err != nil {
		return fmt.Errorf("leituras para avisar: %w", err)
	}
	var dias []time.Time
	for _, l := range ls {
		if d := l.DataMovimento.Time; !slices.Contains(tiposDeMerito, l.Tipo.String) {
			if slices.ContainsFunc(dias, d.Equal) {
				continue
			}
			dias = append(dias, d)
		}
		args := AvisarMovimentacaoArgs{TenantID: tenantID.String(), MovimentacaoID: l.MovimentacaoID.String()}
		if _, err := fila.InsertTx(ctx, tx, args, nil); err != nil {
			return fmt.Errorf("enfileirar aviso ao cliente: %w", err)
		}
	}
	return nil
}

func ligarHTTP(pool *pgxpool.Pool, fila *river.Client[pgx.Tx]) http.HandlerFunc {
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
		if err := lerCorpo(r, &corpo); err != nil {
			recusarCorpo(w, err, "contato invalido")
			return
		}
		if contatoID.Scan(corpo.ContatoID) != nil {
			sessao.Problema(w, http.StatusBadRequest, "contato invalido")
			return
		}
		l, err := LigarAoCliente(r.Context(), pool, fila, tenant, id, contatoID)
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
