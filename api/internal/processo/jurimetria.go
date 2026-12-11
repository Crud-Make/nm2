package processo

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// naoInformado nomeia o grupo do processo sem o campo preenchido.
const naoInformado = "Não informado"

// Jurimetria é a estatística dos processos do próprio escritório (spec 066-F). Só o que a tabela tem: vara, tribunal
// (do número CNJ), área, situação, posição do cliente e os dias da primeira movimentação até a primeira sentença.
type Jurimetria struct {
	Total                int     `json:"total"`
	ComSentenca          int     `json:"comSentenca"`
	MediaDiasAteSentenca *int    `json:"mediaDiasAteSentenca,omitempty"`
	PorVara              []Grupo `json:"porVara"`
	PorTribunal          []Grupo `json:"porTribunal"`
	PorArea              []Grupo `json:"porArea"`
	PorSituacao          []Grupo `json:"porSituacao"`
	PorPosicao           []Grupo `json:"porPosicao"`
}

// Grupo é uma linha das tabelas da jurimetria.
type Grupo struct {
	Nome                 string `json:"nome"`
	Total                int    `json:"total"`
	ComSentenca          int    `json:"comSentenca"`
	MediaDiasAteSentenca *int   `json:"mediaDiasAteSentenca,omitempty"`
}

// FiltroJurimetria corta os processos; vazio não filtra. Tribunal é a sigla (ex.: TJSP).
type FiltroJurimetria struct {
	Vara, Tribunal, Area, Situacao string
}

type linhaJuri struct {
	contato                                 pgtype.UUID
	vara, tribunal, area, situacao, posicao string
	dias                                    int
	sentenciado                             bool
}

// shortcut: agrupa em memória todos os processos do escritório; trocar por GROUP BY se passar de dezenas de milhares.
func lerLinhasJuri(ctx context.Context, b Banco, tenant pgtype.UUID) ([]linhaJuri, error) {
	rows, err := db.New(b).ListarProcessosJurimetria(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("listar processos da jurimetria: %w", err)
	}
	out := make([]linhaJuri, 0, len(rows))
	for _, r := range rows {
		l := linhaJuri{contato: r.ContatoID, vara: textoOu(r.Vara), area: textoOu(r.Area), situacao: r.Situacao,
			posicao: textoOu(r.PosicaoCliente), tribunal: Tribunal("0000000000000" + r.Segmento + "0000")}
		if l.tribunal == "" {
			l.tribunal = naoInformado
		}
		if r.Inicio.Valid && r.Sentenca.Valid {
			l.sentenciado, l.dias = true, int(r.Sentenca.Time.Sub(r.Inicio.Time).Hours()/24)
		}
		out = append(out, l)
	}
	return out, nil
}

func textoOu(t pgtype.Text) string {
	if s := strings.TrimSpace(t.String); t.Valid && s != "" {
		return s
	}
	return naoInformado
}

// LerJurimetria soma a estatística do escritório com o filtro.
func LerJurimetria(ctx context.Context, b Banco, tenant pgtype.UUID, f FiltroJurimetria) (Jurimetria, error) {
	linhas, err := lerLinhasJuri(ctx, b, tenant)
	if err != nil {
		return Jurimetria{}, err
	}
	return somarJuri(slices.DeleteFunc(linhas, func(l linhaJuri) bool { return !f.aceita(l) })), nil
}

func (f FiltroJurimetria) aceita(l linhaJuri) bool {
	igual := func(filtro, valor string) bool { return filtro == "" || strings.EqualFold(filtro, valor) }
	return igual(f.Vara, l.vara) && igual(f.Tribunal, l.tribunal) && igual(f.Area, l.area) && igual(f.Situacao, l.situacao)
}

