package processos

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/periodo"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

const (
	prazosPorPagina = 30   // do pedido com filtro; sem ele valem os dois grupos de prazosPorGrupo (spec 116)
	runasNaVoz      = 2800 // a voz corta em 3000 (caco.VozAoVivo.Executar), já com o delimitador <conteudo>
)

// filtroDePrazos é a entrada de ler_prazos_em_aberto; os dias são AAAA-MM-DD.
type filtroDePrazos struct {
	Responsavel, De, Ate string
	APartirDe            int
}

// prazosDoFiltro lê todos os prazos em aberto e fica com os da pessoa e do período; os que ainda vão vencer vêm primeiro.
func (v *vez) prazosDoFiltro(ctx context.Context, f filtroDePrazos) (out PrazosLidos, recusa string, err error) {
	dias, recusa := periodo.Ler(f.De, f.Ate)
	if recusa == "" && f.APartirDe < 0 {
		recusa = "aPartirDe é a posição do primeiro prazo, a partir de 1."
	}
	if recusa != "" {
		return out, recusa, nil
	}
	quem, recusa, err := v.e.acharPessoa(ctx, v.p.Quem, f.Responsavel)
	if recusa != "" || err != nil {
		return out, recusa, err
	}
	ps, _, err := processo.PrazosEmAbertoAte(ctx, v.e.pool, v.p.Quem.TenantID, semLimite(v.p.Agora))
	if err != nil {
		return out, "", err
	}
	var donos map[pgtype.UUID][]pgtype.UUID
	if quem.ID.Valid {
		if donos, err = processo.Responsaveis(ctx, v.e.pool, v.p.Quem.TenantID); err != nil {
			return out, "", err
		}
	}
	depois, _ := doFiltro(slices.Clone(ps), dias.FimDeSemanaDepois(), quem.ID, donos)
	ps, semDono := doFiltro(ps, dias, quem.ID, donos)
	hoje := processo.HojeSP(v.p.Agora)
	out = PrazosLidos{Responsavel: quem.Nome, Total: len(ps), Vencidos: vencidos(ps, hoje), SemResponsavel: semDono, Prazos: []PrazoLido{}}
	if !dias.Vazio() {
		out.Periodo = dias.String()
	}
	if len(depois) > 0 {
		out.Periodo += "; " + periodo.AvisoDoFimDeSemana(len(depois))
	}
	out.antes = min(max(f.APartirDe-1, 0), out.Total)
	for _, p := range slices.Concat(ps[out.Vencidos:], ps[:out.Vencidos])[out.antes:] {
		out.Prazos = append(out.Prazos, novoPrazoLido(p, hoje))
	}
	return out.cortar(prazosPorPagina), "", nil
}

// doFiltro fica com os prazos do período e, se vier, da pessoa; aí semDono conta os de processo por que ninguém responde.
func doFiltro(ps []processo.PrazoAte, dias periodo.Dias, pessoa pgtype.UUID, donos map[pgtype.UUID][]pgtype.UUID) (ficam []processo.PrazoAte, semDono int) {
	ficam = slices.DeleteFunc(ps, func(p processo.PrazoAte) bool {
		if !dias.TemDia(p.DataLimite) || !pessoa.Valid {
			return !dias.TemDia(p.DataLimite)
		}
		if len(donos[p.ProcessoID]) == 0 {
			semDono++
		}
		return !slices.Contains(donos[p.ProcessoID], pessoa)
	})
	return ficam, semDono
}

// acharPessoa acha na equipe quem o pedido citou; a recusa lista os nomes, como a da operação do painel.
func (e *Equipe) acharPessoa(ctx context.Context, quem sessao.Identidade, nome string) (_ usuario.Pessoa, recusa string, err error) {
	nome = strings.ToLower(strings.TrimSpace(nome))
	if nome == "" || nome == "todos" {
		return usuario.Pessoa{}, "", nil
	}
	if e.pessoas == nil {
		return usuario.Pessoa{}, "", errors.New("processos: a lista da equipe não foi ligada")
	}
	equipe, err := e.pessoas(ctx, quem.TenantID)
	if err != nil {
		return usuario.Pessoa{}, "", err
	}
	achadas := usuario.PorNome(equipe, nome)
	if nome == "eu" {
		achadas = slices.DeleteFunc(slices.Clone(equipe), func(p usuario.Pessoa) bool { return p.ID != quem.UsuarioID })
	}
	switch len(achadas) {
	case 0:
		return usuario.Pessoa{}, "Não achei essa pessoa na equipe. A equipe é: " + nomesDe(equipe) + ".", nil
	case 1:
		return achadas[0], "", nil
	}
	return usuario.Pessoa{}, "Mais de uma pessoa tem esse nome; pergunte qual: " + nomesDe(achadas) + ".", nil
}

func nomesDe(ps []usuario.Pessoa) string {
	nomes := make([]string, len(ps))
	for i, p := range ps {
		nomes[i] = p.Nome
	}
	return strings.Join(nomes, ", ")
}

// cortar fica com os n primeiros prazos e diz a posição do que vem depois deles.
func (l PrazosLidos) cortar(n int) PrazosLidos {
	l.Prazos = l.Prazos[:min(len(l.Prazos), n)]
	ditos := l.antes + len(l.Prazos)
	if l.TemMais, l.ContinuaEm = ditos < l.Total, 0; l.TemMais {
		l.ContinuaEm = ditos + 1
	}
	return l
}

// caber tira prazos do fim até a resposta inteira caber na fala; o primeiro fica sempre, senão a lista não andaria.
func (l PrazosLidos) caber() PrazosLidos {
	for n := len(l.Prazos); n > 1; n-- {
		l = l.cortar(n)
		if b, err := json.Marshal(l); err != nil || utf8.RuneCount(b) <= runasNaVoz {
			return l
		}
	}
	return l.cortar(1)
}
