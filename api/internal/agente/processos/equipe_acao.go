package processos

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// AcaoConcluirPrazo é o tipo da ação de marcar o prazo como cumprido.
const AcaoConcluirPrazo = "processos.concluir_prazo"

const semPermissao = "Isso não dá para fazer por aqui com o acesso desta pessoa; sugira pedir a alguém da equipe."

// ErrSemPermissao é o papel de quem aceitou abaixo do x-papel da rota.
var ErrSemPermissao error = equipe.SemPermissao{}

type dadosConcluir struct {
	ProcessoID pgtype.UUID `json:"processoId"`
	PrazoID    pgtype.UUID `json:"prazoId"`
}

// proporConcluir valida, confere o papel e resolve processo e prazo; nada grava, só guarda a ação para o cartão.
func (v *vez) proporConcluir(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	if !v.p.Quem.Papel.Alcanca(papelDaEscrita) {
		return equipe.Recusar(ctx, ch.Nome, t, semPermissao)
	}
	if v.acao != nil || equipe.JaPropos(ctx) {
		return equipe.Recusar(ctx, ch.Nome, t, "Já há uma proposta nesta resposta; a próxima vem depois da confirmação.")
	}
	var e struct{ Processo, PrazoID string }
	if !ler(ch.Entrada, &e) {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: processo é o número, o nome do cliente ou a parte contrária.")
	}
	f, recusa, err := v.resolver(ctx, e.Processo)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, falhaDeLeitura)
	}
	if recusa != "" {
		return equipe.Recusar(ctx, ch.Nome, t, recusa)
	}
	p, recusa := prazoAberto(f, e.PrazoID)
	if recusa != "" {
		return equipe.Recusar(ctx, ch.Nome, t, recusa)
	}
	dados, err := json.Marshal(dadosConcluir{ProcessoID: f.ID, PrazoID: p.ID})
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, falhaDeLeitura)
	}
	v.acao = &equipe.Acao{Tipo: AcaoConcluirPrazo, Dados: dados,
		Resumo: fmt.Sprintf("Marcar como cumprido o prazo de %s do processo %s.", data(p.DataLimite), processo.FormatarCNJ(f.NumeroCNJ))}
	equipe.Propor(ctx, v.acao)
	return equipe.Devolver(ctx, ch.Nome, t, map[string]string{"proposta": v.acao.Resumo + " A pessoa confirma no cartão."}, nil, "")
}

// prazoAberto escolhe o prazo em aberto do processo: o id dado ou o único; mais de um sem id pede qual.
func prazoAberto(f processo.Ficha, id string) (processo.Prazo, string) {
	var abertos []processo.Prazo
	for _, m := range f.LinhaDoTempo {
		if p := m.Prazo; p != nil && p.CumpridoEm.IsZero() && (id == "" || p.ID.String() == id) {
			abertos = append(abertos, *p)
		}
	}
	switch {
	case len(abertos) == 0:
		return processo.Prazo{}, "Esse processo não tem esse prazo em aberto."
	case len(abertos) > 1:
		return processo.Prazo{}, "O processo tem mais de um prazo em aberto; pergunte qual, pela data limite, e mande o prazoId."
	}
	return abertos[0], ""
}

// ExecutarAcao roda a ação aceita com a identidade de quem aceitou: valida e confere o papel de novo antes de gravar.
func (e *Equipe) ExecutarAcao(ctx context.Context, quem sessao.Identidade, ac equipe.Acao) (string, error) {
	switch ac.Tipo {
	case AcaoConcluirPrazo:
		return e.executarConcluir(ctx, quem, ac)
	case AcaoAnexarCalculo:
		return e.executarAnexar(ctx, quem, ac)
	case AcaoRelatorio:
		return e.executarRelatorio(ctx, quem, ac)
	}
	return "", fmt.Errorf("processos: ação desconhecida %q", ac.Tipo)
}

func (e *Equipe) executarConcluir(ctx context.Context, quem sessao.Identidade, ac equipe.Acao) (string, error) {
	if !quem.Papel.Alcanca(papelDaEscrita) {
		return "", ErrSemPermissao
	}
	var d dadosConcluir
	if err := json.Unmarshal(ac.Dados, &d); err != nil {
		return "", fmt.Errorf("ler ação %s: %w", ac.Tipo, err)
	}
	f, err := processo.VerFicha(ctx, e.pool, quem.TenantID, d.ProcessoID)
	if err != nil {
		return "", fmt.Errorf("ver processo da ação: %w", err)
	}
	if _, recusa := prazoAberto(f, d.PrazoID.String()); recusa != "" {
		return "", processo.ErrNaoEncontrada
	}
	p, err := processo.CumprirPrazo(ctx, e.pool, quem.TenantID, d.PrazoID)
	if err != nil {
		return "", fmt.Errorf("cumprir prazo: %w", err)
	}
	return fmt.Sprintf("Prazo de %s do processo %s marcado como cumprido.", data(p.DataLimite), processo.FormatarCNJ(f.NumeroCNJ)), nil
}
