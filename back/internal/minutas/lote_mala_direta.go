package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// linhaErro é a linha da mala direta que não gera documento (coluna vazia ou campo partido, cenário 36).
const linhaErro = "erro"

// Erros da mala direta.
var (
	errLinhaComErro   = errors.New("minutas: a linha da mala direta está com erro")
	errModeloSemCampo = errors.New("minutas: o modelo não tem campo {{coluna}}")
)

// CamposFaltando é o 422 do modelo com campo que não é coluna da planilha: nada é gerado.
type CamposFaltando []string

func (c CamposFaltando) Error() string {
	return "minutas: campos fora da planilha: " + strings.Join(c, ", ")
}

// PedidoMalaDireta é o lote de um documento por linha da planilha: sem contato, sem IA e sem custo (spec 056, item 27).
type PedidoMalaDireta struct {
	TenantID, CriadoPor    pgtype.UUID
	ModeloID, PlanilhaID   pgtype.UUID
	Chave                  pgtype.UUID
	Titulo                 string
	ContatoIDs, ComColunas bool // vieram no corpo: na mala direta é 422
}

// PedirLoteMalaDireta acha os {{campo}} do modelo, calcula as linhas e grava o lote já concluido; a mesma chave devolve
// o lote que existe.
func (m *Modulo) PedirLoteMalaDireta(ctx context.Context, p PedidoMalaDireta) (Lote, error) {
	n := utf8.RuneCountInString(p.Titulo)
	if p.ContatoIDs || p.ComColunas || n < 1 || n > maxTitulo || !p.Chave.Valid || !p.ModeloID.Valid || !p.PlanilhaID.Valid {
		return Lote{}, ErrPedidoInvalido
	}
	pl, linhas, err := m.planejarMala(ctx, p)
	if err != nil {
		return Lote{}, err
	}
	codificadas, err := json.Marshal(linhas)
	if err != nil {
		return Lote{}, fmt.Errorf("codificar linhas da mala direta: %w", err)
	}
	var lote db.CriarLoteRow
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		lote, err = db.New(tx).CriarLote(ctx, db.CriarLoteParams{
			TenantID: p.TenantID, Tipo: TipoLoteMalaDireta, ModeloID: p.ModeloID, Titulo: p.Titulo, ContatoIds: []pgtype.UUID{},
			Colunas: pl.Colunas, PlanilhaID: p.PlanilhaID, Linhas: codificadas, ChaveIdempotencia: p.Chave, CriadoPor: p.CriadoPor,
		})
		if err != nil {
			return fmt.Errorf("criar lote de mala direta: %w", err)
		}
		if !lote.Criado {
			return nil
		}
		dados := daLote(lote.ID, pgtype.UUID{})
		dados["tipo"] = TipoLoteMalaDireta
		return publicar(ctx, tx, p.TenantID, EventoLotePedido, lote.ID.String(), dados)
	})
	if err != nil {
		return Lote{}, err
	}
	if lote.Criado {
		slog.InfoContext(ctx, string(EventoLotePedido), "tenant_id", p.TenantID.String(), "lote_id", lote.ID.String(),
			"tipo", TipoLoteMalaDireta, "linhas", len(linhas), "com_erro", contarErros(linhas))
	}
	return m.VerLote(ctx, Quem{TenantID: p.TenantID, UsuarioID: p.CriadoPor}, lote.ID)
}

// planejarMala confere o modelo (.docx do tenant) e a planilha (do próprio usuário) e calcula as linhas.
func (m *Modulo) planejarMala(ctx context.Context, p PedidoMalaDireta) (planilhaLida, []LinhaLote, error) {
	if err := m.conferirModelo(ctx, p.TenantID, p.ModeloID, AderenciaMolde); err != nil {
		return planilhaLida{}, nil, err
	}
	pl, err := m.planilhaDoUsuario(ctx, p.TenantID, p.CriadoPor, p.PlanilhaID)
	if err != nil {
		return planilhaLida{}, nil, err
	}
	arquivo, err := m.docxDoModelo(ctx, p.TenantID, p.ModeloID)
	if err != nil {
		return planilhaLida{}, nil, err
	}
	_, _, ps, err := abrirMolde(arquivo)
	if err != nil {
		return planilhaLida{}, nil, err
	}
	cs := camposDoModelo(ps)
	if len(cs) == 0 {
		return planilhaLida{}, nil, errModeloSemCampo
	}
	if fora := camposFaltando(cs, pl.Colunas); len(fora) > 0 {
		return planilhaLida{}, nil, CamposFaltando(fora)
	}
	return pl, linhasMala(cs, pl), nil
}

// planilhaDoUsuario lê a planilha guardada; a de outro usuário ou de outro tenant é ErrNaoEncontrada.
func (m *Modulo) planilhaDoUsuario(ctx context.Context, tenant, usuario, id pgtype.UUID) (planilhaLida, error) {
	arq, err := db.New(m.pool).AcharPlanilha(ctx, db.AcharPlanilhaParams{TenantID: tenant, ID: id, CriadoPor: usuario})
	if errors.Is(err, pgx.ErrNoRows) {
		return planilhaLida{}, ErrNaoEncontrada
	}
	if err != nil {
		return planilhaLida{}, fmt.Errorf("achar planilha: %w", err)
	}
	var pl planilhaLida
	if err := json.Unmarshal(arq.Planilha, &pl); err != nil {
		return planilhaLida{}, fmt.Errorf("ler planilha guardada: %w", err)
	}
	return pl, nil
}

func contarErros(linhas []LinhaLote) int {
	n := 0
	for _, l := range linhas {
		if l.Estado == linhaErro {
			n++
		}
	}
	return n
}
