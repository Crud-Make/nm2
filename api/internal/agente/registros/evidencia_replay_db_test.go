package registros

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Critério de saída da etapa 1 da decisão 036: cada chamada das rodadas 3 (107 perguntas) e 2 (66) roda pelo Agente
// com a identidade do papel, e a evidência tem o mesmo total, grupos, IDs, base, assinatura e fotografia que o JSON
// que o modelo recebeu, lido aqui de forma independente (map genérico); todo campo de todo item tem estado, e o
// estado bate com o JSON. Qualquer divergência é listada.
type chamadaRodada struct {
	id    string
	quem  sessao.Identidade
	amb   *ambiente
	c     ia.Chamada
	ordem int
}

func chamadasDasRodadas(t *testing.T, a *ambiente) []chamadaRodada {
	t.Helper()
	af := ambienteComFalha(t, a)
	var out []chamadaRodada
	for _, it := range lerRodada3(t) {
		p, falho := perguntaDaRodada3(t, it)
		amb := a
		if falho {
			amb = af
		}
		quem := amb.atendente
		if p.admin {
			quem = amb.admin
		}
		for i, c := range amb.chamadasLocais(t, itemRodada2{Chamadas: it.Chamadas}) {
			out = append(out, chamadaRodada{id: "r3/" + it.id(), quem: quem, amb: amb, c: c, ordem: i + 1})
		}
	}
	for _, it := range lerRodada2(t) {
		quem := a.atendente
		if perguntaDaRodada2(t, it).admin {
			quem = a.admin
		}
		for i, c := range a.chamadasLocais(t, it) {
			out = append(out, chamadaRodada{id: fmt.Sprintf("r2/%d#%d", it.Bloco, it.Numero), quem: quem, amb: a, c: c, ordem: i + 1})
		}
	}
	return out
}

func TestEvidencia_ReplayRodadasSemDivergencia(t *testing.T) {
	a := novoAmbiente(t)
	var divergencias []string
	viuR329 := false
	cs := chamadasDasRodadas(t, a)
	for _, x := range cs {
		r, _ := New(x.amb.m, nil).Chamar(t.Context(), x.quem, x.c)
		e := evidenciaDe(x.ordem, x.c.Nome, x.c.Entrada, r)
		marcada := evidenciaDe(x.ordem, x.c.Nome, x.c.Entrada, marcarDado(comMarcaDeFonte(r, x.ordem)))
		ds := divergenciasDe(e, x.c, r)
		if !reflect.DeepEqual(e, marcada) {
			ds = append(ds, "a evidência do resultado marcado (como vai ao modelo) difere da do resultado cru")
		}
		for _, d := range ds {
			divergencias = append(divergencias, fmt.Sprintf("%s [%d] %s: %s", x.id, x.ordem, x.c.Nome, d))
		}
		if x.id == "r3/R3#29" {
			viuR329 = true
			exigePrazoTextoNaoData(t, e, "c04")
		}
	}
	if !viuR329 {
		t.Error("R3#29 não está no replay")
	}
	if len(cs) < 107 {
		t.Errorf("só %d chamadas", len(cs))
	}
	if len(divergencias) > 0 {
		t.Errorf("%d divergências evidência × JSON em %d chamadas:\n%s", len(divergencias), len(cs), strings.Join(divergencias, "\n"))
	}
	t.Logf("etapa 1: %d chamadas (rodadas 3 e 2), %d divergências", len(cs), len(divergencias))
}

func exigePrazoTextoNaoData(t *testing.T, e fatos.Evidencia, id string) {
	t.Helper()
	for _, it := range e.Itens {
		if it.ID != id {
			continue
		}
		c := it.Campos["prazo"]
		if c.Estado != fatos.EstadoTextoNaoData || c.Texto == nil || *c.Texto != naoRetornado || c.Instante != nil {
			t.Errorf("%s: prazo = %+v, quero texto_nao_data %q", id, c, naoRetornado)
		}
		return
	}
	t.Errorf("%s não veio na evidência", id)
}

// divergenciasDe compara a evidência com o JSON do resultado lido sem o adaptador.
func divergenciasDe(e fatos.Evidencia, c ia.Chamada, r ia.Resultado) []string {
	if r.Erro {
		return divergenciasDaRecusa(e)
	}
	var j map[string]any
	if err := json.Unmarshal([]byte(r.Conteudo), &j); err != nil {
		return []string{"JSON ilegível: " + err.Error()}
	}
	var ds []string
	dif := func(o string, quero, tenho any) {
		if !reflect.DeepEqual(quero, tenho) {
			ds = append(ds, fmt.Sprintf("%s: JSON %v, evidência %v", o, quero, tenho))
		}
	}
	dif("total", jNumero(j["total"]), e.Total)
	dif("base", baseEsperada(j, c), e.Base)
	dif("assinatura", jTexto(j["assinatura"]), e.Assinatura)
	dif("fotografia", fotografiaEsperada(j), fotografiaTida(e))
	dif("grupos", gruposEsperados(j), gruposTidos(e))
	dif("ids", idsEsperados(j), idsTidos(e))
	dif("valores", valoresEsperados(j), valoresTidos(e))
	if e.Recusa != nil || e.Tipo == "" {
		ds = append(ds, fmt.Sprintf("resultado ok virou tipo %q com recusa %v", e.Tipo, e.Recusa))
	}
	return append(ds, estadosDivergentes(j, e)...)
}

