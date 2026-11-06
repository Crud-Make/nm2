package busca

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// nomeDoTipo é o rótulo que a IA lê em cada trecho (ia-busca/index.ts:49-62).
var nomeDoTipo = map[string]string{
	"contato": "Contato", "processo": "Processo", "mensagem": "Conversa de WhatsApp", "tarefa": "Tarefa",
}

type parecerIA struct {
	Resposta string `json:"resposta"`
	Achados  []struct {
		N             int    `json:"n"`
		PorQueImporta string `json:"por_que_importa"`
	} `json:"achados"`
	NaoEncontrei *string  `json:"nao_encontrei"`
	BuscarTambem []string `json:"buscar_tambem"`
}

// parecer escolhe um pouco de cada tipo, pede o parecer e sobe os achados (ia-busca/index.ts:214-293).
func (s *Investigador) parecer(ctx context.Context, tenant pgtype.UUID, antes, texto string, inv *Investigacao) {
	lidos := rodizio(inv.Resultados)
	var lista strings.Builder
	for i, r := range lidos {
		quando := "s/ data"
		if r.Quando != nil {
			quando = (*r.Quando)[:10]
		}
		fmt.Fprintf(&lista, "[%d] %s · %s · %s\n%s\n\n", i+1, nomeDoTipo[r.Tipo], r.Titulo, quando, cortar(r.Trecho, 260))
	}
	var p parecerIA
	if !s.perguntar(ctx, tenant, instrucaoParecer, antes+"PERGUNTA: "+texto+"\n\nTRECHOS:\n"+lista.String(), 1100, &p) {
		inv.Resposta = "Encontrei os trechos abaixo, mas a IA não conseguiu escrever o parecer agora. Tente de novo em alguns segundos."
		return
	}
	inv.Resposta, inv.NaoEncontrei = strings.TrimSpace(p.Resposta), p.NaoEncontrei
	if len(p.BuscarTambem) > maxSugestoes {
		p.BuscarTambem = p.BuscarTambem[:maxSugestoes]
	}
	if p.BuscarTambem != nil {
		inv.BuscarTambem = p.BuscarTambem
	}
	// Número citado que não existe na lista é invenção: sai (ia-busca/index.ts:295-296).
	var topo []Resultado
	usados := map[string]bool{}
	for _, a := range p.Achados {
		if a.N < 1 || a.N > len(lidos) || len(topo) == maxAchados || usados[chave(lidos[a.N-1])] {
			continue
		}
		r, n, motivo := lidos[a.N-1], a.N, a.PorQueImporta
		r.Numero, r.PorQueImporta = &n, &motivo
		usados[chave(r)] = true
		topo = append(topo, r)
	}
	for _, r := range inv.Resultados {
		if !usados[chave(r)] {
			topo = append(topo, r)
		}
	}
	inv.Resultados = topo
}

func chave(r Resultado) string { return r.Tipo + "|" + r.ID }

// rodizio pega um de cada tipo por rodada, até maxParaIA (ia-busca/index.ts:215-228).
func rodizio(rs []Resultado) []Resultado {
	var ordem []string
	porTipo := map[string][]Resultado{}
	for _, r := range rs {
		if porTipo[r.Tipo] == nil {
			ordem = append(ordem, r.Tipo)
		}
		porTipo[r.Tipo] = append(porTipo[r.Tipo], r)
	}
	var out []Resultado
	for rodada := 0; len(out) < min(maxParaIA, len(rs)); rodada++ {
		for _, t := range ordem {
			if rodada < len(porTipo[t]) && len(out) < maxParaIA {
				out = append(out, porTipo[t][rodada])
			}
		}
	}
	return out
}
