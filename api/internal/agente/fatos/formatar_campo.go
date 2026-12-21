package fatos

import (
	"strconv"
	"strings"
)

// campoDoItem escreve o fato de um campo de um registro, pelo estado do campo: só nulo, lista_vazia e inexistente
// viram ausência.
func (f *formatador) campoDoItem(id, ref, chave string, c Campo) Fato {
	nome := f.v.termoDe(f.v.Campos, chave)
	ent := f.ent.de() + " " + f.ent.Singular + " " + limpo(id, maxID)
	switch c.Estado {
	case EstadoPreenchido:
		return f.campoPreenchido(ref, ent, nome, c)
	case EstadoTextoNaoData:
		t := citar(texto(c))
		return f.fato(FatoTextoNaoData, f.forma(FatoTextoNaoData,
			maiuscula(nome.o())+" "+nome.Singular+" "+ent+" veio da origem como o texto "+t+", que não é uma data.",
			maiuscula(ref)+" tem, em "+nome.Singular+", o texto "+t+", que não é uma data."))
	case EstadoNulo:
		f.cobertas[id+"|"+chave] = true
		return f.fato(FatoAusencia, f.semInformacao(ref+" não tem "+nome.Singular+" "+nome.g("preenchido", "preenchida")+"."))
	case EstadoListaVazia:
		f.cobertas[id+"|"+chave] = true
		return f.fato(FatoAusencia, f.semInformacao(ref+" não tem "+nome.Singular+" (a lista está vazia)."))
	case EstadoInexistente:
		f.cobertas[id+"|"+chave] = true
		return f.fato(FatoAusencia, f.semInformacao("o campo "+nome.Singular+" não existe "+ent+"."))
	}
	return f.fato(FatoCampo, "O campo "+nome.Singular+" "+ent+" ficou fora desta consulta.")
}

func (f *formatador) campoPreenchido(ref, ent string, nome termo, c Campo) Fato {
	switch {
	case c.Instante != nil:
		d := data(*c.Instante, c.ComHora)
		tipo := FatoData
		if strings.HasPrefix(nome.Singular, "prazo") {
			tipo = FatoPrazo
		}
		return f.fato(tipo, f.forma(tipo,
			maiuscula(nome.o())+" "+nome.Singular+" "+ent+" é "+d+".",
			maiuscula(ref)+" tem "+nome.Singular+" em "+d+"."))
	case len(c.Lista) > 0:
		n := len(c.Lista)
		return f.fato(FatoResponsavel, f.forma(FatoResponsavel,
			maiuscula(ref)+" tem "+nome.quantos(n)+": "+juntar(c.Lista)+".",
			maiuscula(nome.forma(n))+" "+ent+" ("+strconv.Itoa(n)+"): "+juntar(c.Lista)+"."))
	}
	v := limpo(texto(c), maxValor)
	return f.fato(FatoCampo, f.forma(FatoCampo,
		maiuscula(ref)+" está com "+nome.Singular+" "+v+".",
		maiuscula(ref)+" tem "+nome.Singular+" "+v+"."))
}
