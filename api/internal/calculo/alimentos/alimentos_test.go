package alimentos

import (
	"context"
	"math/big"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

func calcularTeste(t *testing.T, mudar map[string]any) motor.Resultado {
	t.Helper()
	res, err := Novo().Calcular(context.Background(), motor.Entrada{Formulario: formularioBase(mudar), Hoje: hojeDeTeste},
		novoLeitor(t))
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func resumo(t *testing.T, res motor.Resultado, chave string) *big.Rat {
	t.Helper()
	for _, it := range res.Resumo {
		if it.Chave == chave {
			return r(t, it.Valor)
		}
	}
	t.Fatalf("resumo sem %s", chave)
	return nil
}

func linhaDe(t *testing.T, tab motor.Tabela, venc string) map[string]*string {
	t.Helper()
	for _, l := range tab.Linhas {
		if *l.Valores["vencimento"] == venc {
			return l.Valores
		}
	}
	t.Fatalf("%s sem a prestação de %s", tab.Chave, venc)
	return nil
}

// Cenário 17 de ponta a ponta: 30% do SM, dia 10, jan./2024 a 30/11/2026, ajuizamento em 20/11/2026, um pagamento.
func TestCalcularDePontaAPonta(t *testing.T) {
	res := calcularTeste(t, map[string]any{"honorariosPrisao": true, "multaHonorariosPenhora": true,
		"pagamentos": []map[string]any{{"data": "2025-02-20", "valor": "1000"}}})
	if res.Tipo != tipoCalculo || res.DataBase != "2026-11-30" || res.Avisos[0] != avisoFixo {
		t.Fatalf("cabeçalho: %s %s %v", res.Tipo, res.DataBase, res.Avisos)
	}
	prest, presc, pags := res.Tabelas[0], res.Tabelas[1], res.Tabelas[2]
	// o pagamento de 20/02/2025 quita jan. e fev./2024 (as mais antigas, ainda não prescritas na data) e abate parte
	// de mar./2024, cujo resto prescreveu antes do ajuizamento: 2 pagas + 24 de dez./2024 em diante; 9 prescritas
	if len(prest.Linhas) != 26 || len(presc.Linhas) != 9 {
		t.Fatalf("prestações %d e prescritas %d, quer 26 e 9", len(prest.Linhas), len(presc.Linhas))
	}
	if *linhaDe(t, prest, "2024-02-10")["situacao"] != "paga" || *linhaDe(t, presc, "2024-03-10")["pago"] == "0.00" {
		t.Errorf("imputação: fev./2024 %s, pago em mar./2024 %s", *linhaDe(t, prest, "2024-02-10")["situacao"],
			*linhaDe(t, presc, "2024-03-10")["pago"])
	}
	if pags.Linhas[0].Valores["imputadoEm"] == nil {
		t.Error("pagamento sem imputação")
	}
	conferirSomas(t, res, prest)
	conferirPrestacaoComACivel(t, linhaDe(t, prest, "2026-10-10"))
	if len(res.Criterios) < 6 || len(res.Indices) < 2 || res.Indices[len(res.Indices)-1].Serie != motor.SerieSalarioMinimo {
		t.Errorf("critérios %d, índices %v", len(res.Criterios), res.Indices)
	}
}

// conferirSomas: blocos, encargos e total a executar batem com as linhas.
func conferirSomas(t *testing.T, res motor.Resultado, prest motor.Tabela) {
	t.Helper()
	blocos := map[string]*big.Rat{"prisão": new(big.Rat), "penhora": new(big.Rat)}
	for _, l := range prest.Linhas {
		if *l.Valores["rito"] == "fora do pedido" {
			continue
		}
		blocos[*l.Valores["rito"]].Add(blocos[*l.Valores["rito"]], r(t, *l.Valores["saldoAtualizado"]))
	}
	conferir(t, "saldo PRISÃO", resumo(t, res, "saldoPrisao"), blocos["prisão"].FloatString(2))
	conferir(t, "saldo PENHORA", resumo(t, res, "saldoPenhora"), blocos["penhora"].FloatString(2))
	conferir(t, "honorários PRISÃO", resumo(t, res, "honorariosPrisao"), centavos(porcento(rat(10), blocos["prisão"])).FloatString(2))
	conferir(t, "multa", resumo(t, res, "multa"), centavos(porcento(rat(10), blocos["penhora"])).FloatString(2))
	total := soma(blocos["prisão"], blocos["penhora"], resumo(t, res, "honorarios"), resumo(t, res, "multa"))
	conferir(t, "total a executar", resumo(t, res, "totalExecutar"), total.FloatString(2))
	conferir(t, "total pago", resumo(t, res, "totalPago"), "1000")
	if *linhaDe(t, prest, "2026-09-10")["rito"] != "prisão" || *linhaDe(t, prest, "2026-08-10")["rito"] != "penhora" {
		t.Error("PRISÃO deve começar em 10/09/2026 (3 anteriores a 20/11/2026)")
	}
}

// conferirPrestacaoComACivel: 486,30 de 10/10/2026 a 30/11/2026, pela peça comum e à mão (IPCA de out.; taxa legal
// de out. × 22/31 e de nov. × 29/30).
func conferirPrestacaoComACivel(t *testing.T, l map[string]*string) {
	t.Helper()
	ld := novoLeitor(t)
	tab, err := civel.Carregar(context.Background(), ld, dia("2026-10-10"), dia("2026-11-30"),
		civel.Criterios{Regime: civel.RegimeLegal, Hoje: hojeDeTeste})
	if err != nil {
		t.Fatal(err)
	}
	a, err := tab.Atualizar(civel.Saldo{Valor: r(t, "486.30"), InicioCorrecao: dia("2026-10-10"),
		InicioJuros: dia("2026-10-10")}, dia("2026-11-30"))
	if err != nil {
		t.Fatal(err)
	}
	conferir(t, "saldo atualizado de out./2026", r(t, *l["saldoAtualizado"]), a.Total.FloatString(2))
	corrigido := new(big.Rat).Mul(r(t, "486.30"), soma(rat(1), new(big.Rat).Quo(ld["ipca"]["2026-10"], rat(100))))
	pct := soma(new(big.Rat).Mul(ld["taxa_legal"]["2026-10"], big.NewRat(22, 31)),
		new(big.Rat).Mul(ld["taxa_legal"]["2026-11"], big.NewRat(29, 30)))
	conferir(t, "corrigido à mão", r(t, *l["saldoCorrigido"]), centavos(corrigido).FloatString(2))
	conferir(t, "juros à mão", r(t, *l["juros"]), centavos(porcento(pct, centavos(corrigido))).FloatString(2))
}

func TestCatalogo(t *testing.T) {
	tipo := Novo().Tipo()
	ultimo := tipo.Grupos[len(tipo.Grupos)-1]
	if tipo.Tipo != tipoCalculo || ultimo.Campos[len(ultimo.Campos)-1].Chave != "observacoes" {
		t.Fatalf("catálogo: %s, último campo %s", tipo.Tipo, ultimo.Campos[len(ultimo.Campos)-1].Chave)
	}
	rotulos := map[string]string{}
	for _, g := range tipo.Grupos {
		for _, c := range g.Campos {
			rotulos[c.Chave] = c.Rotulo
		}
	}
	for chave, want := range map[string]string{"numeroProcesso": "Número do processo", "vara": "Vara",
		"autor": "Alimentando (exequente)", "reu": "Alimentante (executado)"} {
		if rotulos[chave] != want {
			t.Errorf("%s = %q, quer %q", chave, rotulos[chave], want)
		}
	}
}
