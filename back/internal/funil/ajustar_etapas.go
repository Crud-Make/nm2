package funil

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// maxEtapas é o maxItems do contrato; o catálogo do NM ONE tem 10 (item 3).
const maxEtapas = 20

var padraoChave = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// ErrAjusteInvalido vira 422: lista que deixa etapa de fora, repete chave, desliga todas ou tem campo fora da regra.
var ErrAjusteInvalido = errors.New("ajuste de etapas inválido")

// AjusteEtapa é um item do PUT: a chave existente muda, a nova vira etapa própria; a ordem é a posição na lista.
type AjusteEtapa struct {
	Chave     string `json:"chave"`
	Rotulo    string `json:"rotulo"`
	Descricao string `json:"descricao"`
	Ativa     bool   `json:"ativa"`
}

// AjustarEtapas grava a lista inteira numa transação; nenhuma etapa é apagada, porque contato pode estar nela (item 2).
func AjustarEtapas(ctx context.Context, b Transacional, tenant pgtype.UUID, lista []AjusteEtapa) ([]Etapa, error) {
	p, err := paramsDoAjuste(tenant, lista)
	if err != nil {
		return nil, err
	}
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.SemearEtapas(ctx, tenant); err != nil {
			return fmt.Errorf("semear etapas: %w", err)
		}
		if err := q.GravarEtapas(ctx, p); err != nil {
			return fmt.Errorf("gravar etapas: %w", err)
		}
		total, err := q.ContarEtapas(ctx, tenant)
		if err != nil {
			return fmt.Errorf("contar etapas: %w", err)
		}
		if total != int64(len(lista)) {
			return ErrAjusteInvalido // a lista deixou de fora uma etapa que existe
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return Etapas(ctx, b, tenant)
}

func paramsDoAjuste(tenant pgtype.UUID, lista []AjusteEtapa) (db.GravarEtapasParams, error) {
	p := db.GravarEtapasParams{TenantID: tenant}
	vistas, ativas := map[string]bool{}, 0
	if len(lista) == 0 || len(lista) > maxEtapas {
		return p, ErrAjusteInvalido
	}
	for i, e := range lista {
		rotulo := strings.TrimSpace(e.Rotulo)
		if !padraoChave.MatchString(e.Chave) || vistas[e.Chave] || rotulo == "" || utf8.RuneCountInString(rotulo) > 40 ||
			utf8.RuneCountInString(e.Descricao) > 200 || strings.ContainsRune(rotulo+e.Descricao, 0) {
			return p, ErrAjusteInvalido
		}
		vistas[e.Chave] = true
		if e.Ativa {
			ativas++
		}
		p.Chaves, p.Rotulos, p.Descricoes = append(p.Chaves, e.Chave), append(p.Rotulos, rotulo), append(p.Descricoes, e.Descricao)
		p.Ordens, p.Ativas = append(p.Ordens, int32(i)), append(p.Ativas, e.Ativa)
	}
	if ativas == 0 {
		return p, ErrAjusteInvalido // o quadro nunca fica sem coluna (item 2)
	}
	return p, nil
}

func ajustarEtapasHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Etapas []AjusteEtapa `json:"etapas"`
		}
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		etapas, err := AjustarEtapas(r.Context(), b, tenant, c.Etapas)
		if errors.Is(err, ErrAjusteInvalido) {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Lista de etapas inválida: mande todas, com chave única e ao menos uma ligada")
			return
		}
		if err != nil {
			falhar(w, r, "ajustar etapas", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": etapas})
	}
}
