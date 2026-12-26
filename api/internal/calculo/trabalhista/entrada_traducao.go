package trabalhista

import (
	"errors"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// deRescisao leva as chaves dos erros da rescisão às do formulário (cenário 4: o 422 aponta o campo da tela).
var deRescisao = map[string]string{
	"modalidade": "modalidadeRescisao", "salarios": "historicoSalarial", "pagoTrct": "trct",
	"danoMoral.valor": "valorDanoMoral", "danoMoral.dataArbitramento": "dataArbitramento",
}

// deJornadaFixo são as chaves da jornada que mudam de nome no formulário.
var deJornadaFixo = map[string]string{
	"inicio": "dataAdmissao", "fim": "dataDispensa", "periodo": "dataAdmissao", "salarios": "historicoSalarial",
	"jornadaTipo": "formaHorasExtras", "jornadaTipo.entrada": "jornadaEntrada", "jornadaTipo.saida": "jornadaSaida",
	"jornadaTipo.intervaloMinutos": "jornadaIntervalo", "jornadaTipo.diasPorSemana": "jornadaDiasPorSemana",
	"feriadosLocais": "feriadosMunicipais", "insalubridade.grau": "grauInsalubridade",
	"insalubridade.base": "baseInsalubridade", "insalubridade.inicio": "inicioInsalubridade",
	"insalubridade.fim": "fimInsalubridade", "periculosidade": "pedidoPericulosidade",
	"periculosidade.inicio": "inicioPericulosidade", "periculosidade.fim": "fimPericulosidade",
	"parcelasHabituais": "parcelasSalariais",
}

// deJornada junta as chaves fixas e a origem de cada linha de horas (que o motor juntou por competência).
func (p pedido) deJornada() map[string]string {
	m := make(map[string]string, len(deJornadaFixo)+len(p.origem))
	for k, v := range deJornadaFixo {
		m[k] = v
	}
	for k, v := range p.origem {
		m[k] = v
	}
	return m
}

// traduzir troca o campo do ErroDeCampo pela chave do formulário: primeiro a chave inteira, depois a lista
// ("pagoTrct[2].valor" → "trct[2].valor"); feriadosLocais[i] ganha o ".data" do item.
func traduzir(err error, nomes map[string]string) error {
	ec, ok := errors.AsType[*motor.ErroDeCampo](err)
	if !ok {
		return err
	}
	campo := ec.Campo
	if novo, ok := nomes[campo]; ok {
		return &motor.ErroDeCampo{Campo: novo, Motivo: ec.Motivo}
	}
	cabeca, resto, temLista := strings.Cut(campo, "[")
	if !temLista {
		return err
	}
	indice, depois, _ := strings.Cut(resto, "]")
	if novo, ok := nomes[cabeca+"["+indice+"]"]; ok {
		return &motor.ErroDeCampo{Campo: novo + depois, Motivo: ec.Motivo}
	}
	novo, ok := nomes[cabeca]
	if !ok {
		return err
	}
	if cabeca == "feriadosLocais" && depois == "" {
		depois = ".data"
	}
	return &motor.ErroDeCampo{Campo: novo + "[" + indice + "]" + depois, Motivo: ec.Motivo}
}

// conferirTamanhos aplica o limite de cada lista (cenário 42) antes de ler qualquer linha.
func conferirTamanhos(f formulario) error {
	for _, l := range []struct {
		chave    string
		n, limit int
	}{
		{"historicoSalarial", len(f.HistoricoSalarial), maxCompetencias},
		{"parcelasSalariais", len(f.ParcelasSalariais), maxCompetencias},
		{"ferias", len(f.Ferias), maxPeriodos}, {"decimosPagos", len(f.DecimosPagos), maxPeriodos},
		{"trct", len(f.TRCT), maxLancamentos}, {"horasExtras", len(f.HorasExtras), maxCompetencias},
		{"horasNoturnas", len(f.HorasNoturnas), maxCompetencias},
		{"feriadosMunicipais", len(f.FeriadosMunicipais), maxFeriados},
	} {
		if l.n > l.limit {
			return erro(l.chave, "acima do limite de itens do cálculo")
		}
	}
	if len([]rune(f.Observacoes)) > 4000 {
		return erro("observacoes", "no máximo 4000 caracteres")
	}
	return nil
}
