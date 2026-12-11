package processo

import "testing"

func TestSomarJuriAgrupaEFiltra(t *testing.T) {
	linhas := []linhaJuri{
		{vara: "1ª Vara", area: "Trabalhista", situacao: "ativo", sentenciado: true, dias: 100},
		{vara: "1ª Vara", area: "Trabalhista", situacao: "arquivado", sentenciado: true, dias: 200},
		{vara: "2ª Vara", area: naoInformado, situacao: "ativo"},
	}
	j := somarJuri(linhas)
	if j.Total != 3 || j.ComSentenca != 2 || *j.MediaDiasAteSentenca != 150 {
		t.Fatalf("total errado: %+v", j)
	}
	if v := j.PorVara[0]; v.Nome != "1ª Vara" || v.Total != 2 || *v.MediaDiasAteSentenca != 150 {
		t.Fatalf("vara errada: %+v", v)
	}
	if j.PorVara[1].MediaDiasAteSentenca != nil {
		t.Fatal("sem sentença não tem média")
	}
	if !(FiltroJurimetria{Vara: "1ª vara"}).aceita(linhas[0]) || (FiltroJurimetria{Situacao: "ativo"}).aceita(linhas[1]) {
		t.Fatal("filtro errado")
	}
}
