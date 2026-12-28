package historico

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

// Reconciliacao é a resposta do contrato: o resumo de todas as categorias, a página e a assinatura do conjunto.
type Reconciliacao struct {
	Resumo        map[string]int      `json:"resumo"`
	Itens         []ItemReconciliacao `json:"itens"`
	ProximoCursor string              `json:"proximoCursor,omitempty"`
	Assinatura    string              `json:"assinatura"`
}

// cursorReconciliacao é o último ID entregue, preso à fotografia e à categoria. Sem cifra: a rota é só do admin,
// que vê tudo do escritório; adulterar só muda o ponto de partida dentro do que ele já pode ler.
type cursorReconciliacao struct {
	Fotografia string `json:"f"`
	Categoria  string `json:"c"`
	Ultimo     string `json:"u"`
}

func lerCursorReconciliacao(s string, foto pgtype.UUID, categoria string) (string, error) {
	if s == "" {
		return "", nil
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	var c cursorReconciliacao
	if err != nil || json.Unmarshal(b, &c) != nil || c.Fotografia != foto.String() || c.Categoria != categoria || c.Ultimo == "" {
		return "", ErrCursorInvalido
	}
	return c.Ultimo, nil
}

func escreverCursorReconciliacao(foto pgtype.UUID, categoria, ultimo string) string {
	b, _ := json.Marshal(cursorReconciliacao{Fotografia: foto.String(), Categoria: categoria, Ultimo: ultimo})
	return base64.RawURLEncoding.EncodeToString(b)
}

// paginarReconciliacao filtra pela categoria e corta a página depois do cursor; itens já vêm ordenados por ID.
func paginarReconciliacao(todos []ItemReconciliacao, foto pgtype.UUID, categoria, cursor string, tamanho int) (Reconciliacao, error) {
	depois, err := lerCursorReconciliacao(cursor, foto, categoria)
	if err != nil {
		return Reconciliacao{}, err
	}
	filtrados := make([]ItemReconciliacao, 0, len(todos))
	for _, it := range todos {
		if categoria == "" || it.Categoria == categoria {
			filtrados = append(filtrados, it)
		}
	}
	r := Reconciliacao{Resumo: resumir(todos), Itens: []ItemReconciliacao{}, Assinatura: assinarReconciliacao(foto, categoria, filtrados)}
	for _, it := range filtrados {
		if it.IDExterno <= depois {
			continue
		}
		if len(r.Itens) == tamanho {
			r.ProximoCursor = escreverCursorReconciliacao(foto, categoria, r.Itens[len(r.Itens)-1].IDExterno)
			break
		}
		r.Itens = append(r.Itens, it)
	}
	return r, nil
}

// assinarReconciliacao: sha256 da fotografia, da categoria e de cada ID com categoria, causa e divergências, em
// ordem de ID; o mesmo cruzamento dá a mesma assinatura em qualquer página.
func assinarReconciliacao(foto pgtype.UUID, categoria string, itens []ItemReconciliacao) string {
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "%s|%s\n", foto.String(), categoria)
	for _, it := range itens {
		d, _ := json.Marshal(it.Divergencias)
		_, _ = fmt.Fprintf(h, "%s|%s|%s|%s\n", it.IDExterno, it.Categoria, it.Causa, d)
	}
	return hex.EncodeToString(h.Sum(nil))
}
