package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Motivos dos erros da IA, como o advogado lê na minuta.
var motivosIA = []struct {
	err    error
	motivo motivoFalha
}{
	{ia.ErrChaveRecusada, "A chave do provedor de IA foi recusada ou está sem crédito; o administrador precisa trocar."},
	{ia.ErrIndisponivel, "O provedor de IA está fora do ar ou lento; tente de novo em alguns minutos."},
	{ia.ErrRecusado, "O modelo de IA recusou escrever esta minuta; reveja a instrução e tente de novo."},
}

// motivoIA traduz o erro da IA no motivo que o advogado lê; outro erro (ou nenhum) devolve falso.
func motivoIA(err error) (motivoFalha, bool) {
	for _, e := range motivosIA {
		if errors.Is(err, e.err) {
			return e.motivo, true
		}
	}
	return "", false
}

// Gerar escreve a versão 1 em três etapas (item 12; a análise em duas, spec 056); minuta fora de gerando (job repetido, descartada) não faz nada. Erro devolvido é do
// banco: o River tenta de novo e, na última tentativa, o worker chama falhar.
func (m *Modulo) Gerar(ctx context.Context, tenant, minutaID pgtype.UUID) error {
	mi, err := db.New(m.pool).AcharMinuta(ctx, db.AcharMinutaParams{TenantID: tenant, ID: minutaID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && mi.Estado != EstadoGerando) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("achar minuta: %w", err)
	}
	c, err := m.montarContexto(ctx, mi)
	if motivo, ok := errors.AsType[motivoFalha](err); ok {
		return m.falhar(ctx, tenant, minutaID, motivo, ia.Uso{})
	}
	if err != nil {
		return err
	}
	if _, err := db.New(m.pool).GravarInsumosMinuta(ctx, db.GravarInsumosMinutaParams{
		Estilo: pgtype.Text{String: c.insumos.estilo, Valid: true}, HabilidadeIds: c.insumos.habilidadeIDs,
		UsouOrientacaoModelo: c.insumos.orientacaoModelo, TenantID: tenant, ID: minutaID,
	}); err != nil {
		return fmt.Errorf("gravar estilo e habilidades: %w", err)
	}
	pl, err := planoDe(mi)
	if err != nil {
		return err
	}
	etapas := m.etapas
	if mi.Modo == ModoAnalise {
		etapas = m.analisar
	}
	g, uso, err := etapas(ctx, tenant, minutaID, c, pl)
	if err == nil && pl.planejada && pl.aprovado == nil {
		return m.aguardarRoteiro(ctx, tenant, minutaID, c, g.roteiro, uso)
	}
	return m.terminar(ctx, mi, c, g.texto, somar(usoAnterior(mi, pl), uso), err)
}

// terminar trata o fim das etapas: falha da IA vira falhou, descartada no meio não grava, o resto vira a versão 1.
func (m *Modulo) terminar(ctx context.Context, mi db.Minuta, c contextoGeracao, texto string, uso ia.Uso, err error) error {
	if motivo, ok := errors.AsType[motivoFalha](err); ok {
		return m.falhar(ctx, mi.TenantID, mi.ID, motivo, uso)
	}
	if errors.Is(err, errParou) {
		return nil
	}
	if err != nil {
		return err
	}
	conteudo, err := json.Marshal(documento(c.anon.devolver(texto)))
	if err != nil {
		return fmt.Errorf("codificar documento: %w", err)
	}
	return m.concluir(ctx, mi.TenantID, mi.ID, conteudo, uso)
}

