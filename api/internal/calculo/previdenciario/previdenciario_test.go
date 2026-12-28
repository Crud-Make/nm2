package previdenciario

import (
	"errors"
	"math/big"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

func TestTipoDoCatalogo(t *testing.T) {
	tipo := Novo().Tipo()
	if tipo.Tipo != "previdenciario_atrasados" || tipo.Area != "previdenciario" || tipo.VersaoRegras != "2026-12-28" ||
		tipo.Situacao != "pronto" {
		t.Fatalf("identificação: %+v", tipo)
	}
	chaves := map[string]motor.Campo{}
	var grupos []string
	for _, g := range tipo.Grupos {
		grupos = append(grupos, g.Chave)
		for _, c := range g.Campos {
			chaves[c.Chave] = c
		}
	}
	if len(grupos) != 5 || grupos[4] != "observacoes" {
		t.Fatalf("grupos %v: observações deve ser o último", grupos)
	}
	for _, k := range []string{"numeroProcesso", "vara", "autor", "reu", "natureza", "dib", "rmi", "podeSerMenorQueOMinimo", "dataFinal",
		"dataConta", "dataAjuizamento", "dataCitacao", "dataSentenca", "der", "decisaoAdministrativa", "incapaz",
		"recebidos", "decimosRecebidos", "posAgosto2025", "termoInicialJuros", "proRataPontas", "primeiroReajuste", "jurosAntesDaCitacao",
		"honorariosPercentual", "honorariosMarco", "dataAcordao", "renunciaExcedente", "arredondamento",
		"decimoAnoFinal", "observacoes"} {
		if _, ok := chaves[k]; !ok {
			t.Errorf("falta o campo %s", k)
		}
	}
	if chaves["reu"].Padrao != reuPadrao || chaves["recebidos"].MaxItens != 600 {
		t.Errorf("réu ou limite da lista fora do esperado")
	}
	for _, c := range criteriosDoCalculo {
		if chaves[c.chave].Padrao != c.padrao || len(c.opcoes) < 2 {
			t.Errorf("critério %s sem padrão ou opções", c.chave)
		}
		for _, o := range c.opcoes {
			if o.Fonte == "" {
				t.Errorf("opção %s/%s sem fonte", c.chave, o.Valor)
			}
		}
	}
}

// Ponta a ponta com o Atualizar desta etapa: confere a forma do Resultado, não os valores atualizados.
func TestCalcularMontaResultado(t *testing.T) {
	f := formularioBase(map[string]any{"dib": "2020-06-01", "rmi": "1500.00", "dataFinal": "2026-06-30",
		"dataAjuizamento": "2025-08-01", "honorariosPercentual": "10", "dataSentenca": "2026-03-10",
		"posAgosto2025": "selic", "renunciaExcedente": true, "recebidos": []map[string]any{{"competencia": "2021-01", "valor": "5000.00"}}})
	l := novoLeitor(t)
	l[motor.SerieSELIC] = map[string]*big.Rat{} // SELIC fictícia: o teste confere a forma, não os juros
	for m := mes(2021*12 + 11); m <= mes(2026*12+10); m++ {
		l[motor.SerieSELIC][m.String()] = r(t, "1.00")
	}
	res, err := Novo().Calcular(t.Context(), motor.Entrada{Formulario: f, Hoje: hojeDeTeste}, l)
	if err != nil {
		t.Fatal(err)
	}
	if res.Titulo != "Atrasados previdenciários" || res.DataBase != "2026-11-30" || len(res.Tabelas) != 2 ||
		res.Avisos[0] != avisoFixo || len(res.Fundamentos) != 7 {
		t.Fatalf("cabeçalho do resultado: %+v", res)
	}
	parcelas := res.Tabelas[0]
	var prescritas int
	for _, l := range parcelas.Linhas {
		if l.Marca == motor.MarcaPrescrita {
			prescritas++
			if l.Valores["total"] != nil {
				t.Errorf("prescrita com total: %s", *l.Valores["competencia"])
			}
		}
		if *l.Valores["competencia"] == "2021-01" && *l.Valores["diferenca"] != "0.00" {
			t.Errorf("recebido maior que o devido deixou diferença %s", *l.Valores["diferenca"])
		}
	}
	// Limite 01/08/2020: só jun./2020 (pagamento em 01/07/2020) prescreve.
	if prescritas != 1 || *parcelas.Totais["total"] != valorDoResumo(res, "totalDevido") {
		t.Errorf("prescritas %d; total da tabela %s, do resumo %s", prescritas, *parcelas.Totais["total"],
			valorDoResumo(res, "totalDevido"))
	}
	if valorDoResumo(res, "enquadramento") != enquadramentoRPV || valorDoResumo(res, "tetoRPV") != "97260.00" ||
		valorDoResumo(res, "valorRequisitado") != "97260.00" || valorDoResumo(res, "excedenteRenunciado") == "" {
		t.Errorf("RPV: %s %s", valorDoResumo(res, "enquadramento"), valorDoResumo(res, "tetoRPV"))
	}
	for _, c := range res.Criterios {
		if c.Chave == "posAgosto2025" && (c.Padrao || !c.PorForcaDoTitulo) {
			t.Errorf("D1 fora do padrão não marcado: %+v", c)
		}
	}
	if len(res.Indices) < 2 {
		t.Errorf("índices: %d", len(res.Indices))
	}
}

func valorDoResumo(res motor.Resultado, chave string) string {
	for _, i := range res.Resumo {
		if i.Chave == chave {
			return i.Valor
		}
	}
	return ""
}

// Mês sem índice recusa a conta dizendo a série e o mês (regra geral 4).
func TestFaltaDeIndice(t *testing.T) {
	l := novoLeitor(t)
	delete(l[motor.SerieINPC], "2025-07")
	delete(l[motor.SerieSalarioMinimo], "2026-11")
	_, err := Novo().Calcular(t.Context(), motor.Entrada{Formulario: formularioBase(nil), Hoje: hojeDeTeste}, l)
	var e *motor.ErroDeIndices
	if !errors.As(err, &e) || len(e.Faltando) != 2 || e.Faltando[0].Serie != motor.SerieINPC ||
		e.Faltando[0].Meses[0] != "2025-07" || e.Faltando[1].Meses[0] != "2026-11" {
		t.Fatalf("esperava falta de INPC 2025-07 e salário mínimo 2026-11, veio %v", err)
	}
}
