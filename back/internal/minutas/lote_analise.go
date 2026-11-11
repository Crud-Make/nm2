package minutas

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// Limites das colunas da análise em lote (spec 056, item 26), como no contrato.
const (
	maxColunasAnalise = 10
	maxNomeColuna     = 40
)

// pedirLoteAnalise grava o lote e uma Análise por contato (com os documentos prontos do processo dele; sem documento
// ela nasce falhou "sem documento lido") e agenda as que geram, na mesma transação; a mesma chave devolve o lote.
func (m *Modulo) pedirLoteAnalise(ctx context.Context, p PedidoLote) (Lote, error) {
	if err := m.conferirLoteAnalise(ctx, p); err != nil {
		return Lote{}, err
	}
	var lote db.CriarLoteRow
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		var err error
		q := db.New(tx)
		lote, err = q.CriarLote(ctx, db.CriarLoteParams{
			TenantID: p.TenantID, Tipo: TipoLoteAnalise, Titulo: p.Titulo, Instrucao: p.Instrucao, ContatoIds: p.ContatoIDs,
			Colunas: p.Colunas, ChaveIdempotencia: p.Chave, CriadoPor: p.CriadoPor,
		})
		if err != nil {
			return fmt.Errorf("criar lote: %w", err)
		}
		if !lote.Criado {
			return nil
		}
		if err := m.criarAnalisesDoLote(ctx, tx, p.TenantID, lote.ID); err != nil {
			return err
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
	return m.VerLote(ctx, Quem{TenantID: p.TenantID, UsuarioID: p.CriadoPor}, lote.ID)
}

// conferirLoteAnalise: contatos, colunas, instrução, planejamento, modelo ou planilha fora do pedido (422); contato
// fora do tenant (404).
func (m *Modulo) conferirLoteAnalise(ctx context.Context, p PedidoLote) error {
	n := len(p.ContatoIDs)
	planejamentoOk := p.Planejamento == "" || p.Planejamento == PlanejamentoInstantanea
	if n < minContatosLote || n > maxContatosLote || !semRepetidos(p.ContatoIDs) || !planejamentoOk ||
		!colunasValidas(p.Colunas) || strings.TrimSpace(p.Instrucao) == "" || p.PlanilhaID.Valid || p.ModeloID.Valid {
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
	return nil
}

// colunasValidas: 1 a 10, cada uma com 1 a 40 caracteres sem espaço nas pontas nem caractere de controle, sem repetir
// (ignorando maiúscula).
func colunasValidas(colunas []string) bool {
	if len(colunas) < 1 || len(colunas) > maxColunasAnalise {
		return false
	}
	vistas := make(map[string]bool, len(colunas))
	for _, c := range colunas {
		n := utf8.RuneCountInString(c)
		chave := strings.ToLower(c)
		if c != strings.TrimSpace(c) || n < 1 || n > maxNomeColuna || vistas[chave] || strings.ContainsFunc(c, unicode.IsControl) {
			return false
		}
		vistas[chave] = true
	}
	return true
}

// criarAnalisesDoLote cria as Análises num INSERT, agenda as que geram e fecha o lote se todas nasceram falhas.
func (m *Modulo) criarAnalisesDoLote(ctx context.Context, tx pgx.Tx, tenant, lote pgtype.UUID) error {
	q := db.New(tx)
	criadas, err := q.CriarMinutasAnaliseLote(ctx, db.CriarMinutasAnaliseLoteParams{TenantID: tenant, LoteID: lote})
	if err != nil {
		return fmt.Errorf("criar análises do lote: %w", err)
	}
	for _, c := range criadas {
		if c.Estado != EstadoGerando {
			continue
		}
		if err := m.agendar(ctx, tx, tenant, c.ID); err != nil {
			return err
		}
	}
	return fecharLote(ctx, q, tenant, lote)
}
