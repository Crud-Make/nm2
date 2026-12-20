package planilha

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/minutas"
)

// timbradoDeTeste usa o mesmo pacote do Word das minutas, com uma imagem de timbrado gerada aqui.
type timbradoDeTeste struct{ t *minutas.Timbrado }

func (f timbradoDeTeste) DocxComTimbrado(_ context.Context, _ pgtype.UUID, corpo string, paisagem bool) ([]byte, error) {
	return minutas.MontarDocx(corpo, f.t, paisagem)
}

func novoTimbrado(t *testing.T) *minutas.Timbrado {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 400, 60))
	for x := range 400 {
		for y := range 60 {
			img.Set(x, y, color.RGBA{R: 31, G: 56, B: 100, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return &minutas.Timbrado{Bytes: buf.Bytes(), Mime: "image/png"}
}

func linha(marca string, v ...string) motor.Linha {
	chaves := []string{"competencia", "vencimento", "devido", "indice", "juros", "atualizado", "situacao"}
	l := motor.Linha{Valores: map[string]*string{}, Marca: marca}
	for i, s := range v {
		if s != "" {
			l.Valores[chaves[i]] = motor.Texto(s)
		}
	}
	return l
}

// calculoDeExemplo tem duas tabelas (a segunda com 9 colunas, para paisagem), uma linha prescrita, critérios e índices.
func calculoDeExemplo() motor.Calculo {
	obs := "Cliente pediu atenção ao 13º.\nO juiz é rigoroso."
	mensal := motor.Tabela{Chave: "mensal", Titulo: "Parcelas mês a mês (prescrição: 5 anos)", Colunas: []motor.Coluna{
		{Chave: "competencia", Rotulo: "Competência", Tipo: motor.ValorMes}, {Chave: "vencimento", Rotulo: "Vencimento", Tipo: motor.ValorData},
		{Chave: "devido", Rotulo: "Devido", Tipo: motor.ValorMoeda, Somar: true}, {Chave: "indice", Rotulo: "Fator", Tipo: motor.ValorFator},
		{Chave: "juros", Rotulo: "Juros", Tipo: motor.ValorPercentual}, {Chave: "atualizado", Rotulo: "Atualizado", Tipo: motor.ValorMoeda, Somar: true},
		{Chave: "situacao", Rotulo: "Situação", Tipo: motor.ValorTexto},
	}, Linhas: []motor.Linha{
		linha(motor.MarcaPrescrita, "2018-12", "2019-01-10", "1000.00", "1.3456789", "40.50", "1888.24", "prescrita"),
		linha(motor.MarcaNormal, "2024-01", "2024-01-10", "1234.56", "1.0512345", "2.45", "1327.66", ""),
		linha("", "2024-02", "2024-02-10", "1234.56", "1.0401000", "1.80", "1306.24", "pago em parte"),
	}, Totais: map[string]*string{"devido": motor.Texto("2469.12"), "atualizado": motor.Texto("2633.90")}}
	verbas := motor.Tabela{Chave: "verbas", Titulo: "Verbas: rescisão/reflexos [art. 477]"}
	for i := range 9 {
		chave := string(rune('a' + i))
		verbas.Colunas = append(verbas.Colunas, motor.Coluna{Chave: chave, Rotulo: "Coluna " + chave, Tipo: motor.ValorMoeda, Somar: i > 0})
	}
	verbas.Colunas[0].Tipo = motor.ValorTexto
	verbas.Linhas = []motor.Linha{{Valores: map[string]*string{"a": motor.Texto("Aviso prévio"), "b": motor.Texto("3600.00"), "c": motor.Texto("-12.30")}}}
	form, _ := json.Marshal(map[string]any{"numeroProcesso": "5001234-56.2024.4.04.7100", "cliente": "Maria da Silva", "dib": "2018-12-01"})
	return motor.Calculo{
		Tipo: "previdenciario_atrasados", VersaoRegras: "2026-12-20", Formulario: form, Observacoes: &obs,
		CriadoEm:      time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC),
		AjustesDoCaco: []motor.Ajuste{{Campo: "juros.inicio", De: "citacao", Para: "2019-03-01", Trecho: "juros desde a citação em março"}},
		Resultado: motor.Resultado{
			Tipo: "previdenciario_atrasados", VersaoRegras: "2026-12-20", Titulo: "Atrasados do INSS desde a DIB", DataBase: "2026-11-30",
			Resumo: []motor.Item{
				{Chave: "total", Rotulo: "Total devido", Valor: "2633.90", Tipo: motor.ValorMoeda, Destaque: true},
				{Chave: "parcelas", Rotulo: "Parcelas", Valor: "2", Tipo: motor.ValorInteiro},
				{Chave: "rpv", Rotulo: "Requisição", Valor: "RPV", Tipo: motor.ValorTexto},
			},
			Tabelas: []motor.Tabela{mensal, verbas},
			Criterios: []motor.Criterio{
				{Chave: "correcao", Rotulo: "Correção monetária", Escolha: "INPC", Fonte: "Lei 8.213/91, art. 41-A", Padrao: true},
				{Chave: "juros", Rotulo: "Juros de mora", Escolha: "0,5% a.m.", Fonte: "sentença", PorForcaDoTitulo: true},
			},
			Indices: []motor.Indice{{Serie: motor.SerieINPC, Nome: "INPC", Codigo: "188", Fonte: "BCB/SGS",
				Valores: []motor.ValorDoMes{{Mes: "2024-01", Valor: "0.57"}, {Mes: "2024-02", Valor: "0.81"}}}},
			Avisos:      []string{"Parcelas anteriores a 5 anos do ajuizamento saem como prescritas."},
			Fundamentos: []string{"Manual de Cálculos da Justiça Federal (Res. CJF 990/2026)", "EC 136/2025"},
		},
	}
}
