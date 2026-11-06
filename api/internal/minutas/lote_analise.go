package minutas

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// Limites das colunas da análise em lote (spec 056, item 26), como no contrato.
const (
	maxColunasAnalise = 10
	maxNomeColuna     = 40
)

// pedirLoteAnalise grava o lote e uma Análise por contato, com os documentos prontos do processo dele, e agenda todas
// na mesma transação; a mesma chave devolve o lote que existe.
func (m *Modulo) pedirLoteAnalise(ctx context.Context, p PedidoLote) (Lote, error) {
	if err := m.conferirLoteAnalise(ctx, p); err != nil {
		return Lote{}, err
	}
	var lote db.CriarLoteRow
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		var err error
		q := db.New(tx)
		lote, err = q.CriarLote(ctx, db.CriarLoteParams{
			TenantID: p.TenantID, ModeloID: p.ModeloID, Titulo: p.Titulo, Instrucao: p.Instrucao, ContatoIds: p.ContatoIDs,
			ChaveIdempotencia: p.Chave, CriadoPor: p.CriadoPor, Tipo: TipoLoteAnalise, Colunas: p.Colunas,
		})
		if err != nil {
			return fmt.Errorf("criar lote: %w", err)
		}
		if !lote.Criado {
			return nil
		}
		for _, c := range p.ContatoIDs {
			if err := m.criarAnaliseDoLote(ctx, tx, p, lote.ID, c); err != nil {
				return err
			}
		}
		d := daLote(lote.ID, pgtype.UUID{})
		d["tipo"] = TipoLoteAnalise
		return publicar(ctx, tx, p.TenantID, EventoLotePedido, lote.ID.String(), d)
	})
	if err != nil {
		return Lote{}, err
	}
	if lote.Criado {
		slog.InfoContext(ctx, string(EventoLotePedido), "tenant_id", p.TenantID.String(), "lote_id", lote.ID.String(),
			"tipo", TipoLoteAnalise, "contatos", len(p.ContatoIDs), "colunas", len(p.Colunas))
	}
	return m.VerLote(ctx, p.TenantID, lote.ID)
}

// conferirLoteAnalise: contatos, colunas, instrução e planejamento fora do limite (422); contato ou modelo fora do
// tenant (404); modelo não pronto (409).
func (m *Modulo) conferirLoteAnalise(ctx context.Context, p PedidoLote) error {
	n := len(p.ContatoIDs)
	planejamentoOk := p.Planejamento == "" || p.Planejamento == PlanejamentoInstantanea
	if n < minContatosLote || n > maxContatosLote || !semRepetidos(p.ContatoIDs) || !planejamentoOk ||
		!colunasValidas(p.Colunas) || strings.TrimSpace(p.Instrucao) == "" || p.PlanilhaID.Valid {
		return ErrPedidoInvalido
	}
	if err := validarPedido(Pedido{Titulo: p.Titulo, Instrucao: p.Instrucao, Chave: p.Chave, ContatoID: p.ContatoIDs[0]}); err != nil {
		return err
	}
	nomes, err := contato.Nomes(ctx, m.pool, p.TenantID, p.ContatoIDs)
	if err != nil {
		return err
	}
	if len(nomes) != n {
		return ErrNaoEncontrada
	}
	return m.conferirModelo(ctx, p.TenantID, p.ModeloID, AderenciaRigoroso)
}

// colunasValidas: 1 a 10, cada uma com 1 a 40 caracteres sem espaço nas pontas, sem repetir (ignorando maiúscula).
func colunasValidas(colunas []string) bool {
	if len(colunas) < 1 || len(colunas) > maxColunasAnalise {
		return false
	}
	vistas := make(map[string]bool, len(colunas))
	for _, c := range colunas {
		n := utf8.RuneCountInString(c)
		chave := strings.ToLower(c)
		if c != strings.TrimSpace(c) || n < 1 || n > maxNomeColuna || vistas[chave] {
			return false
		}
		vistas[chave] = true
	}
	return true
}

// criarAnaliseDoLote grava a Análise do contato com os documentos prontos do processo (os mais novos, até o limite do
// pedido) e agenda a geração; sem documento pronto ela nasce assim e a geração falha com "sem documento lido".
func (m *Modulo) criarAnaliseDoLote(ctx context.Context, tx pgx.Tx, p PedidoLote, lote, contatoID pgtype.UUID) error {
	q := db.New(tx)
	docs, err := q.ListarDocumentosContato(ctx, db.ListarDocumentosContatoParams{TenantID: p.TenantID, ContatoID: contatoID})
	if err != nil {
		return fmt.Errorf("documentos do contato: %w", err)
	}
	ids := make([]pgtype.UUID, 0, maxDocumentos)
	for _, d := range docs {
		if d.Estado == arqPronto && len(ids) < maxDocumentos {
			ids = append(ids, d.ID)
		}
	}
	// A idempotência é a do lote; cada minuta dele leva uma chave própria só para a coluna única.
	chave := pgtype.UUID{Valid: true}
	_, _ = rand.Read(chave.Bytes[:]) // crypto/rand.Read nunca falha (documentado)
	o := opcoes{}.comPadroes()
	mi, err := q.CriarMinuta(ctx, db.CriarMinutaParams{
		TenantID: p.TenantID, ContatoID: contatoID, ModeloID: p.ModeloID, Titulo: p.Titulo, Instrucao: p.Instrucao,
		DocumentoIds: ids, ChaveIdempotencia: chave, CriadaPor: p.CriadoPor, LoteID: lote,
		Esforco: o.esforco, Tamanho: o.tamanho, Planejamento: o.planejamento, Modo: ModoAnalise, Aderencia: AderenciaRigoroso,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrDocumentoSumiu
	}
	if err != nil {
		return fmt.Errorf("criar análise do lote: %w", err)
	}
	return m.agendar(ctx, tx, p.TenantID, mi.ID)
}