func (m *Modulo) concluir(ctx context.Context, tenant, minutaID pgtype.UUID, conteudo []byte, uso ia.Uso) error {
	entrada := int32(uso.Entrada + uso.CacheLida + uso.CacheEscrita) //nolint:gosec // tokens de uma chamada cabem em int32
	concluiu := false
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		loteID, err := travarLote(ctx, q, tenant, minutaID)
		if err != nil {
			return err
		}
		numero, err := q.ConcluirMinuta(ctx, db.ConcluirMinutaParams{
			TokensEntrada: entrada, TokensSaida: int32(uso.Saida), CustoCentavos: numerico(uso.CustoCentavos), //nolint:gosec // idem
			TenantID: tenant, ID: minutaID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // descartada enquanto gerava: a resposta não vira versão
		}
		if err != nil {
			return fmt.Errorf("concluir minuta: %w", err)
		}
		if _, err := q.InserirVersao(ctx, db.InserirVersaoParams{TenantID: tenant, MinutaID: minutaID, Numero: numero, Conteudo: conteudo}); err != nil {
			return fmt.Errorf("gravar versão 1: %w", err)
		}
		concluiu = true
		if err := fecharLote(ctx, q, tenant, loteID); err != nil {
			return err
		}
		return anunciarPronta(ctx, tx, tenant, minutaID)
	})
	if err == nil && concluiu {
		slog.InfoContext(ctx, string(EventoGerada), "tenant_id", tenant.String(), "minuta_id", minutaID.String(),
			"modelo", uso.Modelo, "tokens_entrada", entrada, "tokens_saida", uso.Saida, "custo_centavos", uso.CustoCentavos)
	}
	return err
}

// falhar põe a minuta em falhou com o motivo e abre o aviso na Central na mesma transação (spec 013).
func (m *Modulo) falhar(ctx context.Context, tenant, minutaID pgtype.UUID, motivo motivoFalha, uso ia.Uso) error {
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		loteID, err := travarLote(ctx, q, tenant, minutaID)
		if err != nil {
			return err
		}
		n, err := q.FalharMinuta(ctx, db.FalharMinutaParams{
			MotivoFalha: string(motivo), TokensEntrada: int32(uso.Entrada + uso.CacheLida + uso.CacheEscrita), //nolint:gosec // tokens de uma chamada cabem em int32
			TokensSaida: int32(uso.Saida), CustoCentavos: numerico(uso.CustoCentavos), TenantID: tenant, ID: minutaID, //nolint:gosec // idem
		})
		if err != nil {
			return fmt.Errorf("falhar minuta: %w", err)
		}
		if n == 0 {
			return nil
		}
		if err := fecharLote(ctx, q, tenant, loteID); err != nil {
			return err
		}
		// O aviso aponta o contato: a tela abre as minutas dele, com o motivo e o tentar de novo.
		mi, err := q.AcharMinuta(ctx, db.AcharMinutaParams{TenantID: tenant, ID: minutaID})
		if err != nil {
			return fmt.Errorf("achar minuta: %w", err)
		}
		slog.WarnContext(ctx, "minuta não gerada", "tenant_id", tenant.String(), "minuta_id", minutaID.String())
		return aviso.Abrir(ctx, tx, aviso.Novo{
			TenantID: tenant, Tipo: aviso.MinutaFalhou, Gravidade: aviso.Atencao, Titulo: "Minuta não gerada",
			Corpo: "A geração da minuta parou. Abra a minuta para ver o motivo e tentar de novo.", RefTipo: "contato", RefID: mi.ContatoID,
		})
	})
}

// travarLote trava a linha do lote da minuta (se houver) antes de ela sair de gerando: duas minutas do mesmo lote
// terminando juntas esperam uma pela outra, e a segunda vê a primeira já fora de gerando.
func travarLote(ctx context.Context, q *db.Queries, tenant, minutaID pgtype.UUID) (pgtype.UUID, error) {
	mi, err := q.AcharMinuta(ctx, db.AcharMinutaParams{TenantID: tenant, ID: minutaID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !mi.LoteID.Valid) {
		return pgtype.UUID{}, nil
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("achar minuta: %w", err)
	}
	if _, err := q.TravarLote(ctx, db.TravarLoteParams{TenantID: tenant, ID: mi.LoteID}); err != nil {
		return pgtype.UUID{}, fmt.Errorf("travar lote: %w", err)
	}
	return mi.LoteID, nil
}

// fecharLote põe o lote em concluido quando nenhuma minuta dele está mais em gerando (a query confere).
func fecharLote(ctx context.Context, q *db.Queries, tenant, loteID pgtype.UUID) error {
	if !loteID.Valid {
		return nil
	}
	if _, err := q.ConcluirLote(ctx, db.ConcluirLoteParams{TenantID: tenant, ID: loteID}); err != nil {
		return fmt.Errorf("concluir lote: %w", err)
	}
	return nil
}
