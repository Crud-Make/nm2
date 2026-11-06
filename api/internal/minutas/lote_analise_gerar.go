package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// motivoSemDocumento é a Análise de lote de um contato sem documento pronto no processo (spec 056, item 26).
const motivoSemDocumento motivoFalha = "Sem documento lido: o processo deste contato não tem documento pronto para analisar."

// colunasDoLote devolve as colunas da Análise de um lote de análise (nil fora dele); sem documento a geração falha.
func (m *Modulo) colunasDoLote(ctx context.Context, mi db.Minuta) ([]string, error) {
	if mi.Modo != ModoAnalise || !mi.LoteID.Valid {
		return nil, nil
	}
	l, err := db.New(m.pool).AcharLote(ctx, db.AcharLoteParams{TenantID: mi.TenantID, ID: mi.LoteID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && l.Tipo != TipoLoteAnalise) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("achar lote da análise: %w", err)
	}
	if len(mi.DocumentoIds) == 0 {
		return nil, motivoSemDocumento
	}
	return l.Colunas, nil
}

// perguntasTarjadas passa as colunas pela tarja, como o resto do pedido: o nome da coluna também sai do servidor.
func perguntasTarjadas(anon *anonimizador, colunas []string) []string {
	out := make([]string, len(colunas))
	for i, c := range colunas {
		out[i] = anon.tarjar(c)
	}
	return out
}

// colunasDaResposta tira o bloco das colunas do texto da Análise de lote e devolve as respostas em JSON; fora do
// lote de análise, o texto como veio e nil.
func colunasDaResposta(c contextoGeracao, texto string) (string, []byte, error) {
	if len(c.colunas) == 0 {
		return texto, nil, nil
	}
	resto, valores := separarColunas(texto, c.colunas, c.perguntas, c.anon.devolver)
	b, err := json.Marshal(valores)
	if err != nil {
		return "", nil, fmt.Errorf("codificar colunas: %w", err)
	}
	return resto, b, nil
}

// gravarValores grava as respostas das colunas antes de a minuta sair de gerando; falso = já saiu (descartada).
func gravarValores(ctx context.Context, q *db.Queries, tenant, minutaID pgtype.UUID, valores []byte) (bool, error) {
	if valores == nil {
		return true, nil
	}
	n, err := q.GravarValoresColunas(ctx, db.GravarValoresColunasParams{ValoresColunas: valores, TenantID: tenant, ID: minutaID})
	if err != nil {
		return false, fmt.Errorf("gravar colunas da análise: %w", err)
	}
	return n > 0, nil
}
