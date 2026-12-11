package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// Estados da pesquisa profunda (spec 066-E), como no contrato.
const (
	PesquisaPlanejando  = "planejando"
	PesquisaPesquisando = "pesquisando"
	PesquisaEscrevendo  = "escrevendo"
	PesquisaConcluida   = "concluida"
	PesquisaFalhou      = "falhou"
)

// Limites da pergunta e do relatório, como no contrato e na migration 0189.
const (
	minPergunta  = 3
	maxPergunta  = 2000
	maxRelatorio = 60000
)

// Tipos de fonte da pesquisa profunda.
const (
	FonteLegislacao = "legislacao"
	FonteBase       = "base"
	FonteWebTipo    = "web"
)

var (
	// ErrPesquisaNaoEncontrada é a pesquisa anexada que não é de quem pede: vira 404.
	ErrPesquisaNaoEncontrada = errors.New("minutas: pesquisa profunda não encontrada")
	// ErrPesquisaNaoConcluida é a pesquisa anexada ainda em andamento ou que falhou: vira 409.
	ErrPesquisaNaoConcluida = errors.New("minutas: pesquisa profunda não concluída")
)

// FontePesquisa é o schema FontePesquisa do contrato: o que a pesquisa leu e o relatório pode citar pelo número.
type FontePesquisa struct {
	Numero int    `json:"numero"`
	Tipo   string `json:"tipo"`
	Titulo string `json:"titulo"`
	URL    string `json:"url,omitempty"`
	Trecho string `json:"trecho,omitempty"`
}

// PesquisaProfunda é o schema PesquisaProfunda do contrato.
type PesquisaProfunda struct {
	ID              string          `json:"id"`
	Pergunta        string          `json:"pergunta"`
	Sigilosa        bool            `json:"sigilosa"`
	Estado          string          `json:"estado"`
	Plano           []string        `json:"plano"`
	PassosFeitos    int32           `json:"passosFeitos"`
	Relatorio       string          `json:"relatorio"`
	Fontes          []FontePesquisa `json:"fontes"`
	WebIndisponivel bool            `json:"webIndisponivel"`
	MotivoFalha     string          `json:"motivoFalha,omitempty"`
	CustoCentavos   float64         `json:"custoCentavos"`
	CriadaEm        time.Time       `json:"criadaEm"`
}

// PedidoPesquisa é o que o advogado pede.
type PedidoPesquisa struct {
	Quem     Quem
	Pergunta string
	Sigilosa bool
	Chave    pgtype.UUID
}

func dePesquisa(r db.PesquisasProfunda) PesquisaProfunda {
	p := PesquisaProfunda{ID: r.ID.String(), Pergunta: r.Pergunta, Sigilosa: r.Sigilosa, Estado: r.Estado, Plano: r.Plano,
		PassosFeitos: r.PassosFeitos, Relatorio: r.Relatorio, WebIndisponivel: r.WebIndisponivel, MotivoFalha: r.MotivoFalha,
		CriadaEm: r.CriadoEm.Time, Fontes: []FontePesquisa{}}
	if p.Plano == nil {
		p.Plano = []string{}
	}
	_ = json.Unmarshal(r.Fontes, &p.Fontes) // nulo: sem fontes
	if f, err := r.CustoCentavos.Float64Value(); err == nil && f.Valid {
		p.CustoCentavos = f.Float64
	}
	return p
}

// PedirPesquisa grava a pesquisa e agenda o job na mesma transação; a mesma chave devolve a que existe.
func (m *Modulo) PedirPesquisa(ctx context.Context, p PedidoPesquisa) (PesquisaProfunda, error) {
	p.Pergunta = strings.TrimSpace(p.Pergunta)
	if n := len([]rune(p.Pergunta)); n < minPergunta || n > maxPergunta || !p.Chave.Valid || strings.ContainsRune(p.Pergunta, 0) {
		return PesquisaProfunda{}, ErrPedidoInvalido
	}
	var r db.CriarPesquisaProfundaRow
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		var err error
		r, err = db.New(tx).CriarPesquisaProfunda(ctx, db.CriarPesquisaProfundaParams{
			TenantID: p.Quem.TenantID, Pergunta: p.Pergunta, Sigilosa: p.Sigilosa, ChaveIdempotencia: p.Chave, CriadoPor: p.Quem.UsuarioID,
		})
		if err != nil {
			return fmt.Errorf("criar pesquisa profunda: %w", err)
		}
		if !r.Criada {
			return nil
		}
		_, err = m.fila.InsertTx(ctx, tx, PesquisarArgs{TenantID: p.Quem.TenantID.String(), PesquisaID: r.ID.String()}, nil)
		if err != nil {
			return fmt.Errorf("agendar pesquisa profunda: %w", err)
		}
		return nil
	})
	if err != nil {
		return PesquisaProfunda{}, err
	}
	if r.CriadoPor != p.Quem.UsuarioID {
		return PesquisaProfunda{}, ErrNaoEncontrada // chave de outra pessoa
	}
	if r.Criada {
		slog.InfoContext(ctx, "minutas.pesquisa_profunda.pedida", "tenant_id", p.Quem.TenantID.String(), "pesquisa_id", r.ID.String(), "sigilosa", p.Sigilosa)
	}
	return dePesquisa(db.PesquisasProfunda{ID: r.ID, TenantID: r.TenantID, Pergunta: r.Pergunta, Sigilosa: r.Sigilosa, Estado: r.Estado,
		Plano: r.Plano, PassosFeitos: r.PassosFeitos, Relatorio: r.Relatorio, Fontes: r.Fontes, WebIndisponivel: r.WebIndisponivel,
		MotivoFalha: r.MotivoFalha, CustoCentavos: r.CustoCentavos, CriadoEm: r.CriadoEm}), nil
}

