package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// planoDe lê da minuta como gerar; minuta de lote é sempre Instantânea (056-A1).
func planoDe(mi db.Minuta) (plano, error) {
	pl := plano{
		perfil: perfilDe(mi.Esforco), tamanho: mi.Tamanho, flexivel: mi.Aderencia == AderenciaFlexivel,
		planejada: mi.Planejamento == PlanejamentoPlanejada && !mi.LoteID.Valid,
	}
	if mi.PesquisaWeb {
		pl.web = &pesquisa{}
	}
	if !pl.planejada || !mi.RoteiroAprovadoEm.Valid {
		return pl, nil
	}
	if err := json.Unmarshal(mi.Roteiro, &pl.aprovado); err != nil || len(pl.aprovado) == 0 {
		return plano{}, fmt.Errorf("ler roteiro aprovado: %w", errors.Join(err, ErrRoteiroInvalido))
	}
	return pl, nil
}

// usoAnterior é o que a Planejada já gastou até o roteiro: a redação depois de aprovar soma em cima.
func usoAnterior(mi db.Minuta, pl plano) ia.Uso {
	if pl.aprovado == nil {
		return ia.Uso{}
	}
	u := ia.Uso{Entrada: int(mi.TokensEntrada), Saida: int(mi.TokensSaida)}
	if f, err := mi.CustoCentavos.Float64Value(); err == nil && f.Valid {
		u.CustoCentavos = f.Float64
	}
	return u
}

// aguardarRoteiro grava o roteiro gerado como versão 1, põe a minuta em aguardando_roteiro e abre o aviso, numa
// transação; o roteiro fora do formato vira falhou com o motivo.
func (m *Modulo) aguardarRoteiro(ctx context.Context, tenant, minutaID pgtype.UUID, c contextoGeracao, texto string, uso ia.Uso) error {
	itens, err := lerRoteiroGerado(texto, c.anon.devolver)
	if err != nil {
		return m.falhar(ctx, tenant, minutaID, motivoRoteiroIlegivel, uso)
	}
	roteiro, err := json.Marshal(itens)
	if err != nil {
		return fmt.Errorf("codificar roteiro: %w", err)
	}
	entrada := int32(uso.Entrada + uso.CacheLida + uso.CacheEscrita) //nolint:gosec // tokens de uma chamada cabem em int32
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		_, err := db.New(tx).GravarRoteiro(ctx, db.GravarRoteiroParams{
			Roteiro: roteiro, TokensEntrada: entrada, TokensSaida: int32(uso.Saida), //nolint:gosec // idem
			CustoCentavos: numerico(uso.CustoCentavos), TenantID: tenant, ID: minutaID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // descartada enquanto gerava
		}
		if err != nil {
			return fmt.Errorf("gravar roteiro: %w", err)
		}
		slog.InfoContext(ctx, "minuta.roteiro_pronto", "tenant_id", tenant.String(), "minuta_id", minutaID.String(),
			"itens", len(itens), "modelo", uso.Modelo, "custo_centavos", uso.CustoCentavos)
		return anunciarRoteiro(ctx, tx, tenant, minutaID)
	})
}

// anunciarRoteiro abre o aviso "Roteiro pronto para aprovar", como o minuta_pronta: o ref é a minuta (o retry não
// repete), e sigilosa ou de lote não abre.
func anunciarRoteiro(ctx context.Context, tx pgx.Tx, tenant, minutaID pgtype.UUID) error {
	mi, err := db.New(tx).AcharMinuta(ctx, db.AcharMinutaParams{TenantID: tenant, ID: minutaID})
	if err != nil {
		return fmt.Errorf("achar minuta: %w", err)
	}
	if mi.Sigilosa || mi.LoteID.Valid {
		return nil
	}
	return aviso.Abrir(ctx, tx, aviso.Novo{
		TenantID: tenant, Tipo: aviso.RoteiroPronto, Gravidade: aviso.Informacao, Titulo: "Roteiro pronto para aprovar",
		Corpo: "O roteiro de \"" + mi.Titulo + "\" espera a sua aprovação para a redação começar.", RefTipo: "minuta", RefID: minutaID,
	})
}