func somarJuri(linhas []linhaJuri) Jurimetria {
	tudo := agrupar(linhas, func(linhaJuri) string { return "" })
	j := Jurimetria{
		PorVara:     agrupar(linhas, func(l linhaJuri) string { return l.vara }),
		PorTribunal: agrupar(linhas, func(l linhaJuri) string { return l.tribunal }),
		PorArea:     agrupar(linhas, func(l linhaJuri) string { return l.area }),
		PorSituacao: agrupar(linhas, func(l linhaJuri) string { return l.situacao }),
		PorPosicao:  agrupar(linhas, func(l linhaJuri) string { return l.posicao }),
	}
	if len(tudo) == 1 {
		j.Total, j.ComSentenca, j.MediaDiasAteSentenca = tudo[0].Total, tudo[0].ComSentenca, tudo[0].MediaDiasAteSentenca
	}
	return j
}

// agrupar devolve os grupos do maior para o menor, com a média de dias só dos que têm sentença.
func agrupar(linhas []linhaJuri, chave func(linhaJuri) string) []Grupo {
	idx := map[string]int{}
	grupos := []Grupo{}
	somaDias := []int{}
	for _, l := range linhas {
		k := chave(l)
		i, ok := idx[k]
		if !ok {
			i = len(grupos)
			idx[k] = i
			grupos = append(grupos, Grupo{Nome: k})
			somaDias = append(somaDias, 0)
		}
		grupos[i].Total++
		if l.sentenciado {
			grupos[i].ComSentenca++
			somaDias[i] += l.dias
		}
	}
	for i := range grupos {
		if grupos[i].ComSentenca > 0 {
			m := somaDias[i] / grupos[i].ComSentenca
			grupos[i].MediaDiasAteSentenca = &m
		}
	}
	slices.SortFunc(grupos, func(a, b Grupo) int { return cmp.Or(b.Total-a.Total, strings.Compare(a.Nome, b.Nome)) })
	return grupos
}

// ResumoJurimetria é o texto curto que entra no contexto da minuta (spec 066-F): para cada vara e área dos processos
// do cliente, os números do escritório nelas. Sem processo com vara ou área, vazio. Só agregados, sem dado pessoal.
func ResumoJurimetria(ctx context.Context, b Banco, tenant, contato pgtype.UUID) (string, error) {
	linhas, err := lerLinhasJuri(ctx, b, tenant)
	if err != nil {
		return "", err
	}
	var varas, areas []string
	for _, l := range linhas {
		if l.contato != contato {
			continue
		}
		if l.vara != naoInformado && !slices.Contains(varas, l.vara) {
			varas = append(varas, l.vara)
		}
		if l.area != naoInformado && !slices.Contains(areas, l.area) {
			areas = append(areas, l.area)
		}
	}
	var s strings.Builder
	linhaResumo(&s, "Vara", varas, linhas, func(l linhaJuri) string { return l.vara })
	linhaResumo(&s, "Área", areas, linhas, func(l linhaJuri) string { return l.area })
	return s.String(), nil
}

func linhaResumo(s *strings.Builder, rotulo string, nomes []string, linhas []linhaJuri, chave func(linhaJuri) string) {
	for _, g := range agrupar(linhas, chave) {
		if !slices.Contains(nomes, g.Nome) {
			continue
		}
		fmt.Fprintf(s, "- %s %s: %d processo(s) do escritório, %d com sentença", rotulo, g.Nome, g.Total, g.ComSentenca)
		if g.MediaDiasAteSentenca != nil {
			fmt.Fprintf(s, ", média de %d dias da primeira movimentação até a sentença", *g.MediaDiasAteSentenca)
		}
		s.WriteString(".\n")
	}
}

func jurimetriaHTTP(pool Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		q := r.URL.Query()
		j, err := LerJurimetria(r.Context(), pool, tenant, FiltroJurimetria{
			Vara: q.Get("vara"), Tribunal: q.Get("tribunal"), Area: q.Get("area"), Situacao: q.Get("situacao"),
		})
		if err != nil {
			falhar(w, r, "ler jurimetria", err)
			return
		}
		responder(w, j)
	}
}
