package registros

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
)

// entidadeClickUp é o único valor do enum entidade na v1 (spec 094).
const entidadeClickUp = "clickup_tarefa"

var errEntrada = errors.New("registros: entrada fora do esquema")

// intervalo e filtros espelham o schema ConsultaRegistros: o decodificador recusa campo que o contrato não tem.
type intervalo struct {
	De  string `json:"de,omitempty"`
	Ate string `json:"ate,omitempty"`
}

type filtros struct {
	Espacos              []string   `json:"espacos,omitempty"`
	Pastas               []string   `json:"pastas,omitempty"`
	Listas               []string   `json:"listas,omitempty"`
	Status               []string   `json:"status,omitempty"`
	Prioridades          []string   `json:"prioridades,omitempty"`
	Responsaveis         []string   `json:"responsaveis,omitempty"`
	SituacaoResponsaveis []string   `json:"situacaoResponsaveis,omitempty"`
	SituacaoPrazo        []string   `json:"situacaoPrazo,omitempty"`
	Prazo                *intervalo `json:"prazo,omitempty"`
	Inicio               *intervalo `json:"inicio,omitempty"`
	Arquivada            []string   `json:"arquivada,omitempty"`
	ValidacaoOperacional []string   `json:"validacaoOperacional,omitempty"`
	IDs                  []string   `json:"ids,omitempty"`
}

// consulta é a entrada de contar_registros e listar_registros (os três últimos só no listar).
type consulta struct {
	Entidade     string   `json:"entidade"`
	Base         string   `json:"base,omitempty"`
	FotografiaID string   `json:"fotografiaId,omitempty"`
	Filtros      *filtros `json:"filtros,omitempty"`
	AgruparPor   string   `json:"agruparPor,omitempty"`
	Ordenar      string   `json:"ordenar,omitempty"`
	Cursor       string   `json:"cursor,omitempty"`
	Tamanho      int      `json:"tamanho,omitempty"`
}

// valores é a entrada de valores_dos_filtros; reconciliacao, a de reconciliar_fotografia.
type valores struct {
	Entidade     string `json:"entidade"`
	Base         string `json:"base,omitempty"`
	FotografiaID string `json:"fotografiaId,omitempty"`
}

type reconciliacao struct {
	FotografiaID string `json:"fotografiaId"`
	Categoria    string `json:"categoria,omitempty"`
	Cursor       string `json:"cursor,omitempty"`
	Tamanho      int    `json:"tamanho,omitempty"`
}

var (
	bases       = []string{"", "historico", "atual"}
	agrupar     = []string{"", "espaco", "pasta", "lista", "status", "prioridade", "responsavel", "situacao_prazo", "mes_prazo", "validacao_operacional"}
	ordens      = []string{"", "linha", "prazo", "id"}
	categorias  = []string{"", "em_todos", "so_historico", "fora_do_historico", "metadado_divergente"}
	situacoesR  = []string{"com_responsavel", "lista_vazia", "nulo"}
	situacoesP  = []string{"valido", "nulo", "texto_nao_data"}
	semCriterio = []string(nil)
)

// ler decodifica a entrada do modelo recusando campo fora do esquema e lixo depois do objeto.
func ler(entrada json.RawMessage, v any) error {
	d := json.NewDecoder(bytes.NewReader(entrada))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return fmt.Errorf("%w: %w", errEntrada, err)
	}
	if d.More() {
		return errEntrada
	}
	return nil
}

// validar confere os enums e os tamanhos do contrato; o módulo historico ainda resolve os nomes.
func (c consulta) validar(listar bool) error {
	ok := c.Entidade == entidadeClickUp && slices.Contains(bases, c.Base) && slices.Contains(agrupar, c.AgruparPor) &&
		uuidOuVazio(c.FotografiaID) && slices.Contains(ordens, c.Ordenar) && len(c.Cursor) <= 1000 &&
		c.Tamanho >= 0 && c.Tamanho <= 50
	if !listar {
		ok = ok && c.Ordenar == "" && c.Cursor == "" && c.Tamanho == 0
	}
	if !ok || (c.Filtros != nil && !c.Filtros.validos()) {
		return errEntrada
	}
	return nil
}

func (f filtros) validos() bool {
	textos := [][]string{f.Espacos, f.Pastas, f.Listas, f.Status, f.Prioridades, f.Responsaveis, f.Arquivada, f.ValidacaoOperacional}
	for _, t := range textos {
		if !lista(t, 20, 0, 200, semCriterio) {
			return false
		}
	}
	return lista(f.IDs, 100, 1, 40, semCriterio) && lista(f.SituacaoResponsaveis, 3, 1, 40, situacoesR) &&
		lista(f.SituacaoPrazo, 3, 1, 40, situacoesP)
}

// lista confere o máximo de itens, o tamanho de cada um, que nenhum traz caractere de controle (quebra de linha
// forjaria o rodapé) e, com enum, se cada item é dele.
func lista(vs []string, maxItens, minRunas, maxRunas int, enum []string) bool {
	if len(vs) > maxItens {
		return false
	}
	for _, v := range vs {
		n := utf8.RuneCountInString(v)
		if n < minRunas || n > maxRunas || (enum != nil && !slices.Contains(enum, v)) || strings.IndexFunc(v, unicode.IsControl) >= 0 {
			return false
		}
	}
	return true
}

func uuidOuVazio(s string) bool {
	var u pgtype.UUID
	return s == "" || u.Scan(s) == nil
}

func uuidDe(s string) pgtype.UUID {
	var u pgtype.UUID
	if s != "" {
		_ = u.Scan(s) // já validado; vazio fica inválido (a referência)
	}
	return u
}
