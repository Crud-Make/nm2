package pesquisas

import (
	"slices"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/jurisprudencia"
	"github.com/Crud-Make/nm2/api/internal/agente/leis"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// deTribunal são as ferramentas do Caco que consultam julgado ou lei: a direção as vê junto das pesquisas (spec 116, item 14).
func deTribunal() []string {
	return append(nomesDe(jurisprudencia.Ferramentas), nomesDe(leis.Ferramentas)...)
}

func nomesDe(fs []ia.Ferramenta) []string {
	nomes := make([]string, len(fs))
	for i, f := range fs {
		nomes[i] = f.Nome
	}
	return nomes
}

// OQueSaiu diz onde a consulta registrada a julgado ou a lei procurou e o quê; vazio nas outras ferramentas.
func OQueSaiu(ferramenta string, e equipe.Envio) (onde, tema string) {
	switch {
	case slices.Contains(nomesDe(jurisprudencia.Ferramentas), ferramenta):
		onde, tema = jurisprudencia.ParaADirecao(ferramenta, e)
	case slices.Contains(nomesDe(leis.Ferramentas), ferramenta):
		onde, tema = leis.Onde, leis.ParaADirecao(e)
	}
	return onde, noTamanho(tema)
}

// completar põe na linha o que o registro das ferramentas guardou da consulta. A vazia não é falha, e a que a resposta de outra área
// encerrou saiu, mas ninguém leu o que voltou. O servidor é nosso: sem custo.
func (p *Pesquisa) completar(l db.ListarPesquisasWebRow) {
	e, _ := equipe.LerParametros(l.Parametros)
	p.Onde, p.Tema = OQueSaiu(l.Ferramenta, e)
	if e.DurMs != nil {
		p.DurMs = *e.DurMs
	}
	switch {
	case l.Resultado == equipe.ResultadoErro:
		p.Resultado = Falhou
	case e.Vazia:
		p.Resultado = SemFonte
	case l.Resultado == equipe.ResultadoOk && l.Itens == 0:
		p.Resultado = Iniciada
	}
}
