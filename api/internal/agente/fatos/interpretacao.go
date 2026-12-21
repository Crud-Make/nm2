package fatos

import "slices"

// modelos são os nomes aceitos no esquema do responder, na ordem do enum.
var modelos = []string{ModeloConcentracao, ModeloEquilibrio, ModeloRedistribuir, ModeloPreencherCampo, ModeloAcompanharPrazo}

// interpretar escreve a frase do modelo a partir da evidência Fonte, ou devolve o motivo curto da omissão. O modelo
// só escolhe; a pré-condição é conferida aqui contra a evidência, e o texto é todo do código, terminado no [n] dela.
func interpretar(i Interpretacao, e Evidencia, v Vocabulario) (linha, motivo string) {
	if e.Recusa != nil || e.Tipo == TipoRecusa {
		return "", "recusa"
	}
	var corpo string
	switch i.Modelo {
	case ModeloConcentracao:
		corpo, motivo = concentracao(e, v)
	case ModeloEquilibrio:
		corpo, motivo = equilibrio(e, v)
	case ModeloRedistribuir:
		corpo, motivo = redistribuir(e, v)
	case ModeloPreencherCampo:
		corpo, motivo = preencherCampo(i, e, v)
	case ModeloAcompanharPrazo:
		corpo, motivo = acompanharPrazo(i, e, v)
	default:
		return "", "modelo"
	}
	if motivo != "" {
		return "", motivo
	}
	return marcarFonte(corpo+".", e.N), ""
}

// gruposValidos: os grupos de uma contagem agrupada que contam (sem o grupo especial e sem total zero).
func gruposValidos(e Evidencia) ([]Grupo, string) {
	if e.Tipo != TipoContagem || e.Agrupamento == "" {
		return nil, "sem_agrupamento"
	}
	var gs []Grupo
	for _, g := range e.Grupos {
		if g.Especial == "" && g.Total > 0 {
			gs = append(gs, g)
		}
	}
	if len(gs) < 2 {
		return nil, "grupos"
	}
	return gs, ""
}

// maioria: o grupo maior que a soma de todos os outros grupos válidos (empate não tem maioria).
func maioria(e Evidencia) (Grupo, string) {
	gs, motivo := gruposValidos(e)
	if motivo != "" {
		return Grupo{}, motivo
	}
	maior := slices.MaxFunc(gs, func(a, b Grupo) int { return a.Total - b.Total })
	resto := -maior.Total
	for _, g := range gs {
		resto += g.Total
	}
	if maior.Total <= resto {
		return Grupo{}, "sem_maioria"
	}
	return maior, ""
}

func concentracao(e Evidencia, v Vocabulario) (string, string) {
	g, motivo := maioria(e)
	if motivo != "" {
		return "", motivo
	}
	ent := v.entidade(e.Entidade)
	return RotuloLeitura + " a maior parte d" + ent.os() + " " + ent.Plural + " desta contagem está no grupo " +
		limpo(g.Rotulo, maxValor), ""
}

func equilibrio(e Evidencia, v Vocabulario) (string, string) {
	gs, motivo := gruposValidos(e)
	if motivo != "" {
		return "", motivo
	}
	if slices.ContainsFunc(gs, func(g Grupo) bool { return g.Total != gs[0].Total }) {
		return "", "desiguais"
	}
	ent := v.entidade(e.Entidade)
	return RotuloLeitura + " " + ent.os() + " " + ent.Plural + " desta contagem estão " +
		ent.g("divididos", "divididas") + " por igual entre os grupos", ""
}

func redistribuir(e Evidencia, v Vocabulario) (string, string) {
	g, motivo := maioria(e)
	if motivo != "" {
		return "", motivo
	}
	if !v.Pessoas[e.Agrupamento] {
		return "", "nao_pessoa"
	}
	return RotuloSugestao + " vale avaliar se parte da carga de " + limpo(g.Rotulo, maxValor) +
		" pode ser redistribuída", ""
}

// campoDoItem acha o item Registro numa lista e devolve o campo Campo dele (zero quando o item não o tem).
func campoDoItem(i Interpretacao, e Evidencia) (Campo, string) {
	if e.Tipo != TipoLista {
		return Campo{}, "sem_lista"
	}
	k := slices.IndexFunc(e.Itens, func(it Item) bool { return i.Registro != "" && it.ID == i.Registro })
	if k < 0 {
		return Campo{}, "registro"
	}
	return e.Itens[k].Campos[i.Campo], ""
}

func preencherCampo(i Interpretacao, e Evidencia, v Vocabulario) (string, string) {
	c, motivo := campoDoItem(i, e)
	if motivo != "" {
		return "", motivo
	}
	if _, ok := v.Campos[i.Campo]; !ok {
		return "", "campo"
	}
	lacuna := slices.ContainsFunc(e.Lacunas, func(l Lacuna) bool {
		return l.Classe == LacunaCampoVazio && l.ID == i.Registro && l.Campo == i.Campo
	})
	if c.Estado != EstadoNulo && c.Estado != EstadoListaVazia && !lacuna {
		return "", "nao_vazio"
	}
	return RotuloSugestao + " vale preencher " + doItem(i, e, v), ""
}

func acompanharPrazo(i Interpretacao, e Evidencia, v Vocabulario) (string, string) {
	c, motivo := campoDoItem(i, e)
	if motivo != "" {
		return "", motivo
	}
	if !v.Prazos[i.Campo] {
		return "", "campo"
	}
	if c.Estado != EstadoPreenchido || c.Instante == nil {
		return "", "sem_data"
	}
	return RotuloSugestao + " vale acompanhar " + doItem(i, e, v), ""
}

// doItem escreve "o prazo da tarefa T-1", com a concordância do vocabulário e o ID limpo como na lista.
func doItem(i Interpretacao, e Evidencia, v Vocabulario) string {
	c := v.termoDe(v.Campos, i.Campo)
	ent := v.entidade(e.Entidade)
	return c.o() + " " + c.Singular + " " + ent.de() + " " + ent.Singular + " " + limpo(i.Registro, maxID)
}
