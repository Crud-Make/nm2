package fatos

// PrefixoSemInformacao abre toda frase de ausência.
const PrefixoSemInformacao = "Sem informação: "

// lacunas escreve as ausências que o módulo provou e que nenhum campo do item já disse. Classe desconhecida não
// vira frase: sem a classe, não há ausência provada.
func (f *formatador) lacunas() []Fato {
	var fs []Fato
	for _, l := range f.e.Lacunas {
		if f.cobertas[l.ID+"|"+l.Campo] {
			continue
		}
		if t := f.lacuna(l); t != "" {
			fs = append(fs, f.fato(FatoAusencia, t))
		}
	}
	return fs
}

// lacuna escreve a frase fixa da classe (frases.go) com o nome curto da base no fim.
func (f *formatador) lacuna(l Lacuna) string {
	ref := f.registro(l.ID)
	switch l.Classe {
	case LacunaCampoVazio:
		return f.fechar(FraseCampoVazio(ref, "o campo "+f.v.termoDe(f.v.Campos, l.Campo).Singular))
	case LacunaCampoInexistente:
		c := f.v.termoDe(f.v.Campos, l.Campo).Singular
		if l.ID != "" {
			return f.fechar(FraseCampoInexistente(c, f.v.Origem), "pedido para "+ref)
		}
		return f.fechar(FraseCampoInexistente(c, f.v.Origem))
	case LacunaNaoLocalizado:
		// Inexistente e restrito saem com a mesma frase: a resposta não revela que o registro existe.
		return f.fechar(FraseNaoLocalizado(ref, f.ent.fem))
	case LacunaValorInexistente:
		d := f.v.termoDe(f.v.Dimensoes, l.Campo)
		v := limpo(l.Valor, maxValor)
		return f.fechar(PrefixoSemInformacao + f.forma(l.Classe,
			"não há "+d.Singular+" "+v+" entre "+f.ent.os()+" "+f.ent.Plural+".",
			d.Singular+" "+v+" não aparece entre "+f.ent.os()+" "+f.ent.Plural+"."))
	}
	return ""
}
