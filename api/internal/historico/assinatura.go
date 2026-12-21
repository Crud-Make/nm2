package historico

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// escopo é o que a pessoa pode ver agora, lido a cada chamada e nunca do cursor.
type escopo struct {
	admin    bool
	espacos  []pgtype.UUID
	areas    []string
	travados []pgtype.UUID
	validos  []pgtype.UUID
	versao   int64
}

// hash do escopo: papel, espaços, áreas, clientes travados e clientes válidos, ordenados e sem nomes (spec 094,
// cenário 23 e Fase 2, item 2): travar, destravar ou excluir um cliente muda o hash e o cursor dá 409.
func (e escopo) hash(papel sessao.Papel) string {
	return somaHex(string(papel), idsOrdenados(e.espacos), strings.Join(ordenados(e.areas), ","),
		idsOrdenados(e.travados), idsOrdenados(e.validos))
}

// idsOrdenados une os ids em texto, ordenados, para o hash não depender da ordem da leitura.
func idsOrdenados(ids []pgtype.UUID) string {
	s := make([]string, 0, len(ids))
	for _, id := range ids {
		s = append(s, id.String())
	}
	slices.Sort(s)
	return strings.Join(s, ",")
}

// consultaNormalizada é a consulta sem o texto livre da pessoa: filtros já resolvidos nos valores do arquivo.
type consultaNormalizada struct {
	Entidade   string          `json:"entidade"`
	Base       string          `json:"base"`
	Fotografia string          `json:"fotografia,omitempty"`
	Filtros    filtroResolvido `json:"filtros"`
	AgruparPor string          `json:"agruparPor,omitempty"`
	Ordenar    string          `json:"ordenar,omitempty"`
}

func (c consultaNormalizada) json() string {
	b, err := json.Marshal(c)
	if err != nil {
		return fmt.Sprint(c) // não falha: só tipos simples
	}
	return string(b)
}

// hashPedido prende o cursor à consulta como foi pedida (sem acento e sem caixa), não à resolução de agora.
func hashPedido(c Consulta, base, fotografia, ordenar string) string {
	f := c.Filtros
	norm := func(v []string) []string {
		s := make([]string, 0, len(v))
		for _, x := range v {
			s = append(s, normalizarFiltro(x))
		}
		return ordenados(s)
	}
	for _, p := range []*[]string{&f.Espacos, &f.Pastas, &f.Listas, &f.Status, &f.Prioridades, &f.Responsaveis,
		&f.Arquivada, &f.ValidacaoOperacional, &f.SituacaoPrazo, &f.SituacaoResponsaveis, &f.IDs} {
		*p = norm(*p)
	}
	b, err := json.Marshal(f)
	if err != nil {
		return ""
	}
	return somaHex(c.Entidade, base, fotografia, string(b), c.AgruparPor, ordenar)
}

// assinar: fotografia, sha256 do arquivo, consulta normalizada, escopo e o hash do conteúdo contado; total entra
// para a lista assinar a página junto com o total (spec 094, cenário 23).
func assinar(fotografia, sha string, c consultaNormalizada, escopoHash, conteudo string, total int) string {
	return somaHex(fotografia, sha, c.json(), escopoHash, conteudo, fmt.Sprint(total))
}

// hashConteudo é o sha256 hex dos pares id:conteúdo ordenados por id e unidos por vírgula, a mesma conta da query
// ContarRegistrosHistoricos.
func hashConteudo(linhas []linhaConsulta) string {
	pares := make([]string, 0, len(linhas))
	for _, l := range linhas {
		pares = append(pares, l.item.IDExterno+":"+l.conteudo)
	}
	slices.Sort(pares)
	soma := sha256.Sum256([]byte(strings.Join(pares, ",")))
	return hex.EncodeToString(soma[:])
}

// somaHex separa as partes por um byte que não aparece em texto, para "ab"+"c" não colidir com "a"+"bc".
func somaHex(partes ...string) string {
	h := sha256.New()
	for _, p := range partes {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}