// VerPesquisa devolve a pesquisa de quem pediu; de outra pessoa ou outro tenant, ErrNaoEncontrada.
func (m *Modulo) VerPesquisa(ctx context.Context, quem Quem, id pgtype.UUID) (PesquisaProfunda, error) {
	r, err := m.acharPesquisa(ctx, quem, id)
	return dePesquisa(r), err
}

func (m *Modulo) acharPesquisa(ctx context.Context, quem Quem, id pgtype.UUID) (db.PesquisasProfunda, error) {
	r, err := db.New(m.pool).AcharPesquisaProfunda(ctx, db.AcharPesquisaProfundaParams{TenantID: quem.TenantID, ID: id, CriadoPor: quem.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNaoEncontrada
	}
	if err != nil {
		return r, fmt.Errorf("achar pesquisa profunda: %w", err)
	}
	return r, nil
}

// ListarPesquisas devolve as 50 últimas de quem pede.
func (m *Modulo) ListarPesquisas(ctx context.Context, quem Quem) ([]PesquisaProfunda, error) {
	rs, err := db.New(m.pool).ListarPesquisasProfundas(ctx, db.ListarPesquisasProfundasParams{TenantID: quem.TenantID, CriadoPor: quem.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("listar pesquisas profundas: %w", err)
	}
	out := make([]PesquisaProfunda, 0, len(rs))
	for _, r := range rs {
		out = append(out, dePesquisa(r))
	}
	return out, nil
}

// EditarRelatorio grava a revisão do advogado; fora de concluída, ErrEstado.
func (m *Modulo) EditarRelatorio(ctx context.Context, quem Quem, id pgtype.UUID, relatorio string) (PesquisaProfunda, error) {
	if len([]rune(relatorio)) > maxRelatorio || strings.TrimSpace(relatorio) == "" || strings.ContainsRune(relatorio, 0) {
		return PesquisaProfunda{}, ErrPedidoInvalido
	}
	if _, err := m.acharPesquisa(ctx, quem, id); err != nil {
		return PesquisaProfunda{}, err
	}
	n, err := db.New(m.pool).EditarRelatorioPesquisa(ctx, db.EditarRelatorioPesquisaParams{
		Relatorio: relatorio, TenantID: quem.TenantID, ID: id, CriadoPor: quem.UsuarioID,
	})
	if err != nil {
		return PesquisaProfunda{}, fmt.Errorf("editar relatório: %w", err)
	}
	if n == 0 {
		return PesquisaProfunda{}, ErrEstado
	}
	return m.VerPesquisa(ctx, quem, id)
}

// conferirPesquisaAnexada: a pesquisa anexada à minuta não vai no chat (422), é de quem pede (404) e está concluída (409).
func (m *Modulo) conferirPesquisaAnexada(ctx context.Context, p Pedido, modo string) error {
	if !p.PesquisaID.Valid {
		return nil
	}
	if modo == ModoChat {
		return ErrPedidoInvalido
	}
	r, err := m.acharPesquisa(ctx, Quem{TenantID: p.TenantID, UsuarioID: p.CriadaPor}, p.PesquisaID)
	if errors.Is(err, ErrNaoEncontrada) {
		return ErrPesquisaNaoEncontrada
	}
	if err != nil {
		return err
	}
	if r.Estado != PesquisaConcluida {
		return ErrPesquisaNaoConcluida
	}
	return nil
}

// relatorioAnexado é o relatório revisado que entra no caso da minuta; sem pesquisa, vazio.
func (m *Modulo) relatorioAnexado(ctx context.Context, mi db.Minuta) (string, error) {
	if !mi.PesquisaProfundaID.Valid {
		return "", nil
	}
	r, err := db.New(m.pool).AcharPesquisaProfundaDoJob(ctx, db.AcharPesquisaProfundaDoJobParams{TenantID: mi.TenantID, ID: mi.PesquisaProfundaID})
	if err != nil {
		return "", fmt.Errorf("ler pesquisa anexada: %w", err)
	}
	var b strings.Builder
	secao(&b, "Pesquisa profunda revisada pelo advogado (cite só as fontes listadas nela)", r.Relatorio)
	return b.String(), nil
}
