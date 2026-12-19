package conhecimento

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"
)

// validarFonte confere uma fonte e soma na validação; o original ilegível vira problema, não erro.
func (s *Servico) validarFonte(ctx context.Context, tenant pgtype.UUID, f fonteAValidar, v *Validacao) error {
	ts, err := s.trechosAtivos(ctx, tenant, f.id)
	if err != nil {
		return err
	}
	original, pular, errOriginal := s.originalDe(ctx, tenant, f)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if pular {
		v.FontesPuladas++
		return nil
	}
	fv := FonteValidada{Nome: f.nome, Trechos: len(ts), Problemas: map[string]int{}}
	anotar := func(p ProblemaFragmento) {
		p.Fonte = f.nome
		fv.Problemas[p.Tipo]++
		v.Problemas[p.Tipo]++
		if len(v.Exemplos) < maxExemplosDeFragmentos {
			v.Exemplos = append(v.Exemplos, p)
		}
	}
	if errOriginal != nil {
		anotar(ProblemaFragmento{Tipo: ProblemaOriginal})
	} else {
		conferirTrechos(ts, original, f.tipo != tipoFAQ, &fv, anotar)
	}
	v.FontesConferidas, v.Trechos, v.TrechosComTarefa = v.FontesConferidas+1, v.Trechos+len(ts), v.TrechosComTarefa+comTarefa(ts)
	if len(fv.Problemas) == 0 {
		v.FontesOK++
	}
	if f.fragmentador < fragmentadorAtual {
		fv.Problemas[AvisoRefragmentar]++
		v.Problemas[AvisoRefragmentar]++
	}
	v.Fontes = append(v.Fontes, fv)
	return nil
}

// conferirTrechos aplica as regras de cada trecho e a cobertura das tarefas rotuladas do original.
func conferirTrechos(ts []trechoGravado, original string, conferirTexto bool, fv *FonteValidada, anotar func(ProblemaFragmento)) {
	normalizado := semEspacos(original)
	var comFragmento []string
	for _, t := range ts {
		if t.tarefa != "" && !slices.Contains(comFragmento, t.tarefa) {
			comFragmento = append(comFragmento, t.tarefa)
		}
		tipos, estranhos := problemasDoTrecho(t, normalizado, conferirTexto)
		for _, tipo := range tipos {
			p := ProblemaFragmento{Parte: t.posicao + 1, Tarefa: t.tarefa, Tipo: tipo, UltimaLinha: ultimaLinha(t.conteudo)}
			if tipo == ProblemaIDDeOutra {
				p.IDsEstranhos = estranhos
			}
			anotar(p)
		}
	}
	for _, id := range idsRotulados(original) {
		fv.TarefasNoOriginal++
		if slices.Contains(comFragmento, id) {
			fv.TarefasComFragmento++
			continue
		}
		anotar(ProblemaFragmento{Tarefa: id, Tipo: ProblemaSemFragmento})
	}
}

// comTarefa conta os trechos com tarefa_id.
func comTarefa(ts []trechoGravado) int {
	n := 0
	for _, t := range ts {
		if t.tarefa != "" {
			n++
		}
	}
	return n
}
