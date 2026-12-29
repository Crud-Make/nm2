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

// executarNa roda a ação aceita pelo agente dono (prefixo do tipo) com a proposta travada e a marca aceita na mesma
// transação; erro desfaz o aceite e a proposta segue aberta.
func (n *Interno) executarNa(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, p db.PropostasAgenteInterno) (aceito, error) {
	if p.HashConteudo.Valid && p.HashConteudo.String != hashConteudo(p.Tipo, p.Resumo, p.Rascunho) {
		return aceito{}, ErrPropostaMudou
	}
	texto, err := n.executar(ctx, quem, p)
	if err != nil {
		return aceito{}, fmt.Errorf("executar %s: %w", p.Tipo, err)
	}
	p, err = db.New(tx).AceitarAcaoInterna(ctx, db.AceitarAcaoInternaParams{TenantID: quem.TenantID, ID: p.ID,
		UsuarioID: quem.UsuarioID})
	if err != nil {
		return aceito{}, fmt.Errorf("aceitar ação do agente interno: %w", err)
	}
	return aceito{p: p, texto: texto}, publicarDecisaoInterna(ctx, tx, EventoPropostaAceita, p)
}

// negada diz se o dono recusou a ação por falta de permissão de quem aceitou.
func negada(err error) bool {
	a, ok := errors.AsType[AcaoNegada](err)
	return ok && a.AcaoNegada()
}

// executar roda a proposta do portão pelo roteiro (spec 092) ou a ação do dono (spec 063).
func (n *Interno) executar(ctx context.Context, quem sessao.Identidade, p db.PropostasAgenteInterno) (string, error) {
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
