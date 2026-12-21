package calculo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// URLBacen é a API SGS do Banco Central.
const URLBacen = "https://api.bcb.gov.br"

// codigoSGS de cada série na API SGS (specs 035 e 094, "Dados"); o código é a fonte gravada. Os da 094 foram
// conferidos na API do BCB em 20/12/2026.
var codigoSGS = map[string]string{indiceINPC: "188", indiceSELIC: "4390", indicePoupanca: "196", indiceSalarioMinimo: "1619",
	motor.SerieIPCA: "433", motor.SerieIPCA15: "7478", motor.SerieIPCAE: "10764", motor.SerieTR: "7811",
	motor.SerieTaxaLegal: "29543", motor.SerieFatorSELICTL: "29541", motor.SerieMetaSELIC: "432"}

// Primeiro mês importado e tamanho de cada janela pedida ao SGS, que limita o período por consulta a 10 anos.
var (
	inicioDaImportacao = time.Date(1995, time.January, 1, 0, 0, 0, 0, time.UTC)
	janelaSGS          = 10
	tempoDaConsulta    = 30 * time.Second
	maximoDaResposta   = int64(4 << 20)
)

// Bacen busca as séries no SGS.
type Bacen struct {
	URL    string
	Client *http.Client
}

type pontoSGS struct {
	Data  string `json:"data"`
	Valor string `json:"valor"`
}

// buscar devolve os pontos da série de de até ate, em janelas de até 10 anos.
func (b Bacen) buscar(ctx context.Context, codigo string, de, ate time.Time) ([]pontoSGS, error) {
	var pontos []pontoSGS
	for ini := de; !ini.After(ate); ini = ini.AddDate(janelaSGS, 0, 0) {
		fim := minData(ini.AddDate(janelaSGS, 0, -1), ate)
		janela, err := b.janela(ctx, codigo, ini, fim)
		if err != nil {
			return nil, err
		}
		pontos = append(pontos, janela...)
	}
	return pontos, nil
}

func (b Bacen) janela(ctx context.Context, codigo string, de, ate time.Time) ([]pontoSGS, error) {
	ctx, cancelar := context.WithTimeout(ctx, tempoDaConsulta)
	defer cancelar()
	q := url.Values{"formato": {"json"}, "dataInicial": {de.Format("02/01/2006")}, "dataFinal": {ate.Format("02/01/2006")}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.URL+"/dados/serie/bcdata.sgs."+codigo+"/dados?"+q.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("montar consulta ao SGS: %w", err)
	}
	resp, err := b.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("consultar SGS %s: %w", codigo, err)
	}
	defer func() { _ = resp.Body.Close() }() // só leitura
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil // janela sem dado: o SGS responde 404
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("SGS %s respondeu %d", codigo, resp.StatusCode)
	}
	var pontos []pontoSGS
	if err := json.NewDecoder(io.LimitReader(resp.Body, maximoDaResposta)).Decode(&pontos); err != nil {
		return nil, fmt.Errorf("ler resposta do SGS %s: %w", codigo, err)
	}
	return pontos, nil
}
