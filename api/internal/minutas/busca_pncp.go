package minutas

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// PNCP (spec 066-J): API pública de consultas, serviço 6.6 "Consultar Contratos por Data de Publicação"
// (GET {BASE_URL}/v1/contratos, dataInicial/dataFinal AAAAMMDD obrigatórias, cnpjOrgao opcional, pagina, tamanhoPagina
// até 500; 204 sem conteúdo). Manual PNCP API Consultas v1.0,
// https://www.gov.br/pncp/pt-br/pncp/copy_of_manuais/ManualPNCPAPIConsultasVerso1.0.pdf, base https://pncp.gov.br/api/consulta.
// A API não filtra por objeto: o filtro é feito aqui na página lida.

// pncpBase é variável para o teste apontar para um servidor falso.
var pncpBase = "https://pncp.gov.br/api/consulta"

var clientePNCP = &http.Client{Timeout: 20 * time.Second}

const (
	maxContratosPNCP = 50
	maxPeriodoPNCP   = 365 * 24 * time.Hour
)

// ContratoPNCP é um contrato achado; Texto é o que vira fonte se o advogado escolher.
type ContratoPNCP struct {
	NumeroControle string  `json:"numeroControle"`
	Objeto         string  `json:"objeto"`
	Orgao          string  `json:"orgao"`
	Fornecedor     string  `json:"fornecedor"`
	ValorGlobal    float64 `json:"valorGlobal"`
	DataAssinatura string  `json:"dataAssinatura"`
	VigenciaFim    string  `json:"vigenciaFim"`
	URL            string  `json:"url"`
	Texto          string  `json:"texto"`
}

type contratoAPIPNCP struct {
	NumeroControlePNCP string `json:"numeroControlePNCP"`
	AnoContrato        int    `json:"anoContrato"`
	SequencialContrato int    `json:"sequencialContrato"`
	ObjetoContrato     string `json:"objetoContrato"`
	OrgaoEntidade      struct {
		CNPJ        string `json:"cnpj"`
		RazaoSocial string `json:"razaoSocial"`
	} `json:"orgaoEntidade"`
	NomeRazaoSocialFornecedor string  `json:"nomeRazaoSocialFornecedor"`
	NiFornecedor              string  `json:"niFornecedor"`
	ValorGlobal               float64 `json:"valorGlobal"`
	DataAssinatura            string  `json:"dataAssinatura"`
	DataVigenciaFim           string  `json:"dataVigenciaFim"`
}

// FiltroPNCP é o CNPJ do órgão (14 dígitos), objeto opcional e o período de publicação (até 365 dias).
type FiltroPNCP struct {
	CNPJ, Objeto string
	Inicio, Fim  time.Time
}

// validarFiltroPNCP lê a query; sem datas, o último ano.
func validarFiltroPNCP(q url.Values, hoje time.Time) (FiltroPNCP, error) {
	f := FiltroPNCP{CNPJ: soDigitos(q.Get("cnpj")), Objeto: strings.TrimSpace(q.Get("objeto")), Fim: hoje, Inicio: hoje.Add(-maxPeriodoPNCP)}
	if len(f.CNPJ) != 14 || utf8.RuneCountInString(f.Objeto) > maxConsultaFonte || temControle(f.Objeto) {
		return f, ErrConsultaInvalida
	}
	for _, d := range []struct {
		campo   string
		destino *time.Time
	}{{"dataInicial", &f.Inicio}, {"dataFinal", &f.Fim}} {
		if v := q.Get(d.campo); v != "" {
			t, err := time.Parse(time.DateOnly, v)
			if err != nil {
				return f, ErrConsultaInvalida
			}
			*d.destino = t
		}
	}
	if f.Fim.Before(f.Inicio) || f.Fim.Sub(f.Inicio) > maxPeriodoPNCP {
		return f, ErrConsultaInvalida
	}
	return f, nil
}

// BuscarContratosPNCP lê uma página (500) de contratos do órgão no período e filtra pelo objeto; fora do ar vira ErrIAFora.
func BuscarContratosPNCP(ctx context.Context, f FiltroPNCP) ([]ContratoPNCP, error) {
	v := url.Values{"dataInicial": {f.Inicio.Format("20060102")}, "dataFinal": {f.Fim.Format("20060102")},
		"cnpjOrgao": {f.CNPJ}, "pagina": {"1"}, "tamanhoPagina": {"500"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pncpBase+"/v1/contratos?"+v.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("montar pedido pncp: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := clientePNCP.Do(req)
	if err != nil {
		slog.WarnContext(ctx, "minutas: pncp fora do ar", "erro", err)
		return nil, ErrIAFora{Motivo: "o PNCP está fora do ar; siga sem ele ou tente de novo"}
	}
	defer func() { _ = resp.Body.Close() }()
	saida := []ContratoPNCP{}
	if resp.StatusCode == http.StatusNoContent {
		return saida, nil
	}
	if resp.StatusCode != http.StatusOK {
		slog.WarnContext(ctx, "minutas: pncp recusou", "status", resp.StatusCode)
		return nil, ErrIAFora{Motivo: fmt.Sprintf("o PNCP respondeu %d; siga sem ele ou tente de novo", resp.StatusCode)}
	}
	var corpo struct {
		Data []contratoAPIPNCP `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(&corpo); err != nil {
		return nil, ErrIAFora{Motivo: "o PNCP devolveu uma resposta ilegível; tente de novo"}
	}
	objeto := strings.ToLower(f.Objeto)
	for _, c := range corpo.Data {
		if objeto != "" && !strings.Contains(strings.ToLower(c.ObjetoContrato), objeto) {
			continue
		}
		saida = append(saida, paraContratoPNCP(c))
		if len(saida) == maxContratosPNCP {
			break
		}
	}
	return saida, nil
}

func paraContratoPNCP(c contratoAPIPNCP) ContratoPNCP {
	k := ContratoPNCP{
		NumeroControle: c.NumeroControlePNCP, Objeto: c.ObjetoContrato, Orgao: c.OrgaoEntidade.RazaoSocial,
		Fornecedor: c.NomeRazaoSocialFornecedor, ValorGlobal: c.ValorGlobal, DataAssinatura: c.DataAssinatura,
		VigenciaFim: c.DataVigenciaFim,
		URL:         fmt.Sprintf("https://pncp.gov.br/app/contratos/%s/%d/%d", c.OrgaoEntidade.CNPJ, c.AnoContrato, c.SequencialContrato),
	}
	k.Texto = fmt.Sprintf("Contrato PNCP %s\nÓrgão: %s (CNPJ %s)\nFornecedor: %s (%s)\nObjeto: %s\nValor global: R$ %.2f\n"+
		"Assinatura: %s\nFim da vigência: %s\nFonte: %s", c.NumeroControlePNCP, k.Orgao, c.OrgaoEntidade.CNPJ, k.Fornecedor,
		c.NiFornecedor, k.Objeto, k.ValorGlobal, k.DataAssinatura, k.VigenciaFim, k.URL)
	return k
}

// buscarPNCPHTTP é o GET /v1/pncp/contratos?cnpj&objeto&dataInicial&dataFinal.
func (m *Modulo) buscarPNCPHTTP(w http.ResponseWriter, r *http.Request) {
	f, err := validarFiltroPNCP(r.URL.Query(), time.Now())
	if err != nil {
		responderBusca(w, r, nil, err)
		return
	}
	res, err := BuscarContratosPNCP(r.Context(), f)
	responderBusca(w, r, struct {
		Contratos []ContratoPNCP `json:"contratos"`
	}{res}, err)
}
