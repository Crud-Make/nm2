package painel

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/financeiro"
	"github.com/Crud-Make/nm2/api/internal/funil"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// VerEmpresarial monta o painel Empresarial do período que contém hoje em São Paulo (specs 049-A e 068). Atendente e admin
// recebem os mesmos números do escritório (item 8); tudo filtrado pelo tenant da sessão.
func VerEmpresarial(ctx context.Context, b Banco, nomes Nomes, quem sessao.Identidade, periodo string, agora time.Time) (Empresarial, error) {
	fin, err := financeiro.ResumirParaPainel(ctx, b, quem.TenantID, periodo, agora)
	if err != nil {
		return Empresarial{}, err
	}
	serie := serieDoFio(periodo, fin.Inicio, fin.Fim)
	novos, err := contatosNovos(ctx, b, quem, fin, serie)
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
		Curva: Curva{Dias: curva(fin.Curva)}, Funil: Funil{Etapas: etapas}, ProximosSeteDias: proximos(fin.ProximosSeteDias),
	}
	if err := lerComprovantesEMeta(ctx, b, quem, &p, fin, serie); err != nil {
		return Empresarial{}, err
	}
	for _, e := range etapas {
		p.Funil.EmAndamento += e.Quantidade
	}
	p.Saudacao = Saudacao{Cumprimento: cumprimento(agora), PrimeiroNome: nome, Frases: frases(p)}
	return p, nil
}

// lerComprovantesEMeta preenche a meta da curva, os comprovantes, os a conferir e as próximas parcelas (spec 068).
func lerComprovantesEMeta(ctx context.Context, b Banco, quem sessao.Identidade, p *Empresarial,
	fin financeiro.ResumoDoPainel, serie []intervalo) error {
	alvo, err := alvoDaMeta(ctx, b, quem.TenantID, p.Periodo, fin.Inicio)
	if err != nil {
		return err
	}
	p.Curva.AlvoCentavos, p.Curva.PctMeta = alvo, pctDaMeta(fin.Recebido, alvo)
	if p.Comprovantes, err = comprovantesDoPeriodo(ctx, b, quem.TenantID, serie); err != nil {
		return err
	}
	if p.AConferir, err = aConferir(ctx, b, quem.TenantID); err != nil {
		return err
	}
	p.ProximasParcelas, err = proximasParcelas(ctx, b, quem.TenantID, fin.Hoje)
	return err
}

// contatosNovos conta os do período (com fio e variação), do mês (de São Paulo) e a fila de triagem.
func contatosNovos(ctx context.Context, b Banco, quem sessao.Identidade, fin financeiro.ResumoDoPainel,
	serie []intervalo) (ContatosNovos, error) {
	fio, err := fioDeContatos(ctx, b, quem.TenantID, serie)
	if err != nil {
		return ContatosNovos{}, err
	}
	doPeriodo := fio[len(fio)-1]
	mes := time.Date(fin.Hoje.Year(), fin.Hoje.Month(), 1, 0, 0, 0, 0, time.UTC)
	doMes, err := contato.ContarNovos(ctx, b, quem.TenantID, instanteSP(mes), instanteSP(mes.AddDate(0, 1, 0)))
	if err != nil {
		return ContatosNovos{}, err
	}
	sem, err := funil.ContarSemTriagem(ctx, b, quem.TenantID)
	if err != nil {
		return ContatosNovos{}, err
	}
	return ContatosNovos{Periodo: doPeriodo, Mes: doMes, SemTriagem: sem, Variacao: variacaoDoFio(fio), Fio: fio}, nil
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
