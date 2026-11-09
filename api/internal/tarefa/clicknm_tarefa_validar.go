package tarefa

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"unicode/utf8"
)

// Títulos do 422 dos campos do ClickNM (spec 055-B).
const (
	tituloDescricaoRica = "Descrição em blocos inválida"
	tituloRecorrencia   = "Recorrência inválida"
	tituloEstimativa    = "Estimativa deve ser de 1 a 100000 minutos"
	tituloPontos        = "Pontos devem ser de 0 a 1000"
	tituloInicioPrazo   = "O início não pode ser depois do prazo"
)

// Limites da descrição rica (contrato DescricaoRica).
const (
	maxBlocos     = 500
	maxTextoBloco = 10000
	maxTextoTotal = 100000
	maxIDBloco    = 40
)

var (
	tiposDeBloco      = []string{"paragrafo", "titulo", "lista", "lista_numerada", "citacao", "codigo"}
	tiposRecorrencia  = []string{"diaria", "semanal", "mensal", "anual", "depois_de_fechar"}
	acoesRecorrencia  = []string{"nova", "reabrir"}
	copiasRecorrencia = []string{"descricaoRica", "responsaveis", "tags", "checklists", "subtarefas"}
)

// DescricaoRica é o schema DescricaoRica: blocos de texto com tipo.
type DescricaoRica struct {
	Blocos []BlocoDescricao `json:"blocos"`
}

// BlocoDescricao é um bloco da descrição rica.
type BlocoDescricao struct {
	ID    string `json:"id"`
	Tipo  string `json:"tipo"`
	Texto string `json:"texto"`
}

// Recorrencia é o schema RecorrenciaTarefa; a B1 só grava e valida, gerar a próxima é da B2.
type Recorrencia struct {
	Tipo      string   `json:"tipo"`
	Intervalo int      `json:"intervalo"`
	Dias      []int    `json:"dias,omitempty"`
	Dia       *int     `json:"dia,omitempty"`
	Acao      string   `json:"acao"`
	Copiar    []string `json:"copiar,omitempty"`
}

// estrito decodifica recusando campo fora do contrato também dentro do objeto (additionalProperties: false).
func estrito(b []byte, destino any) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return fmt.Errorf("campo fora do contrato: %w", err)
	}
	return nil
}

// UnmarshalJSON recusa campo fora do contrato nos blocos.
func (d *DescricaoRica) UnmarshalJSON(b []byte) error {
	type bruto DescricaoRica
	return estrito(b, (*bruto)(d))
}

// UnmarshalJSON recusa campo fora do contrato na regra.
func (r *Recorrencia) UnmarshalJSON(b []byte) error {
	type bruto Recorrencia
	return estrito(b, (*bruto)(r))
}

// valida confere tamanho, tipo e texto dos blocos (422); devolve o JSON a gravar.
func (d DescricaoRica) valida() ([]byte, string) {
	if d.Blocos == nil || len(d.Blocos) > maxBlocos {
		return nil, tituloDescricaoRica
	}
	total := 0
	for _, bl := range d.Blocos {
		n := utf8.RuneCountInString(bl.Texto)
		total += n
		ok := bl.ID != "" && utf8.RuneCountInString(bl.ID) <= maxIDBloco && slices.Contains(tiposDeBloco, bl.Tipo) &&
			n <= maxTextoBloco && !temNUL(bl.Texto) && !temNUL(bl.ID)
		if !ok || total > maxTextoTotal {
			return nil, tituloDescricaoRica
		}
	}
	b, _ := json.Marshal(d) // struct só com texto e slice: não falha
	return b, ""
}

// valida confere a regra de repetição (422); dias só no semanal e dia só no mensal.
func (r Recorrencia) valida() ([]byte, string) {
	ok := slices.Contains(tiposRecorrencia, r.Tipo) && r.Intervalo >= 1 && r.Intervalo <= 365 &&
		slices.Contains(acoesRecorrencia, r.Acao) && (r.Dias == nil || r.Tipo == "semanal") &&
		(r.Dia == nil || (r.Tipo == "mensal" && *r.Dia >= 1 && *r.Dia <= 31)) && unicos(r.Dias, 0, 6) && copiasValidas(r.Copiar)
	if !ok {
		return nil, tituloRecorrencia
	}
	b, _ := json.Marshal(r) // struct só com número e texto: não falha
	return b, ""
}

func unicos(dias []int, minimo, maximo int) bool {
	visto := map[int]bool{}
	for _, d := range dias {
		if d < minimo || d > maximo || visto[d] {
			return false
		}
		visto[d] = true
	}
	return len(dias) <= 7
}

func copiasValidas(cs []string) bool {
	visto := map[string]bool{}
	for _, c := range cs {
		if !slices.Contains(copiasRecorrencia, c) || visto[c] {
			return false
		}
		visto[c] = true
	}
	return true
}

// numeroInvalido confere estimativa (1–100000) e pontos (0–1000); nil = ausente.
func numeroInvalido(estimativa, pontos *int32) string {
	if estimativa != nil && (*estimativa < 1 || *estimativa > 100000) {
		return tituloEstimativa
	}
	if pontos != nil && (*pontos < 0 || *pontos > 1000) {
		return tituloPontos
	}
	return ""
}
