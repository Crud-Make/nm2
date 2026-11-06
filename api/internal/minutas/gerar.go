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
	if mi.Aderencia == AderenciaMolde {
		return m.gerarMolde(ctx, mi, c, pl)
	}
	g, uso, err := m.etapasDo(mi)(ctx, tenant, minutaID, c, pl)
	if err == nil && pl.planejada && pl.aprovado == nil {
		return m.aguardarRoteiro(ctx, tenant, minutaID, c, g.roteiro, uso)
	}
	return m.terminar(ctx, mi, somar(usoAnterior(mi, pl), uso), err, m.versaoDoTexto(ctx, c, g.texto, pl.web))
}

// versaoNova é o que a geração grava: o documento do TipTap e, no Molde, a lista de alterações.
type versaoNova struct {
	conteudo   []byte
	alteracoes []byte
	web        *pesquisa // fontes e aviso da pesquisa web, gravados antes de concluir
	citacoes   []citacaoConferida
}

// terminar trata o fim das etapas: falha da IA vira falhou, descartada no meio não grava, o resto vira a versão 1.
func (m *Modulo) terminar(ctx context.Context, mi db.Minuta, uso ia.Uso, err error, versao func() (versaoNova, error)) error {
	if motivo, ok := errors.AsType[motivoFalha](err); ok {
		return m.falhar(ctx, mi.TenantID, mi.ID, motivo, uso)
	}
	if errors.Is(err, errParou) {
		return nil
	}
	if err != nil {
		return err
	}
	v, err := versao()
	if err != nil {
		return err
	}
	return m.concluir(ctx, mi.TenantID, mi.ID, v, uso)
}

// versaoDoTexto é a versão da redação: o Markdown da IA, com os marcadores desfeitos, vira o documento do TipTap, com
// as citações conferidas e o [CONFERIR] no que o acervo não confirma (item 23).
func (m *Modulo) versaoDoTexto(ctx context.Context, c contextoGeracao, texto string, web *pesquisa) func() (versaoNova, error) {
	return func() (versaoNova, error) {
		doc := documento(c.anon.devolver(texto))
		citacoes, err := conferirCitacoes(ctx, m.lerArtigos, &doc, contextoDasCitacoes(c))
		if err != nil {
			return versaoNova{}, err
		}
		conteudo, err := json.Marshal(doc)
		if err != nil {
			return versaoNova{}, fmt.Errorf("codificar documento: %w", err)
		}
		return versaoNova{conteudo: conteudo, web: web, citacoes: citacoes}, nil
	}
}

func (m *Modulo) concluir(ctx context.Context, tenant, minutaID pgtype.UUID, v versaoNova, uso ia.Uso) error {
	entrada := int32(uso.Entrada + uso.CacheLida + uso.CacheEscrita) //nolint:gosec // tokens de uma chamada cabem em int32
	concluiu := false
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		loteID, err := travarLote(ctx, q, tenant, minutaID)
		if err != nil {
			return err
		}
		if concluiu, err = gravarVersao(ctx, q, tenant, minutaID, v, uso); err != nil || !concluiu {
			return err
		}
		if err := fecharLote(ctx, q, tenant, loteID); err != nil {
			return err
		}
		return anunciarPronta(ctx, tx, tenant, minutaID)
	})
	if err == nil && concluiu {
		slog.InfoContext(ctx, "minuta.pronta", "tenant_id", tenant.String(), "minuta_id", minutaID.String(),
			"modelo", uso.Modelo, "tokens_entrada", entrada, "tokens_saida", uso.Saida, "custo_centavos", uso.CustoCentavos)
	}
	return err
}

// gravarVersao grava as alterações do Molde (antes de sair de gerando), conclui a minuta e insere a versão 1; falso
// = descartada enquanto gerava (ou o job repetido): a resposta não vira versão.
func gravarVersao(ctx context.Context, q *db.Queries, tenant, minutaID pgtype.UUID, v versaoNova, uso ia.Uso) (bool, error) {
	if v.alteracoes != nil {
		n, err := q.GravarAlteracoesMolde(ctx, db.GravarAlteracoesMoldeParams{MoldeAlteracoes: v.alteracoes, TenantID: tenant, ID: minutaID})
		if err != nil {
			return false, fmt.Errorf("gravar alterações do molde: %w", err)
		}
		if n == 0 {
			return false, nil
		}
	}
	if v.web != nil {
		if ok, err := gravarPesquisa(ctx, q, tenant, minutaID, v.web); err != nil || !ok {
			return false, err
		}
	}
	numero, err := q.ConcluirMinuta(ctx, db.ConcluirMinutaParams{
		TokensEntrada: int32(uso.Entrada + uso.CacheLida + uso.CacheEscrita), TokensSaida: int32(uso.Saida), //nolint:gosec // tokens de uma chamada cabem em int32
		CustoCentavos: numerico(uso.CustoCentavos), TenantID: tenant, ID: minutaID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("concluir minuta: %w", err)
	}
	if _, err := q.InserirVersao(ctx, db.InserirVersaoParams{TenantID: tenant, MinutaID: minutaID, Numero: numero, Conteudo: v.conteudo}); err != nil {
		return false, fmt.Errorf("gravar versão 1: %w", err)
	}
	return true, gravarCitacoes(ctx, q, tenant, minutaID, numero, v.citacoes)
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

// etapasDo escolhe as etapas do modo: a análise tem as dela.
func (m *Modulo) etapasDo(mi db.Minuta) func(context.Context, pgtype.UUID, pgtype.UUID, contextoGeracao, plano) (gerado, ia.Uso, error) {
	if mi.Modo == ModoAnalise {
		return m.analisar
	}
	return m.etapas
}
