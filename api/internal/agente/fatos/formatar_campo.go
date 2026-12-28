package fatos

import "strconv"

// campoDoItem escreve o fato de um campo de um registro, pelo estado do campo: só nulo, lista_vazia e inexistente
// viram ausência.
// campoDoItem: a ausência sai com o ID só (sem o título, dado do cliente que pode trazer número ou injeção).
func (f *formatador) campoDoItem(id, ref, chave string, c Campo) Fato {
	nome := f.v.termoDe(f.v.Campos, chave)
	ent := f.ent.de() + " " + f.ent.Singular + " " + limpo(id, maxID)
	switch c.Estado {
	case EstadoPreenchido:
		return f.campoPreenchido(ref, ent, chave, nome, c)
	case EstadoTextoNaoData:
		t := citar(texto(c))
		return f.fato(FatoTextoNaoData, f.forma(FatoTextoNaoData,
			maiuscula(nome.o())+" "+nome.Singular+" "+ent+" veio da origem como o texto "+t+", que não é uma data.",
			maiuscula(ref)+" tem, em "+nome.Singular+", o texto "+t+", que não é uma data."))
	case EstadoNulo:
		f.cobertas[id+"|"+chave] = true
		return f.fato(FatoAusencia, f.fechar(FraseCampoVazio(f.registro(id), nomeVazio(nome))))
	case EstadoListaVazia:
		f.cobertas[id+"|"+chave] = true
		return f.fato(FatoAusencia, f.fechar(FraseCampoVazio(f.registro(id), nomeVazio(nome)), "lista vazia"))
	case EstadoInexistente:
		f.cobertas[id+"|"+chave] = true
		return f.fato(FatoAusencia, f.fechar(FraseCampoInexistente(nome.Singular, f.v.Origem), "pedido para "+f.registro(id)))
	}
	return f.fato(FatoCampo, "O campo "+nome.Singular+" "+ent+" ficou fora desta consulta.")
}

func (f *formatador) campoPreenchido(ref, ent, chave string, nome termo, c Campo) Fato {
	switch {
	case c.Instante != nil:
		d := data(*c.Instante, c.ComHora)
		tipo := FatoData
		if f.v.Prazos[chave] {
			tipo = FatoPrazo
		}
		return f.fato(tipo, f.forma(tipo,
			maiuscula(nome.o())+" "+nome.Singular+" "+ent+" é "+d+".",
			maiuscula(ref)+" tem "+nome.Singular+" em "+d+"."))
	case len(c.Lista) > 0:
		n := len(c.Lista)
		tipo := FatoListaCampo
		if f.v.Pessoas[chave] {
			tipo = FatoResponsavel
		}
		return f.fato(tipo, f.forma(FatoResponsavel,
			maiuscula(ref)+" tem "+nome.quantos(n)+": "+juntar(c.Lista)+".",
			maiuscula(nome.forma(n))+" "+ent+" ("+strconv.Itoa(n)+"): "+juntar(c.Lista)+"."))
	}
	v := limpo(texto(c), maxValor)
	return f.fato(FatoCampo, f.forma(FatoCampo,
		maiuscula(ref)+" está com "+nome.Singular+" "+v+".",
		maiuscula(ref)+" tem "+nome.Singular+" "+v+"."))
}
