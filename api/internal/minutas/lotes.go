package minutas

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// Limites do lote, como no contrato.
const (
	minContatosLote = 2
	maxContatosLote = 50
)

// Estados do lote.
const (
	LoteAguardandoMolde = "aguardando_molde"
	LoteGerando         = "gerando"
)

// Lote é o schema Lote do contrato; as minutas vêm sem conteúdo, o molde primeiro.
type Lote struct {
	ID            string        `json:"id"`
	ModeloID      string        `json:"modeloId,omitempty"`
	Titulo        string        `json:"titulo"`
	Instrucao     string        `json:"instrucao"`
	Estado        string        `json:"estado"`
	MoldeMinutaID string        `json:"moldeMinutaId"`
	Tipo          string        `json:"tipo"`
	Colunas       []string      `json:"colunas,omitempty"`
	Planilha      *PlanilhaLote `json:"planilha,omitempty"`
	Linhas        []LinhaLote   `json:"linhas,omitempty"`
	Minutas       []Minuta      `json:"minutas"`
	CriadoEm      time.Time     `json:"criadoEm"`
}

// PedidoLote é o mesmo pedido para vários contatos; o primeiro vira o molde.
type PedidoLote struct {
	TenantID   pgtype.UUID
	ContatoIDs []pgtype.UUID
	ModeloID   pgtype.UUID
	Titulo     string
	Instrucao  string
	Chave      pgtype.UUID
	CriadoPor  pgtype.UUID
	// Planejamento: o lote segue Instantâneo; pedir planejada é 422 (056-A1).
	Planejamento string
}

// PedirLote grava o lote e a minuta molde e agenda só ela, numa transação; a mesma chave devolve o lote que existe.
func (m *Modulo) PedirLote(ctx context.Context, p PedidoLote) (Lote, error) {
	if err := m.conferirLote(ctx, p); err != nil {
		return Lote{}, err
	}
	var lote db.CriarLoteRow
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		var err error
		q := db.New(tx)
		lote, err = q.CriarLote(ctx, db.CriarLoteParams{
			TenantID: p.TenantID, Tipo: "minuta", ModeloID: p.ModeloID, Titulo: p.Titulo, Instrucao: p.Instrucao,
			ContatoIds: p.ContatoIDs, ChaveIdempotencia: p.Chave, CriadoPor: p.CriadoPor,
		})
		if err != nil {
			return fmt.Errorf("criar lote: %w", err)
		}
		if !lote.Criado {
			return nil
		}
		molde, err := m.criarDoLote(ctx, tx, p.TenantID, lote.ID, p.ContatoIDs[0], p.ModeloID, p.Titulo, p.Instrucao, p.CriadoPor)
		if err != nil {
			return err
		}
		if _, err := q.LigarMolde(ctx, db.LigarMoldeParams{TenantID: p.TenantID, LoteID: lote.ID, MoldeMinutaID: molde}); err != nil {
			return fmt.Errorf("ligar molde: %w", err)
		}
		return publicar(ctx, tx, p.TenantID, EventoLotePedido, lote.ID.String(), daLote(lote.ID, molde))
	})
	if err != nil {
		return Lote{}, err
	}
	if lote.Criado {
		slog.InfoContext(ctx, string(EventoLotePedido), "tenant_id", p.TenantID.String(), "lote_id", lote.ID.String(), "contatos", len(p.ContatoIDs))
	}
	return m.VerLote(ctx, p.TenantID, lote.ID)
}

