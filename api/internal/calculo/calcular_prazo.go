package calculo

import (
	"fmt"
	"time"
)

const (
	avisoCorridos = "Contagem em dias corridos. Confira se o prazo é mesmo de direito material — prazo processual conta " +
		"em dias úteis (CPC art. 219). A suspensão de 20/12 a 20/01 (CPC art. 220) não se aplica a ele."
	avisoCalendario = "O resultado depende do calendário do tribunal. Feriados locais e suspensões próprias da comarca " +
		"precisam ser informados para o cálculo fechar."
	avisoLitisconsortes = "O prazo em dobro do art. 229 não se aplica: o §2º afasta o benefício quando o processo é " +
		"eletrônico. Contado em prazo simples."
)

// CalcularPrazo conta o prazo processual (spec 035, B1-B11). Função pura: mesma entrada, mesmo resultado.
func CalcularPrazo(e EntradaPrazo) (ResultadoPrazo, error) {
	if err := validarPrazo(e); err != nil {
		return ResultadoPrazo{}, err
	}
	if !e.EmDiasUteis {
		e.Calendario.Suspensao = false // o art. 220 só suspende prazo processual
	}
	cal := e.Calendario
	r := ResultadoPrazo{DiasPulados: []DiaPulado{}, Avisos: []string{}}
	termo := termoInicial(e, &r)
	primeiro, fundamento := termo.AddDate(0, 0, 1), "CC art. 132 — exclui o dia do começo; o dia seguinte já conta, útil ou não"
	if e.EmDiasUteis {
		primeiro, fundamento = cal.ProximoUtil(primeiro), "CPC art. 224 — exclui o dia do começo"
	}
	r.Passos = append(r.Passos, Passo{"Início da contagem", comSemana(primeiro), fundamento})
	r.DiasAplicados = diasComDobro(e, &r)
	bruto := contar(e, primeiro, &r)
	venc := cal.ProximoUtil(bruto)
	if !venc.Equal(bruto) {
		r.Passos = append(r.Passos, Passo{"Vencimento adiado", bruto.Format("02/01/2006") + " → " + venc.Format("02/01/2006"),
			"CPC art. 224, §1º — vencimento em dia sem expediente vai para o próximo dia útil"})
	}
	r.Passos = append(r.Passos, Passo{Rotulo: "Vencimento", Valor: comSemana(venc)})
	if !e.EmDiasUteis {
		r.Avisos = append(r.Avisos, avisoCorridos)
	}
	r.Avisos = append(r.Avisos, avisoCalendario)
	r.TermoInicial, r.PrimeiroDiaContado, r.Vencimento = iso(termo), iso(primeiro), iso(venc)
	return r, nil
}

// termoInicial: no DJEN pela disponibilização, a publicação é o próximo dia útil (CPC 224 §2º); nas outras formas a
// data digitada já é o termo inicial, e o passo a passo diz isso (spec 035, item 11).
func termoInicial(e EntradaPrazo, r *ResultadoPrazo) time.Time {
	r.Passos = append(r.Passos, Passo{Rotulo: nomeDaForma[e.Forma], Valor: comSemana(e.Data)})
	if e.Forma != "djen_disponibilizacao" {
		r.Passos = append(r.Passos, Passo{Rotulo: "Termo inicial", Valor: comSemana(e.Data),
			Fundamento: "a data informada é o termo inicial"})
		return e.Data
	}
	cal := e.Calendario
	cal.Suspensao = false // o art. 220 suspende a contagem, não a publicação
	pub := cal.ProximoUtil(e.Data.AddDate(0, 0, 1))
	r.Passos = append(r.Passos, Passo{"Data da publicação", comSemana(pub),
		"CPC art. 224, §2º — primeiro dia útil após a disponibilização"})
	return pub
}

// diasComDobro aplica o dobro (B3); litisconsortes em processo eletrônico ficam simples, com aviso.
func diasComDobro(e EntradaPrazo, r *ResultadoPrazo) int {
	if e.Beneficio == "nenhum" {
		return e.Dias
	}
	if e.Beneficio == "litisconsortes" && e.ProcessoEletronico {
		r.Avisos = append(r.Avisos, avisoLitisconsortes)
		return e.Dias
	}
	dobro := e.Dias * 2
	r.Passos = append(r.Passos, Passo{"Prazo em dobro", fmt.Sprintf("%d → %d dias", e.Dias, dobro), fundamentoDoDobro[e.Beneficio]})
	return dobro
}

// contar devolve o último dia da contagem, antes de protrair (B4): em dias úteis o primeiro dia já conta e os dias
// sem expediente no caminho vão para diasPulados; corrido conta tudo.
func contar(e EntradaPrazo, primeiro time.Time, r *ResultadoPrazo) time.Time {
	n := r.DiasAplicados
	if !e.EmDiasUteis {
		r.Passos = append(r.Passos, Passo{"Contagem", fmt.Sprintf("%d dias corridos", n), "Prazo de direito material — não se aplica o art. 219"})
		return primeiro.AddDate(0, 0, n-1)
	}
	d := primeiro
	for contados := 1; contados < n; {
		d = d.AddDate(0, 0, 1)
		f, sem := e.Calendario.SemExpediente(d)
		if !sem {
			contados++
			continue
		}
		r.DiasPulados = append(r.DiasPulados, DiaPulado{Data: iso(d), Nome: nomeDoPulado(f.Nome)})
	}
	r.Passos = append(r.Passos, Passo{"Contagem", fmt.Sprintf("%d dias úteis", n), "CPC art. 219 — computam-se somente os dias úteis"})
	return d
}

func nomeDoPulado(nome string) string {
	if nome == "" {
		return "Fim de semana"
	}
	return nome
}
