package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// Limites do pedido, como no contrato.
const (
	maxTitulo     = 160
	maxInstrucao  = 4000
	maxDocumentos = 20
)

// ErrDocumentoSumiu é o documento escolhido apagado enquanto o pedido chegava: vira 422.
var ErrDocumentoSumiu = errors.New("minutas: documento não existe mais")

// ErrPedidoInvalido é o título, a instrução ou a lista de documentos fora do contrato: vira 422.
var ErrPedidoInvalido = errors.New("minutas: pedido inválido")

// DocumentoNaoPronto é o documento escolhido que ainda extrai, ficou ilegível ou é grande demais: vira 409.
type DocumentoNaoPronto struct {
	ID     pgtype.UUID
	Estado string
}

func (e DocumentoNaoPronto) Error() string {
	return fmt.Sprintf("documento %s em %s", e.ID.String(), e.Estado)
}

// Pedido é o que o advogado (ou o agente, com CriadaPor inválido) pede.
type Pedido struct {
	TenantID     pgtype.UUID
	ContatoID    pgtype.UUID
	ModeloID     pgtype.UUID
	Titulo       string
	Instrucao    string
	DocumentoIDs []pgtype.UUID
	Chave        pgtype.UUID
	CriadaPor    pgtype.UUID
	Sigilosa     bool // a query também a liga sozinha quando algum documento é sigiloso
	Esforco      string
	Tamanho      string
	Planejamento string
}

// Pedir grava a minuta em gerando e agenda o job na mesma transação; a mesma chave devolve a minuta que já existe.
func (m *Modulo) Pedir(ctx context.Context, p Pedido) (Minuta, error) {
	o := opcoes{esforco: p.Esforco, tamanho: p.Tamanho, planejamento: p.Planejamento}.comPadroes()
	if err := validarPedido(p); err != nil || !o.validas() {
		return Minuta{}, ErrPedidoInvalido
	}
	nome, err := m.conferirPedido(ctx, p)
	if err != nil {
		return Minuta{}, err
	}
	var criada db.CriarMinutaRow
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		criada, err = db.New(tx).CriarMinuta(ctx, db.CriarMinutaParams{
			TenantID: p.TenantID, ContatoID: p.ContatoID, ModeloID: p.ModeloID, Titulo: p.Titulo, Instrucao: p.Instrucao,
			DocumentoIds: p.DocumentoIDs, ChaveIdempotencia: p.Chave, CriadaPor: p.CriadaPor, Sigilosa: p.Sigilosa,
			Esforco: o.esforco, Tamanho: o.tamanho, Planejamento: o.planejamento,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrDocumentoSumiu
		}
		if err != nil {
			return fmt.Errorf("criar minuta: %w", err)
		}
		if !criada.Criada {
			return nil
		}
		if err := m.agendar(ctx, tx, p.TenantID, criada.ID); err != nil {
			return err
		}
		return publicar(ctx, tx, p.TenantID, EventoPedida, criada.ID.String(), daMinuta(criada.ID, p.ContatoID))
	})
	if err != nil {
		return Minuta{}, err
	}
	if criada.Criada {
		slog.InfoContext(ctx, string(EventoPedida), "tenant_id", p.TenantID.String(), "minuta_id", criada.ID.String(),
			"documentos", len(p.DocumentoIDs), "com_modelo", p.ModeloID.Valid, "pelo_agente", !p.CriadaPor.Valid)
	}
	saida := deDB(daCriada(criada))
	saida.ContatoNome = nome
	return saida, nil
}

// daCriada tira o campo Criada da linha do INSERT, que fora isso é a minuta inteira.
func daCriada(r db.CriarMinutaRow) db.Minuta {
	return db.Minuta{
		ID: r.ID, TenantID: r.TenantID, ContatoID: r.ContatoID, ModeloID: r.ModeloID, Titulo: r.Titulo,
		Instrucao: r.Instrucao, DocumentoIds: r.DocumentoIds, Estado: r.Estado, MotivoFalha: r.MotivoFalha,
		ChaveIdempotencia: r.ChaveIdempotencia, VersaoAtual: r.VersaoAtual, TokensEntrada: r.TokensEntrada,
		TokensSaida: r.TokensSaida, CustoCentavos: r.CustoCentavos, CriadaPor: r.CriadaPor, CriadaEm: r.CriadaEm,
		AtualizadaEm: r.AtualizadaEm, Sigilosa: r.Sigilosa, Esforco: r.Esforco, Tamanho: r.Tamanho, Planejamento: r.Planejamento,
		Roteiro: r.Roteiro, RoteiroVersao: r.RoteiroVersao, RoteiroAprovadoEm: r.RoteiroAprovadoEm,
	}
}

func validarPedido(p Pedido) error {
	n := utf8.RuneCountInString(p.Titulo)
	if n < 1 || n > maxTitulo || utf8.RuneCountInString(p.Instrucao) > maxInstrucao || len(p.DocumentoIDs) > maxDocumentos {
		return ErrPedidoInvalido
	}
	if !p.Chave.Valid || !p.ContatoID.Valid {
		return ErrPedidoInvalido
	}
	return nil
}
