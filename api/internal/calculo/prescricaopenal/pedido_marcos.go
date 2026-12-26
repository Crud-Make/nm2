package prescricaopenal

import (
	"fmt"
	"slices"
	"time"
)

// lerMarcos lê as datas dos marcos; cada uma precisa estar entre o fato e a data de referência.
func lerMarcos(p *pedido, f formulario) error {
	campos := []struct {
		chave, valor string
		destino      *time.Time
	}{
		{"dataPropositura", f.DataPropositura, &p.propositura},
		{"dataRecebimentoDenuncia", f.DataRecebimentoDenuncia, &p.recebimento},
		{"dataPronuncia", f.DataPronuncia, &p.pronuncia},
		{"dataConfirmacaoPronuncia", f.DataConfirmacaoPronuncia, &p.confirmacao},
		{"dataSentenca", f.DataSentenca, &p.sentenca},
		{"dataAcordao", f.DataAcordao, &p.acordao},
		{"dataTransitoAcusacao", f.DataTransitoAcusacao, &p.transitoAcus},
		{"dataTransitoAmbas", f.DataTransitoAmbas, &p.transitoAmb},
		{"dataInicioCumprimento", f.DataInicioCumprimento, &p.inicioCumpr},
		{"dataInterrupcaoExecucao", f.DataInterrupcaoExecucao, &p.interrupcao},
		{"dataContinuacaoCumprimento", f.DataContinuacaoCumprimento, &p.continuacao},
		{"dataReincidencia", f.DataReincidencia, &p.reincidencia},
	}
	for _, c := range campos {
		if c.chave == "dataPropositura" && p.tipoFato != contraMenor {
			continue
		}
		d, err := dataEm(c.chave, c.valor)
		switch {
		case err != nil:
			return err
		case d.IsZero():
			continue
		case d.Before(p.fato):
			return erro(c.chave, "antes do fato")
		case d.After(p.referencia):
			return erro(c.chave, "depois da data de referência")
		}
		*c.destino = d
	}
	return nil
}

// regraDeOrdem: o marco "depois" exige o "antes" informado e não pode vir antes dele.
type regraDeOrdem struct {
	campo, exigido string
	depois, antes  time.Time
	estrito        bool
}

// validarMarcos confere a ordem do processo e da execução e a pena que cada espécie pede.
func validarMarcos(p pedido) error {
	cond := primeiraCondenacao(p)
	regras := []regraDeOrdem{
		{"dataPronuncia", "dataRecebimentoDenuncia", p.pronuncia, p.recebimento, false},
		{"dataConfirmacaoPronuncia", "dataPronuncia", p.confirmacao, p.pronuncia, false},
		{"dataSentenca", "dataRecebimentoDenuncia", p.sentenca, ultimoNaoZero(p.recebimento, p.pronuncia, p.confirmacao), false},
		{"dataAcordao", "dataRecebimentoDenuncia", p.acordao, ultimoNaoZero(p.recebimento, p.confirmacao, p.sentenca), false},
		{"dataTransitoAcusacao", "dataSentenca", p.transitoAcus, cond, false},
		{"dataTransitoAmbas", "dataSentenca", p.transitoAmb, ultimoNaoZero(p.transitoAcus, p.sentenca, p.acordao), false},
		{"dataInicioCumprimento", "dataTransitoAcusacao", p.inicioCumpr, ultimoNaoZero(p.transitoAcus, p.transitoAmb), false},
		{"dataInterrupcaoExecucao", "dataInicioCumprimento", p.interrupcao, p.inicioCumpr, true},
		{"dataContinuacaoCumprimento", "dataInterrupcaoExecucao", p.continuacao, p.interrupcao, true},
	}
	for _, r := range regras {
		if err := r.conferir(); err != nil {
			return err
		}
	}
	if !cond.IsZero() && p.aplicada.vazia() {
		return erro("penaAplicadaAnos", "obrigatório com sentença ou acórdão condenatório")
	}
	if !p.interrupcao.IsZero() && p.restante.vazia() {
		return erro("penaRestanteAnos", "obrigatório com fuga ou revogação (CP art. 113)")
	}
	return nil
}

func (r regraDeOrdem) conferir() error {
	switch {
	case r.depois.IsZero():
		return nil
	case r.antes.IsZero():
		return erro(r.campo, "informe antes "+r.exigido)
	case r.depois.Before(r.antes) || (r.estrito && r.depois.Equal(r.antes)):
		return erro(r.campo, "fora da ordem: antes de "+r.exigido)
	}
	return nil
}

// primeiraCondenacao é a sentença ou, sem ela, o acórdão condenatório: fixa a pena aplicada.
func primeiraCondenacao(p pedido) time.Time { return ultimoNaoZero(p.acordao, p.sentenca) }

// ultimoNaoZero devolve a última data informada na ordem dada (a mais à direita que não é zero).
func ultimoNaoZero(ds ...time.Time) time.Time {
	var out time.Time
	for _, d := range ds {
		if !d.IsZero() {
			out = d
		}
	}
	return out
}

// lerSuspensoes lê, ordena e confere os períodos; sem "até", vale até a data de referência.
func lerSuspensoes(fs []suspensaoForm, fato, ref time.Time) ([]suspensao, error) {
	if len(fs) > maxSuspensoes {
		return nil, erro("suspensoes", fmt.Sprintf("no máximo %d períodos", maxSuspensoes))
	}
	out := make([]suspensao, 0, len(fs))
	for i, s := range fs {
		campo := fmt.Sprintf("suspensoes[%d].", i)
		m, err := opcao(campo+"motivo", s.Motivo, susp366, ordemSuspensoes...)
		if err != nil {
			return nil, err
		}
		de, err := obrigatoria(campo+"de", s.De)
		if err != nil {
			return nil, err
		}
		ate, err := dataEm(campo+"ate", s.Ate)
		if err != nil {
			return nil, err
		}
		x := suspensao{motivo: m, de: de, ate: ate, aberta: ate.IsZero()}
		if x.aberta {
			x.ate = ref
		}
		if de.Before(fato) || x.ate.Before(de) || x.ate.After(ref) {
			return nil, erro(campo+"de", "período fora da ordem (fato ≤ de ≤ até ≤ data de referência)")
		}
		out = append(out, x)
	}
	slices.SortFunc(out, func(a, b suspensao) int { return a.de.Compare(b.de) })
	for i := 1; i < len(out); i++ {
		if !out[i].de.After(out[i-1].ate) {
			return nil, erro("suspensoes", "períodos sobrepostos")
		}
	}
	return out, nil
}
