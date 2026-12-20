package historico

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Fotografia é o schema FotografiaHistorica do contrato.
type Fotografia struct {
	ID               string     `json:"id"`
	SHA256           string     `json:"sha256"`
	DriveArquivoID   *string    `json:"driveArquivoId"`
	Estado           string     `json:"estado"`
	Referencia       bool       `json:"referencia"`
	Fonte            string     `json:"fonte"`
	Entidade         string     `json:"entidade"`
	NomeArquivo      string     `json:"nomeArquivo"`
	MD5              string     `json:"md5"`
	TamanhoBytes     int64      `json:"tamanhoBytes"`
	Linhas           int        `json:"linhas"`
	IDsDistintos     int        `json:"idsDistintos"`
	Motivo           *string    `json:"motivo"`
	CarregadaPor     *string    `json:"carregadaPor"`
	CarregadaPorNome *string    `json:"carregadaPorNome"`
	ValidadaPor      *string    `json:"validadaPor"`
	ValidadaPorNome  *string    `json:"validadaPorNome"`
	CriadaEm         time.Time  `json:"criadaEm"`
	ValidadaEm       *time.Time `json:"validadaEm"`

	carregadaPorID, validadaPorID pgtype.UUID // para o nomearFotografias; não saem no JSON
}

// errJaDecidida é validar ou rejeitar versão que já saiu de "carregada", ou referência de versão não validada (409).
var errJaDecidida = errors.New("historico: fotografia já decidida ou não validada")

// errChaveReusada é a Idempotency-Key de uma carga anterior com outro arquivo (409).
var errChaveReusada = errors.New("historico: Idempotency-Key já usada com outro arquivo")

// ListarFotografias devolve as versões do escritório, a mais nova primeiro.
func (m *Modulo) ListarFotografias(ctx context.Context, tenant pgtype.UUID) ([]Fotografia, error) {
	lista, err := db.New(m.pool).ListarFotografias(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("listar fotografias: %w", err)
	}
	out := make([]Fotografia, len(lista))
	ptrs := make([]*Fotografia, len(lista))
	for i, f := range lista {
		out[i] = deFotografia(f)
		ptrs[i] = &out[i]
	}
	m.nomearFotografias(ctx, tenant, ptrs...)
	return out, nil
}

// VerFotografia devolve a fotografia e o relatório de integridade; de outro tenant é não encontrada.
func (m *Modulo) VerFotografia(ctx context.Context, tenant, id pgtype.UUID) (Relatorio, error) {
	f, err := m.lerFotografia(ctx, db.New(m.pool), tenant, id)
	if err != nil {
		return Relatorio{}, err
	}
	r, err := relatorioDe(f)
	m.nomearFotografias(ctx, tenant, &r.Fotografia)
	return r, err
}

// DecidirFotografia valida ou rejeita a versão carregada, ou torna a validada a referência (cenário 6).
func (m *Modulo) DecidirFotografia(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, decisao, motivo string) (Fotografia, error) {
	q := db.New(m.pool)
	if decisao == "tornar_referencia" {
		n, err := q.TornarReferencia(ctx, db.TornarReferenciaParams{ID: id, TenantID: quem.TenantID, Fonte: fonteClickUp, Entidade: entidadeTarefa})
		if err != nil {
			return Fotografia{}, fmt.Errorf("tornar referência: %w", err)
		}
		f, err := m.lerFotografia(ctx, q, quem.TenantID, id)
		if err == nil && n == 0 {
			err = errJaDecidida
		}
		out := deFotografia(f)
		m.nomearFotografias(ctx, quem.TenantID, &out)
		return out, err
	}
	estado := map[string]string{"validar": "validada", "rejeitar": "rejeitada"}[decisao]
	f, err := q.DecidirFotografia(ctx, db.DecidirFotografiaParams{
		Estado: estado, Motivo: pgtype.Text{String: motivo, Valid: motivo != ""}, ValidadaPor: quem.UsuarioID,
		TenantID: quem.TenantID, ID: id,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		if _, err := m.lerFotografia(ctx, q, quem.TenantID, id); err != nil {
			return Fotografia{}, err
		}
		return Fotografia{}, errJaDecidida
	}
	if err != nil {
		return Fotografia{}, fmt.Errorf("decidir fotografia: %w", err)
	}
	out := deFotografia(f)
	m.nomearFotografias(ctx, quem.TenantID, &out)
	return out, nil
}

func (m *Modulo) lerFotografia(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID) (db.FotografiaHistorica, error) {
	f, err := q.LerFotografia(ctx, db.LerFotografiaParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return f, ErrNaoEncontrado
	}
	if err != nil {
		return f, fmt.Errorf("ler fotografia: %w", err)
	}
	return f, nil
}
