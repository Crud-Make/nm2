package orquestrador

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// AcaoNegada é a interface opcional do erro do dono quando quem aceitou não pode fazer a ação: o Orquestrador
// responde com título próprio, sem nome de papel nem de ferramenta.
type AcaoNegada interface {
	error
	AcaoNegada() bool
}

var errSemExecutor = errors.New("agente do domínio da ação não executa ações")

// textoJaComecou não diz feito nem não feito: o servidor pode ter caído antes ou depois de a ação acontecer.
const textoJaComecou = "Já comecei esta ação e não sei se terminou. Confira antes de pedir de novo ao Caco."

// comecarNa confere o conteúdo e grava o começo com a proposta travada; quem chega depois não executa de novo.
func comecarNa(ctx context.Context, tx pgx.Tx, p db.PropostasAgenteInterno) (aceito, error) {
	if p.HashConteudo.Valid && p.HashConteudo.String != hashConteudo(p.Tipo, p.Resumo, p.Rascunho) {
		return aceito{}, ErrPropostaMudou
	}
	p, err := db.New(tx).ComecarAcaoInterna(ctx, db.ComecarAcaoInternaParams{TenantID: p.TenantID, ID: p.ID, UsuarioID: p.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		return aceito{}, &naoFeita{motivo: textoJaComecou}
	}
	if err != nil {
		return aceito{}, fmt.Errorf("começar ação do agente interno: %w", err)
	}
	return aceito{p: p}, nil
}

// executarComecada roda a ação pelo agente dono (prefixo do tipo), sem transação aberta, e grava o desfecho: feita, a
// proposta vira aceita; com erro, volta a poder ser aceita.
func (n Cartoes) executarComecada(ctx context.Context, quem sessao.Identidade, p db.PropostasAgenteInterno) (aceito, error) {
	ctx = context.WithoutCancel(ctx) // quem fecha a página não corta a ação no meio nem apaga o que já aconteceu
	texto, erroDaAcao := n.executar(ctx, quem, p)
	ctx, cancelar := context.WithTimeout(ctx, prazoFechar)
	defer cancelar()
	if erroDaAcao != nil {
		if err := db.New(n.pool).LiberarAcaoInterna(ctx, db.LiberarAcaoInternaParams{TenantID: p.TenantID, ID: p.ID,
			UsuarioID: p.UsuarioID}); err != nil {
			slog.ErrorContext(ctx, "agente_interno.liberar_acao", "tenant_id", p.TenantID.String(), "proposta_id", p.ID.String(), "erro", err)
		}
		return aceito{}, fmt.Errorf("executar %s: %w", p.Tipo, erroDaAcao)
	}
	err := pgx.BeginFunc(ctx, n.pool, func(tx pgx.Tx) error {
		var err error
		p, err = db.New(tx).AceitarAcaoInterna(ctx, db.AceitarAcaoInternaParams{TenantID: p.TenantID, ID: p.ID, UsuarioID: p.UsuarioID})
		if err != nil {
			return fmt.Errorf("aceitar ação do agente interno: %w", err)
		}
		return publicarDecisaoInterna(ctx, tx, EventoPropostaAceita, p)
	})
	return aceito{p: p, texto: texto}, err
}

// negada diz se o dono recusou a ação por falta de permissão de quem aceitou.
func negada(err error) bool {
	a, ok := errors.AsType[AcaoNegada](err)
	return ok && a.AcaoNegada()
}

// executar roda a proposta do portão pelo roteiro (spec 092) ou a ação do dono (spec 063).
func (n Cartoes) executar(ctx context.Context, quem sessao.Identidade, p db.PropostasAgenteInterno) (string, error) {
	if strings.Contains(p.Tipo, equipe.SepNivel) {
		return n.repetir(ctx, quem, p.Tipo, p.Resumo, p.Rascunho)
	}
	dominio, _, _ := strings.Cut(p.Tipo, ".")
	ex, ok := n.agentes.de(dominio).(equipe.Executor)
	if !ok {
		return "", fmt.Errorf("%s: %w", p.Tipo, errSemExecutor)
	}
	texto, err := ex.ExecutarAcao(ctx, quem, equipe.Acao{Tipo: p.Tipo, Resumo: p.Resumo, Dados: p.Rascunho})
	if nf, ok := errors.AsType[*equipe.NaoFeita](err); ok {
		if nf.Causa != nil {
			slog.WarnContext(ctx, "agente_interno.acao_nao_feita", "tenant_id", quem.TenantID.String(), "tipo", p.Tipo, "erro", nf.Causa)
		}
		return "", &naoFeita{motivo: nf.Motivo}
	}
	return texto, err
}
