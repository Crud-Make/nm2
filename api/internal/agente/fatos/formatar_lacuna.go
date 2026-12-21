package fatos

// PrefixoSemInformacao abre toda frase de ausência.
const PrefixoSemInformacao = "Sem informação: "

// semInformacao abre a ausência pela classe e pela base: toda ausência diz onde se procurou.
func (f *formatador) semInformacao(frase string) string {
	if b := f.base(); b != "" {
		return PrefixoSemInformacao + b + ", " + frase
	}
	return PrefixoSemInformacao + frase
}

// lacunas escreve as ausências que o módulo provou e que nenhum campo do item já disse. Classe desconhecida não
// vira frase: sem a classe, não há ausência provada.
func (f *formatador) lacunas() []Fato {
	var fs []Fato
	for _, l := range f.e.Lacunas {
		if f.cobertas[l.ID+"|"+l.Campo] {
			continue
		}
		if t := f.lacuna(l); t != "" {
			fs = append(fs, f.fato(FatoAusencia, f.semInformacao(t)))
		}
	}
	return fs
}

func (f *formatador) lacuna(l Lacuna) string {
	ref := f.registro(l.ID)
	switch l.Classe {
	case LacunaCampoVazio:
		c := f.v.termoDe(f.v.Campos, l.Campo)
		if l.ID == "" {
			return f.forma(l.Classe, "o campo "+c.Singular+" está vazio.", "o campo "+c.Singular+" veio vazio.")
		}
		return f.forma(l.Classe,
			ref+" não tem "+c.Singular+" "+c.g("preenchido", "preenchida")+".",
			ref+" está sem "+c.Singular+" "+c.g("preenchido", "preenchida")+".")
	case LacunaCampoInexistente:
		c := f.v.termoDe(f.v.Campos, l.Campo)
		t := f.forma(l.Classe,
			"o campo "+c.Singular+" não existe "+f.ent.em()+"s "+f.ent.Plural,
			"não existe o campo "+c.Singular+" "+f.ent.em()+"s "+f.ent.Plural)
		if l.ID != "" {
			t += " (pedido para " + ref + ")"
		}
		return t + "."
	case LacunaNaoLocalizado:
		// Inexistente e restrito saem com a mesma frase: a resposta não revela que o registro existe.
		loc := f.ent.g("localizado", "localizada")
		return f.forma(l.Classe,
			ref+" não foi "+loc+" entre "+f.ent.os()+" "+f.ent.Plural+" que você pode ver.",
			"não encontrei "+ref+" entre "+f.ent.os()+" "+f.ent.Plural+" que você pode ver.")
	case LacunaValorInexistente:
		d := f.v.termoDe(f.v.Dimensoes, l.Campo)
		v := limpo(l.Valor, maxValor)
		return f.forma(l.Classe,
			"não há "+d.Singular+" "+v+" entre "+f.ent.os()+" "+f.ent.Plural+".",
			d.Singular+" "+v+" não aparece entre "+f.ent.os()+" "+f.ent.Plural+".")
	}
	return ""
}
