package agente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

var errCacoSemCliente = errors.New("pendência sem cliente válido")

type cacoEntrada struct {
	Titulo     string `json:"titulo"`
	Prazo      string `json:"prazo"`
	ClienteID  string `json:"cliente_id"`
	ProcessoID string `json:"processo_id"`
}

// CacoExecutar registra as ações da rodada ou do documento em caco_acoes e as faz, tudo numa transação (caco.Portas): a
// que falha não deixa registro de feita nem chave que impeça a próxima tentativa.
func CacoExecutar(pool *pgxpool.Pool) func(context.Context, caco.Alvo, pgtype.UUID, []caco.Lancamento) ([]pgtype.UUID, error) {
	return func(ctx context.Context, a caco.Alvo, rodada pgtype.UUID, ls []caco.Lancamento) ([]pgtype.UUID, error) {
		ids := make([]pgtype.UUID, len(ls))
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			for i, l := range ls {
				id, novo, err := registrarAcao(ctx, tx, a, rodada, l.Acao, l.Chave)
				if err != nil {
					return err
				}
				if !novo && i == 0 {
					return nil // já feita, ou outra leitura pegou o mesmo documento
				}
				if !novo {
					continue
				}
				ids[i] = id
				if l.SoRegistrar {
					continue
				}
				if err := fazerAcao(ctx, tx, a, id, l.Acao); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		return ids, nil
	}
}

// fazerAcao faz a ação (spec 078) e guarda em caco_acoes o que criou, para o Desfazer real.
func fazerAcao(ctx context.Context, tx pgx.Tx, a caco.Alvo, id pgtype.UUID, acao caco.Acao) error {
	var in cacoEntrada
	_ = json.Unmarshal(acao.Dados, &in) // o caco já validou o JSON
	if in.Titulo == "" {
		in.Titulo = acao.Resumo
	}
	var criado, cliente pgtype.UUID
	var err error
	switch acao.Tipo {
	case "criar_tarefa":
		p := tarefa.Pedido{Origem: tarefa.OrigemOrquestrador, ChaveOrigem: "caco:" + acao.Alvo, Motivo: acao.Resumo,
			Descricao: in.Titulo, Prioridade: "media", ResponsavelID: a.Responsavel}
		if d, e := time.Parse(time.DateOnly, in.Prazo); e == nil {
			p.Prazo = pgtype.Timestamptz{Time: d, Valid: true}
		}
		_ = p.ClienteID.Scan(in.ClienteID) // vínculos do documento (spec 084); vazio fica sem
		_ = p.ProcessoID.Scan(in.ProcessoID)
		criado, _, err = tarefa.CriarPeloAgente(ctx, tx, a.Tenant, p)
	case "registrar_pendencia":
		if cliente.Scan(in.ClienteID) != nil {
			return errCacoSemCliente
		}
		criado, err = controladoria.RegistrarPendencia(ctx, tx, a.Tenant, cliente, controladoria.Autor{Caco: true}, "outro", in.Titulo)
	default:
		return nil // avisar: só a mensagem
	}
	if err != nil {
		return fmt.Errorf("caco %s: %w", acao.Tipo, err)
	}
	return db.New(tx).GravarCacoCriado(ctx, db.GravarCacoCriadoParams{TenantID: a.Tenant, ID: id, CriadoID: criado, ClienteID: cliente})
}

// cacoDesfazerCriado desfaz de verdade o que a ação criou: apaga a tarefa ou resolve a pendência. quem é quem desfaz.
func cacoDesfazerCriado(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, a db.CacoAco) error {
	switch {
	case !a.CriadoID.Valid:
		return nil
	case a.Tipo == "criar_tarefa":
		if err := tarefa.Apagar(ctx, tx, sessao.Identidade{TenantID: a.TenantID}, a.CriadoID); err != nil && !errors.Is(err, tarefa.ErrNaoEncontrada) {
			return fmt.Errorf("apagar tarefa do caco: %w", err)
		}
	case a.Tipo == "editar_campo":
		return controladoria.DesfazerEdicaoDoCaco(ctx, tx, a.TenantID, a.ClienteID, a.CriadoID)
	case a.Tipo == "registrar_pendencia":
		return controladoria.ResolverPendenciaDoCaco(ctx, tx, a.TenantID, a.ClienteID, a.CriadoID)
	case a.Tipo == "criar_prazo", a.Tipo == "movimentacao_email":
		prazo, err := processo.PrazoDaMovimentacao(ctx, tx, a.TenantID, a.CriadoID)
		if err != nil {
			return err
		}
		if prazo.Valid {
			if err := tarefa.ApagarDoPrazo(ctx, tx, a.TenantID, prazo); err != nil {
				return err
			}
		}
		return processo.DesfazerPrazoDoCaco(ctx, tx, a.TenantID, a.CriadoID)
	case a.Tipo == "vincular_acervo":
		err := controladoria.DesvincularFonte(ctx, tx, a.TenantID, a.ClienteID, a.CriadoID, controladoria.Autor{Caco: true})
		if errors.Is(err, controladoria.ErrFonteNaoEncontrada) {
			return nil // a equipe já soltou
		}
		return err
	case a.Tipo == "atribuir_responsavel":
		_, err := tarefa.TrocarResponsavelDoCaco(ctx, tx, a.TenantID, a.CriadoID, a.ResponsavelAnterior)
		return err
	case a.Tipo == "vincular_tarefa_a_pasta":
		return tarefa.DesvincularDaPasta(ctx, tx, quem, a.ClienteID, a.CriadoID)
	}
	return nil
}

// CacoAvisar posta o resumo da ação na conversa do responsável com o agente, ligado à ação.
func CacoAvisar(pool *pgxpool.Pool, nomes chat.Nomes) func(context.Context, caco.Alvo, pgtype.UUID, string) error {
	return func(ctx context.Context, a caco.Alvo, id pgtype.UUID, texto string) error {
		quem := sessao.Identidade{TenantID: a.Tenant, UsuarioID: a.Responsavel, Papel: sessao.Admin}
		return chat.AvisarComoCaco(ctx, pool, nomes, quem, texto, id)
	}
}
