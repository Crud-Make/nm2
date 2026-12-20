package historico

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const (
	fonteClickUp   = "clickup"
	entidadeTarefa = "tarefa"
	tempoDoMapa    = 30 * time.Second
)

// Envio é o multipart da carga: o arquivo e a conferência independente.
type Envio struct {
	Arquivo              []byte
	NomeArquivo, DriveID string
	Esperado             Esperado
	ChaveIdempotencia    pgtype.UUID
}

// ErrCargaRejeitada leva o relatório por linha (422); nada foi gravado.
type ErrCargaRejeitada struct{ Relatorio Relatorio }

func (e *ErrCargaRejeitada) Error() string {
	return fmt.Sprintf("historico: carga rejeitada com %d problemas", len(e.Relatorio.Problemas))
}

// Carregar confere, sanitiza e grava a versão nova numa transação; o mesmo sha256 (ou a mesma Idempotency-Key)
// devolve a que já existe com nova=false. O original vai cifrado para o disco antes do commit (cenários 1 a 10).
func (m *Modulo) Carregar(ctx context.Context, quem sessao.Identidade, e Envio) (Relatorio, bool, error) {
	if len(m.hmac) == 0 { // falha fechado: sem a chave nada grava, e nunca cai de volta no sha256 cru
		return Relatorio{}, false, ErrSemChaveHMAC
	}
	l := lerLote(e.Arquivo, e.Esperado, m.hmac)
	if len(l.relatorio.Problemas) > 0 {
		l.relatorio.Fotografia = fotografiaRejeitada(e, l.relatorio)
		return Relatorio{}, false, &ErrCargaRejeitada{Relatorio: l.relatorio}
	}
	if f, ok, err := m.existente(ctx, quem.TenantID, e); err != nil || ok {
		return f, false, err
	}
	mapa, err := m.tarefasDoMapa(ctx, quem.TenantID, l.registros)
	if err != nil {
		return Relatorio{}, false, err
	}
	inventario, err := json.Marshal(l.relatorio)
	if err != nil {
		return Relatorio{}, false, fmt.Errorf("inventário: %w", err)
	}
	f, nova, err := m.gravar(ctx, quem, e, l, mapa, inventario)
	if err != nil {
		return Relatorio{}, false, err
	}
	slog.InfoContext(ctx, "historico: carga", "registros", len(l.registros), "sanitizados", len(l.relatorio.Sanitizados), "nova", nova)
	r, err := relatorioDe(f)
	return r, nova, err
}

// gravar abre a transação: trava a carga do escritório, cria a fotografia, insere registros e permissões e grava o
// original cifrado antes do commit; falhou depois do disco, apaga o arquivo.
func (m *Modulo) gravar(ctx context.Context, quem sessao.Identidade, e Envio, l lote, mapa map[string]TarefaDoMapa, inventario []byte) (db.FotografiaHistorica, bool, error) {
	var f db.FotografiaHistorica
	nova, gravou := false, false
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.TravarCargaDoTenant(ctx, quem.TenantID); err != nil {
			return fmt.Errorf("travar carga: %w", err)
		}
		var err error
		f, err = q.CriarFotografia(ctx, paramsFotografia(quem, e, l.relatorio, inventario))
		if errors.Is(err, pgx.ErrNoRows) { // outra carga do mesmo arquivo passou na frente
			f, err = q.LerFotografiaPorSha256(ctx, db.LerFotografiaPorSha256Params{TenantID: quem.TenantID, Sha256: e.Esperado.SHA256})
			return wrap("ler fotografia existente", err)
		}
		if err != nil {
			return fmt.Errorf("criar fotografia: %w", err)
		}
		nova = true
		if err := gravarRegistros(ctx, q, f.ID, quem.TenantID, l.registros, mapa); err != nil {
			return err
		}
		if err := m.gravarOriginal(quem.TenantID.String(), f.ID.String(), e.Arquivo); err != nil {
			return err
		}
		gravou = true
		return nil
	})
	if err != nil && gravou {
		m.apagarOriginal(quem.TenantID.String(), f.ID.String())
	}
	return f, nova, err
}

// existente acha a versão do mesmo arquivo ou da mesma Idempotency-Key, sem abrir transação.
func (m *Modulo) existente(ctx context.Context, tenant pgtype.UUID, e Envio) (Relatorio, bool, error) {
	q := db.New(m.pool)
	f, err := q.LerFotografiaPorSha256(ctx, db.LerFotografiaPorSha256Params{TenantID: tenant, Sha256: e.Esperado.SHA256})
	if errors.Is(err, pgx.ErrNoRows) && e.ChaveIdempotencia.Valid {
		f, err = q.LerFotografiaPorChave(ctx, db.LerFotografiaPorChaveParams{TenantID: tenant, ChaveIdempotencia: e.ChaveIdempotencia})
		if err == nil { // a mesma chave já levou outro arquivo
			return Relatorio{}, false, errChaveReusada
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return Relatorio{}, false, nil
	}
	if err != nil {
		return Relatorio{}, false, fmt.Errorf("ler fotografia existente: %w", err)
	}
	r, err := relatorioDe(f)
	return r, true, err
}

// tarefasDoMapa pergunta ao módulo tarefa, fora da transação e com prazo, quais IDs têm par no NM.
func (m *Modulo) tarefasDoMapa(ctx context.Context, tenant pgtype.UUID, regs []registro) (map[string]TarefaDoMapa, error) {
	if m.fontes.TarefasDoMapa == nil {
		return nil, nil
	}
	ids := make([]string, len(regs))
	for i, r := range regs {
		ids[i] = r.idExterno
	}
	cctx, cancelar := context.WithTimeout(ctx, tempoDoMapa)
	defer cancelar()
	mapa, err := m.fontes.TarefasDoMapa(cctx, tenant, ids)
	if err != nil {
		return nil, fmt.Errorf("tarefas do mapa: %w", err)
	}
	return mapa, nil
}

func wrap(onde string, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", onde, err)
	}
	return nil
}