func divergenciasDaRecusa(e fatos.Evidencia) []string {
	var ds []string
	if e.Total != nil || len(e.Itens) > 0 || len(e.Grupos) > 0 {
		ds = append(ds, "recusa com número ou item")
	}
	switch {
	case e.Tipo == fatos.TipoAmbiguidade && len(e.Candidatos) == 0:
		ds = append(ds, "ambiguidade sem candidato")
	case e.Tipo == fatos.TipoRecusa && (e.Recusa == nil || e.Recusa.Frase == "" || e.Recusa.Classe == ""):
		ds = append(ds, "recusa sem classe ou frase")
	case e.Tipo != fatos.TipoAmbiguidade && e.Tipo != fatos.TipoRecusa:
		ds = append(ds, "erro virou tipo "+e.Tipo)
	}
	// "sha256" é o nome do campo na frase fixa do rastreio, não um número.
	if e.Recusa != nil && strings.IndexFunc(strings.ReplaceAll(e.Recusa.Frase, "sha256", ""), unicode.IsDigit) >= 0 {
		ds = append(ds, "frase de recusa com dígito")
	}
	return ds
}

func jNumero(v any) *int {
	f, ok := v.(float64)
	if !ok {
		return nil
	}
	n := int(f)
	return &n
}

func jTexto(v any) string { s, _ := v.(string); return s }

func baseEsperada(j map[string]any, c ia.Chamada) string {
	if b := jTexto(j["base"]); b != "" {
		return b
	}
	var m map[string]any
	_ = json.Unmarshal(c.Entrada, &m)
	if b := jTexto(m["base"]); b != "" && c.Nome != RastrearFotografia.Nome && c.Nome != ReconciliarFotografia.Nome {
		return b
	}
	return "historico"
}

func fotografiaEsperada(j map[string]any) [2]string {
	if f, ok := j["fotografia"].(map[string]any); ok {
		return [2]string{jTexto(f["id"]), jTexto(f["sha256"])}
	}
	return [2]string{jTexto(j["fotografiaId"]), jTexto(j["sha256"])}
}

func fotografiaTida(e fatos.Evidencia) [2]string {
	if e.Fotografia == nil {
		return [2]string{}
	}
	return [2]string{e.Fotografia.ID, e.Fotografia.Sha256}
}

func gruposEsperados(j map[string]any) []string {
	var out []string
	gs, _ := j["grupos"].([]any)
	for _, g := range gs {
		m, _ := g.(map[string]any)
		out = append(out, fmt.Sprintf("%s=%v", jTexto(m["rotulo"]), m["total"]))
	}
	if r, ok := j["resumo"].(map[string]any); ok {
		for k, v := range r {
			out = append(out, fmt.Sprintf("%s=%v", k, v))
		}
	}
	slices.Sort(out)
	return out
}

func gruposTidos(e fatos.Evidencia) []string {
	var out []string
	for _, g := range e.Grupos {
		out = append(out, fmt.Sprintf("%s=%v", g.Rotulo, float64(g.Total)))
	}
	slices.Sort(out)
	return out
}

func idsEsperados(j map[string]any) []string {
	var out []string
	its, _ := j["itens"].([]any)
	for _, it := range its {
		m, _ := it.(map[string]any)
		out = append(out, jTexto(m["idExterno"]))
	}
	return out
}

func idsTidos(e fatos.Evidencia) []string {
	var out []string
	for _, it := range e.Itens {
		out = append(out, it.ID)
	}
	return out
}

func valoresEsperados(j map[string]any) []string {
	var out []string
	ds, _ := j["dimensoes"].(map[string]any)
	for d, vs := range ds {
		l, _ := vs.([]any)
		for _, v := range l {
			if s := jTexto(v.(map[string]any)["valor"]); s != "" {
				out = append(out, d+"="+s)
			}
		}
	}
	slices.Sort(out)
	return out
}

func valoresTidos(e fatos.Evidencia) []string {
	var out []string
	for _, d := range e.Valores {
		for _, v := range d.Valores {
			out = append(out, d.Nome+"="+v)
		}
	}
	slices.Sort(out)
	return out
}

// estadosDivergentes: todo campo tem estado, e o estado do prazo, do início e dos responsáveis é o que o JSON diz.
func estadosDivergentes(j map[string]any, e fatos.Evidencia) []string {
	var ds []string
	its, _ := j["itens"].([]any)
	for i, it := range e.Itens {
		for nome, c := range it.Campos {
			if c.Estado == "" {
				ds = append(ds, fmt.Sprintf("%s.%s sem estado", it.ID, nome))
			}
		}
		if _, reconc := j["resumo"]; reconc || i >= len(its) {
			continue
		}
		m, _ := its[i].(map[string]any)
		ds = append(ds, estadosDoItem(it, m)...)
	}
	return ds
}

func estadosDoItem(it fatos.Item, m map[string]any) []string {
	var ds []string
	quero := func(campo, estado string) {
		if it.Campos[campo].Estado != estado {
			ds = append(ds, fmt.Sprintf("%s.%s: JSON diz %s, evidência %s", it.ID, campo, estado, it.Campos[campo].Estado))
		}
	}
	for _, c := range camposData {
		switch {
		case m[c.em] != nil:
			quero(c.nome, fatos.EstadoPreenchido)
		case m[c.naoData] != nil:
			quero(c.nome, fatos.EstadoTextoNaoData)
		default:
			quero(c.nome, fatos.EstadoNulo)
		}
	}
	switch l, ok := m["responsaveis"].([]any); {
	case !ok:
		quero("responsaveis", fatos.EstadoNulo)
	case len(l) == 0:
		quero("responsaveis", fatos.EstadoListaVazia)
	default:
		quero("responsaveis", fatos.EstadoPreenchido)
	}
	if want := len(camposTexto) + len(camposData) + 1; len(it.Campos) != want {
		ds = append(ds, fmt.Sprintf("%s: %d campos, quero %d", it.ID, len(it.Campos), want))
	}
	return ds
}
