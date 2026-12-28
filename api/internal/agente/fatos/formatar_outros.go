package fatos

import (
	"strconv"
	"strings"
)

// Frases de recusa para quando o módulo não mandou a dele: nunca dizem o que foi recusado além da classe.
var frasesRecusa = map[string]string{
	RecusaSemPermissao:  "Sem permissão: esta consulta não está disponível para você.",
	RecusaSemInformacao: PrefixoSemInformacao + "esta consulta não trouxe resultado.",
	RecusaFalhaTecnica:  "Falha técnica: esta consulta não pôde ser feita agora.",
	RecusaDesligada:     "Indisponível: esta consulta está desligada.",
}

// recusa é a frase fixa do domínio, sem número nem dado da parte recusada.
func (f *formatador) recusa() Fato {
	t := limpo(f.e.Recusa.Frase, 400)
	if t == "" {
		t = frasesRecusa[f.e.Recusa.Classe]
	}
	if t == "" {
		t = frasesRecusa[RecusaSemPermissao]
	}
	return f.fato(FatoRecusa, t)
}

// valores diz só os nomes de cada dimensão, nunca quantos registros há em cada um. Dimensão sem nome não vira
// frase: a ausência só sai de lacuna.
func (f *formatador) valores() []Fato {
	var fs []Fato
	for _, d := range f.e.Valores {
		if len(d.Valores) == 0 {
			continue
		}
		dim := f.v.termoDe(f.v.Dimensoes, d.Nome)
		vs := juntar(d.Valores)
		quem := f.ent.em() + "s " + f.ent.Plural + " que você pode ver"
		var t string
		if len(d.Valores) == 1 {
			t = f.forma(FatoValores,
				f.naBase(quem+", "+dim.g("o único", "a única")+" "+dim.Singular+" é "+vs+"."),
				maiuscula(quem)+f.espBase()+", só aparece "+dim.o()+" "+dim.Singular+" "+vs+".")
		} else {
			t = f.forma(FatoValores,
				f.naBase(quem+", "+dim.os()+" "+dim.Plural+" são: "+vs+"."),
				maiuscula(dim.os())+" "+dim.Plural+" "+quem+f.espBase()+" são: "+vs+".")
		}
		fs = append(fs, f.fato(FatoValores, t))
	}
	return fs
}

// ambiguidade lista os candidatos que a evidência trouxe e devolve a pergunta.
func (f *formatador) ambiguidade() []Fato {
	if len(f.e.Candidatos) == 0 {
		return nil
	}
	dim := termo{Nome: Nome{Singular: "opção", Plural: "opções"}, fem: true}
	if len(f.e.Filtros) > 0 {
		dim = f.v.termoDe(f.v.Dimensoes, f.e.Filtros[0].Dimensao)
	} else if f.e.Agrupamento != "" {
		dim = f.v.termoDe(f.v.Dimensoes, f.e.Agrupamento)
	}
	cs := juntar(f.e.Candidatos)
	del := dim.g("deles", "delas")
	return []Fato{f.fato(FatoAmbiguidade, f.forma(FatoAmbiguidade,
		"Encontrei mais de "+dim.um()+" "+dim.Singular+" com esse nome: "+cs+". Qual "+del+" você quer?",
		"Há mais de "+dim.um()+" "+dim.Singular+" que corresponde ao pedido: "+cs+". Qual "+del+" você quer?"))}
}

// reconciliacao escreve o resumo por classe, cada classe e o número na mesma linha, com o rótulo que o domínio deu.
func (f *formatador) reconciliacao() []Fato {
	if len(f.e.Grupos) == 0 {
		return nil
	}
	dim := f.v.termoDe(f.v.Campos, "categoria")
	linhas := []string{f.naBase("resultado da reconciliação, por " + dim.Singular + ":")}
	for _, g := range f.e.Grupos {
		linhas = append(linhas, "- "+rotuloGrupo(g, dim)+": "+strconv.Itoa(g.Total))
	}
	return []Fato{f.fato(FatoGrupos, strings.Join(linhas, "\n"))}
}
