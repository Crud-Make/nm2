// Package datajud consulta a API Pública do DataJud (CNJ): metadados e movimentações de um processo pelo número CNJ.
// Fonte: https://datajud-wiki.cnj.jus.br/api-publica/acesso e /api-publica/endpoints. A chave vem de DATAJUD_API_KEY;
// nunca vai para o log.
package datajud

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// BaseURL é a raiz da API pública; o teste troca por um httptest.
const BaseURL = "https://api-publica.datajud.cnj.jus.br"

var (
	ErrNumeroInvalido = errors.New("número CNJ inválido")
	ErrSemTribunal    = errors.New("tribunal do número CNJ fora da API pública")
	ErrNaoEncontrado  = errors.New("processo não encontrado no DataJud")
	ErrSemChave       = errors.New("DATAJUD_API_KEY não configurada")
)

// Movimento é um andamento do processo.
type Movimento struct {
	Data string `json:"data"`
	Nome string `json:"nome"`
}

// Processo é o resumo que o Caco usa.
type Processo struct {
	Numero        string      `json:"numero"`
	Tribunal      string      `json:"tribunal"`
	Classe        string      `json:"classe"`
	Orgao         string      `json:"orgaoJulgador"`
	Ajuizamento   string      `json:"dataAjuizamento,omitempty"`
	Assuntos      []string    `json:"assuntos"`
	Movimentacoes []Movimento `json:"ultimasMovimentacoes"`
}

// Cliente fala com o DataJud.
type Cliente struct {
	base, chave string
	http        *http.Client
}

// Novo recebe a base (BaseURL em produção) e a chave; chave vazia faz Consultar devolver ErrSemChave.
func Novo(base, chave string) *Cliente {
	return &Cliente{base: base, chave: chave, http: &http.Client{Timeout: 45 * time.Second}}
}

// Digitos tira pontuação; o número CNJ tem 20 dígitos (NNNNNNN-DD.AAAA.J.TR.OOOO).
func Digitos(numero string) (string, error) {
	var b strings.Builder
	for _, r := range numero {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	if b.Len() != 20 {
		return "", ErrNumeroInvalido
	}
	return b.String(), nil
}

// UFs na ordem do código TR da Justiça Estadual e Eleitoral (Resolução CNJ 65/2008).
var ufs = []string{"ac", "al", "ap", "am", "ba", "ce", "df", "es", "go", "ma", "mt", "ms", "mg", "pa", "pb", "pr", "pe", "pi", "rj", "rn", "rs", "ro", "rr", "sc", "se", "sp", "to"}

// Tribunal deduz o alias (api_publica_<alias>) pelos segmentos J e TR.
func Tribunal(digitos string) (string, error) {
	j := digitos[13]
	tr, _ := strconv.Atoi(digitos[14:16])
	uf := ""
	if tr >= 1 && tr <= len(ufs) {
		uf = ufs[tr-1]
	}
	switch {
	case j == '3':
		return "stj", nil
	case j == '4' && tr >= 1 && tr <= 6:
		return "trf" + strconv.Itoa(tr), nil
	case j == '5' && tr == 0:
		return "tst", nil
	case j == '5' && tr >= 1 && tr <= 24:
		return "trt" + strconv.Itoa(tr), nil
	case j == '6' && tr == 0:
		return "tse", nil
	case j == '6' && uf == "df":
		return "tre-dft", nil
	case j == '6' && uf != "":
		return "tre-" + uf, nil
	case j == '7':
		return "stm", nil
	case j == '8' && uf == "df":
		return "tjdft", nil
	case j == '8' && uf != "":
		return "tj" + uf, nil
	case j == '9' && (uf == "mg" || uf == "rs" || uf == "sp"):
		return "tjm" + uf, nil
	}
	return "", ErrSemTribunal
}

type nomeado struct {
	Nome string `json:"nome"`
}

type resposta struct {
	Hits struct {
		Hits []struct {
			Source struct {
				NumeroProcesso  string    `json:"numeroProcesso"`
				Classe          nomeado   `json:"classe"`
				OrgaoJulgador   nomeado   `json:"orgaoJulgador"`
				DataAjuizamento string    `json:"dataAjuizamento"`
				Assuntos        []nomeado `json:"assuntos"`
				Movimentos      []struct {
					Nome     string `json:"nome"`
					DataHora string `json:"dataHora"`
				} `json:"movimentos"`
			} `json:"_source"`
		} `json:"hits"`
	} `json:"hits"`
}

// Consultar busca o processo e devolve as `ultimas` movimentações, da mais nova para a mais antiga.
func (c *Cliente) Consultar(ctx context.Context, numero string, ultimas int) (Processo, error) {
	if c.chave == "" {
		return Processo{}, ErrSemChave
	}
	d, err := Digitos(numero)
	if err != nil {
		return Processo{}, err
	}
	trib, err := Tribunal(d)
	if err != nil {
		return Processo{}, err
	}
	corpo, _ := json.Marshal(map[string]any{"query": map[string]any{"match": map[string]string{"numeroProcesso": d}}})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/api_publica_"+trib+"/_search", bytes.NewReader(corpo))
	if err != nil {
		return Processo{}, fmt.Errorf("datajud: %w", err)
	}
	req.Header.Set("Authorization", "APIKey "+c.chave)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return Processo{}, fmt.Errorf("datajud %s: %w", trib, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return Processo{}, fmt.Errorf("datajud %s: status %d", trib, res.StatusCode)
	}
	var r resposta
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		return Processo{}, fmt.Errorf("datajud %s: resposta: %w", trib, err)
	}
	if len(r.Hits.Hits) == 0 {
		return Processo{}, ErrNaoEncontrado
	}
	s := r.Hits.Hits[0].Source
	p := Processo{Numero: s.NumeroProcesso, Tribunal: strings.ToUpper(trib), Classe: s.Classe.Nome, Orgao: s.OrgaoJulgador.Nome, Ajuizamento: s.DataAjuizamento, Assuntos: []string{}}
	for _, a := range s.Assuntos {
		p.Assuntos = append(p.Assuntos, a.Nome)
	}
	// o mesmo processo pode vir em mais de um grau (hit); fica o primeiro, ordenado por data
	sort.Slice(s.Movimentos, func(i, k int) bool { return s.Movimentos[i].DataHora > s.Movimentos[k].DataHora })
	for i, m := range s.Movimentos {
		if i == ultimas {
			break
		}
		p.Movimentacoes = append(p.Movimentacoes, Movimento{Data: m.DataHora, Nome: m.Nome})
	}
	return p, nil
}