// conferirLote barra antes de gravar: limites (422), contato ou modelo fora do tenant (404), modelo não pronto (409).
func (m *Modulo) conferirLote(ctx context.Context, p PedidoLote) error {
	n := len(p.ContatoIDs)
	planejamentoOk := p.Planejamento == "" || p.Planejamento == PlanejamentoInstantanea
	if n < minContatosLote || n > maxContatosLote || !semRepetidos(p.ContatoIDs) || !planejamentoOk {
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

func semRepetidos(ids []pgtype.UUID) bool {
	vistos := make(map[pgtype.UUID]bool, len(ids))
	for _, id := range ids {
		if vistos[id] {
			return false
		}
		vistos[id] = true
	}
	return true
}

// criarDoLote grava a minuta do contato no lote e agenda a geração na mesma transação.
func (m *Modulo) criarDoLote(ctx context.Context, tx pgx.Tx, tenant, lote, contatoID, modelo pgtype.UUID, titulo, instrucao string, por pgtype.UUID) (pgtype.UUID, error) {
	// A idempotência é a do lote; cada minuta dele leva uma chave própria só para a coluna única.
	chave := pgtype.UUID{Valid: true}
	_, _ = rand.Read(chave.Bytes[:]) // crypto/rand.Read nunca falha (documentado)
	mi, err := db.New(tx).CriarMinuta(ctx, db.CriarMinutaParams{
		TenantID: tenant, ContatoID: contatoID, ModeloID: modelo, Titulo: titulo, Instrucao: instrucao,
		DocumentoIds: []pgtype.UUID{}, ChaveIdempotencia: chave, CriadaPor: por, LoteID: lote,
		Esforco: EsforcoEquilibrado, Tamanho: TamanhoLongo, Planejamento: PlanejamentoInstantanea, Modo: ModoMinuta, Aderencia: AderenciaRigoroso, // lote segue Instantâneo (056-A1), minuta (056-A2) e rigoroso (056-B2)
	})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("criar minuta do lote: %w", err)
	}
	return mi.ID, m.agendar(ctx, tx, tenant, mi.ID)
}

// AprovarMolde só anda com o molde pronta (senão ErrEstado): cria e agenda as minutas dos demais contatos.
// Repetir com o lote já gerando devolve o lote sem criar nada.
func (m *Modulo) AprovarMolde(ctx context.Context, tenant, id pgtype.UUID) (Lote, error) {
	l, err := m.acharLote(ctx, tenant, id)
	if err != nil {
		return Lote{}, err
	}
	if l.Estado != LoteAguardandoMolde {
		return m.VerLote(ctx, tenant, id)
	}
	var novas []pgtype.UUID
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := q.MarcarLoteGerando(ctx, db.MarcarLoteGerandoParams{TenantID: tenant, ID: id})
		if err != nil {
			return fmt.Errorf("marcar lote gerando: %w", err)
		}
		if n == 0 {
			return ErrEstado
		}
		if novas, err = q.CriarMinutasLote(ctx, db.CriarMinutasLoteParams{TenantID: tenant, LoteID: id}); err != nil {
			return fmt.Errorf("criar minutas do lote: %w", err)
		}
		for _, mi := range novas {
			if err := m.agendar(ctx, tx, tenant, mi); err != nil {
				return err
			}
		}
		return publicar(ctx, tx, tenant, EventoMoldeAprovado, id.String(), daLote(id, l.MoldeMinutaID))
	})
	if errors.Is(err, ErrEstado) {
		// Quem aprovou junto já passou o lote para gerando: o mesmo resultado; senão o molde não está pronta.
		if atual, errAchar := m.acharLote(ctx, tenant, id); errAchar == nil && atual.Estado != LoteAguardandoMolde {
			return m.VerLote(ctx, tenant, id)
		}
	}
	if err != nil {
		return Lote{}, err
	}
	slog.InfoContext(ctx, string(EventoMoldeAprovado), "tenant_id", tenant.String(), "lote_id", id.String(), "minutas", len(novas))
	return m.VerLote(ctx, tenant, id)
}

func (m *Modulo) acharLote(ctx context.Context, tenant, id pgtype.UUID) (db.LoteMinuta, error) {
	l, err := db.New(m.pool).AcharLote(ctx, db.AcharLoteParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.LoteMinuta{}, ErrNaoEncontrada
	}
	if err != nil {
		return db.LoteMinuta{}, fmt.Errorf("achar lote: %w", err)
	}
	return l, nil
}

// VerLote devolve o lote com as minutas (sem conteúdo, o molde primeiro); de outro tenant dá ErrNaoEncontrada.
func (m *Modulo) VerLote(ctx context.Context, tenant, id pgtype.UUID) (Lote, error) {
	l, err := m.acharLote(ctx, tenant, id)
	if err != nil {
		return Lote{}, err
	}
	linhas, err := db.New(m.pool).ListarMinutasLote(ctx, db.ListarMinutasLoteParams{TenantID: tenant, LoteID: id})
	if err != nil {
		return Lote{}, fmt.Errorf("listar minutas do lote: %w", err)
	}
	var p Pagina
	if err := m.preencher(ctx, tenant, linhas, &p); err != nil {
		return Lote{}, err
	}
	saida := Lote{
		ID: l.ID.String(), Titulo: l.Titulo, Instrucao: l.Instrucao, Estado: l.Estado,
		MoldeMinutaID: l.MoldeMinutaID.String(), Minutas: p.Itens, CriadoEm: l.CriadoEm.Time,
	}
	if saida.Minutas == nil {
		saida.Minutas = []Minuta{}
	}
	if l.ModeloID.Valid {
		saida.ModeloID = l.ModeloID.String()
	}
	saida.Tipo = l.Tipo
	if l.Tipo == TipoLoteMalaDireta {
		if err := m.completarLoteMalaDireta(ctx, l, &saida); err != nil {
			return Lote{}, err
		}
	}
	return saida, nil
}
