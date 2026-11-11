package painel

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/financeiro"
	"github.com/Crud-Make/nm2/back/internal/funil"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// VerEmpresarial monta o painel Empresarial do período que contém hoje em São Paulo (spec 049-A). Atendente e admin
// recebem os mesmos números do escritório (item 8); tudo filtrado pelo tenant da sessão.
func VerEmpresarial(ctx context.Context, b Banco, nomes Nomes, quem sessao.Identidade, periodo string, agora time.Time) (Empresarial, error) {
	fin, err := financeiro.ResumirParaPainel(ctx, b, quem.TenantID, periodo, agora)
	if err != nil {
		return Empresarial{}, err
	}
	novos, err := contatosNovos(ctx, b, quem, fin)
	if err != nil {
		return Empresarial{}, err
	}
	etapas, err := funil.ContagemPorEtapa(ctx, b, quem.TenantID)
	if err != nil {
		return Empresarial{}, err
	}
	nome, err := primeiroNome(ctx, nomes, quem)
	if err != nil {
		return Empresarial{}, err
	}
	p := Empresarial{
		Periodo: periodo, Inicio: data(fin.Inicio), Fim: data(fin.Fim), Hoje: data(fin.Hoje),
		Entrou:        Entrou{Centavos: fin.Recebido, Variacao: fin.Variacao, Fio: fin.Fio},
		ContatosNovos: novos, EmAtraso: EmAtraso{Centavos: fin.AtrasoCentavos, Parcelas: fin.AtrasoParcelas},
		Curva: Curva{Dias: curva(fin.Curva)}, Funil: Funil{Etapas: etapas},
		AConferir: []AConferir{}, ProximosSeteDias: proximos(fin.ProximosSeteDias),
	}
	for _, e := range etapas {
		p.Funil.EmAndamento += e.Quantidade
	}
	p.Saudacao = Saudacao{Cumprimento: cumprimento(agora), PrimeiroNome: nome, Frases: frases(p)}
	return p, nil
}

// contatosNovos conta os do período e do mês (de São Paulo) e a fila de triagem.
func contatosNovos(ctx context.Context, b Banco, quem sessao.Identidade, fin financeiro.ResumoDoPainel) (ContatosNovos, error) {
	de, ate := instanteSP(fin.Inicio), instanteSP(fin.Fim.AddDate(0, 0, 1))
	doPeriodo, err := contato.ContarNovos(ctx, b, quem.TenantID, de, ate)
	if err != nil {
		return ContatosNovos{}, err
	}
	mes := time.Date(fin.Hoje.Year(), fin.Hoje.Month(), 1, 0, 0, 0, 0, time.UTC)
	doMes, err := contato.ContarNovos(ctx, b, quem.TenantID, instanteSP(mes), instanteSP(mes.AddDate(0, 1, 0)))
	if err != nil {
		return ContatosNovos{}, err
	}
	sem, err := funil.ContarSemTriagem(ctx, b, quem.TenantID)
	if err != nil {
		return ContatosNovos{}, err
	}
	return ContatosNovos{Periodo: doPeriodo, Mes: doMes, SemTriagem: sem}, nil
}

func primeiroNome(ctx context.Context, nomes Nomes, quem sessao.Identidade) (*string, error) {
	m, err := nomes(ctx, quem.TenantID, []pgtype.UUID{quem.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("nome do usuário: %w", err)
	}
	return primeiraPalavra(m[quem.UsuarioID]), nil
}

func curva(dias []financeiro.DiaDaCurva) []DiaDaCurva {
	out := make([]DiaDaCurva, len(dias))
	for i, d := range dias {
		out[i] = DiaDaCurva{Data: data(d.Data), Acumulado: d.Acumulado, Anterior: d.Anterior}
	}
	return out
}

func proximos(dias []financeiro.DiaAReceber) []DiaAReceber {
	out := make([]DiaAReceber, len(dias))
	for i, d := range dias {
		out[i] = DiaAReceber{Data: data(d.Data), Centavos: d.Centavos, Parcelas: d.Parcelas}
	}
	return out
}

func data(t time.Time) string { return t.Format(time.DateOnly) }
