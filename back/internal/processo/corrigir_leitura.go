package processo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// TiposLeitura é a lista fechada do tipo da movimentação (spec 026, cenário 25).
var TiposLeitura = []string{"decisao", "despacho", "sentenca", "acordao", "audiencia_marcada", "intimacao", "juntada", "outro"}

// Correcao é o que a equipe escreve por cima da leitura do agente.
type Correcao struct {
	Tipo          string
	ResumoEquipe  string
	ResumoCliente string
	EditadaPor    pgtype.UUID
}

// CorrigirLeitura grava a leitura da equipe, que vence a do agente: nova leitura não a sobrescreve (cenário 29). Na
// mesma transação, fecha o aviso "a conferir" do processo quando não sobra outra e, se o cliente pode saber, põe o
// Aviso ao cliente na fila (o job é único por movimentação: se já estava na fila, não duplica).
func CorrigirLeitura(ctx context.Context, pool *pgxpool.Pool, fila *river.Client[pgx.Tx], tenantID, movimentacaoID pgtype.UUID, c Correcao) (Movimentacao, error) {
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		return corrigirNaTransacao(ctx, tx, fila, tenantID, movimentacaoID, c)
	})
	if err != nil {
		return Movimentacao{}, err
	}
	return VerMovimentacao(ctx, pool, tenantID, movimentacaoID)
}

func corrigirNaTransacao(ctx context.Context, tx pgx.Tx, fila *river.Client[pgx.Tx], tenantID, movimentacaoID pgtype.UUID, c Correcao) error {
	q := db.New(tx)
	l, err := q.CorrigirLeitura(ctx, db.CorrigirLeituraParams{
		Tipo: textoOuNulo(c.Tipo), ResumoEquipe: pgtype.Text{String: c.ResumoEquipe, Valid: true},
		ResumoCliente: pgtype.Text{String: c.ResumoCliente, Valid: true}, EditadaPor: c.EditadaPor,
		TenantID: tenantID, MovimentacaoID: movimentacaoID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrada
	}
	if err != nil {
		return fmt.Errorf("corrigir leitura: %w", err)
	}
	m, err := MovimentacaoParaLer(ctx, tx, tenantID, movimentacaoID)
	if err != nil {
		return err
	}
	resta, err := q.RestaAConferir(ctx, db.RestaAConferirParams{TenantID: tenantID, ProcessoID: m.ProcessoID})
	if err != nil {
		return fmt.Errorf("leituras a conferir: %w", err)
	}
	if !resta {
		if err := aviso.Resolver(ctx, tx, tenantID, aviso.MovimentacaoAConferir, m.ProcessoID); err != nil {
			return err
		}
	}
	if l.AvisadaEm.Valid || !m.ContatoID.Valid || !m.Ativo || m.Segredo {
		return nil
	}
	args := AvisarMovimentacaoArgs{TenantID: tenantID.String(), MovimentacaoID: movimentacaoID.String()}
	if _, err := fila.InsertTx(ctx, tx, args, nil); err != nil {
		return fmt.Errorf("enfileirar aviso ao cliente: %w", err)
	}
	return nil
}

func (c Correcao) valida() bool {
	return slices.Contains(TiposLeitura, c.Tipo) && utf8.RuneCountInString(c.ResumoEquipe) <= 2000 &&
		utf8.RuneCountInString(c.ResumoCliente) <= 1000
}

func corrigirLeituraHTTP(pool *pgxpool.Pool, fila *river.Client[pgx.Tx]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := movimentacaoDaRota(w, r, pool)
		if !ok {
			return
		}
		var c struct {
			Tipo          string `json:"tipo"`
			ResumoEquipe  string `json:"resumoEquipe"`
			ResumoCliente string `json:"resumoCliente"`
		}
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err, "Leitura inválida")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		correcao := Correcao{Tipo: c.Tipo, ResumoEquipe: c.ResumoEquipe, ResumoCliente: c.ResumoCliente, EditadaPor: quem.UsuarioID}
		if !correcao.valida() {
			sessao.Problema(w, http.StatusBadRequest, "Leitura inválida: confira o tipo e o tamanho dos resumos")
			return
		}
		m, err := CorrigirLeitura(r.Context(), pool, fila, quem.TenantID, id, correcao)
		if errors.Is(err, ErrNaoEncontrada) {
			sessao.Problema(w, http.StatusNotFound, "Movimentação não encontrada")
			return
		}
		if err != nil {
			falhar(w, r, "corrigir leitura", err)
			return
		}
		responder(w, m.paraJSON())
	}
}
