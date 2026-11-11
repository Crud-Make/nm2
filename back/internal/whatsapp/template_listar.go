package whatsapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/back/internal/whatsapp/internal/db"
)

// ErrMetaIndisponivel vira 503: a Meta não respondeu e não há nada espelhado para mostrar.
var ErrMetaIndisponivel = errors.New("meta indisponível e nenhum template espelhado")

// TemplateJSON é o schema Template do contrato.
type TemplateJSON struct {
	ID           string     `json:"id"`
	Nome         string     `json:"nome"`
	Idioma       string     `json:"idioma"`
	Categoria    string     `json:"categoria"`
	Situacao     string     `json:"situacao"`
	MotivoRecusa string     `json:"motivoRecusa,omitempty"`
	Texto        string     `json:"texto"`
	Variaveis    []Variavel `json:"variaveis"`
}

// linhaTemplate é a linha do espelho, igual nas três consultas do sqlc.
type linhaTemplate struct {
	ID             pgtype.UUID
	WabaID         string
	MetaID         string
	Nome           string
	Idioma         string
	Categoria      string
	Situacao       string
	MotivoRecusa   pgtype.Text
	Componentes    []byte
	SincronizadoEm pgtype.Timestamptz
}

func (l linhaTemplate) derivado() (Derivado, error) {
	var c conteudoTemplate
	if err := json.Unmarshal(l.Componentes, &c); err != nil {
		return Derivado{}, fmt.Errorf("componentes do template %s: %w", l.ID.String(), err)
	}
	return derivar(c), nil
}

func (l linhaTemplate) json() (TemplateJSON, error) {
	d, err := l.derivado()
	if err != nil {
		return TemplateJSON{}, err
	}
	vars := d.Variaveis
	if vars == nil {
		vars = []Variavel{}
	}
	return TemplateJSON{
		ID: l.ID.String(), Nome: l.Nome, Idioma: l.Idioma, Categoria: l.Categoria, Situacao: l.Situacao,
		MotivoRecusa: l.MotivoRecusa.String, Texto: d.Texto, Variaveis: vars,
	}, nil
}

// Listar devolve o espelho; se a última leitura da Meta tem mais de 5 min, lê de novo antes (spec 009, item 4).
// Meta fora do ar com algo espelhado: devolve o espelho. Sem nada espelhado: ErrMetaIndisponivel.
func (t *Templates) Listar(ctx context.Context, tenantID pgtype.UUID) ([]TemplateJSON, error) {
	q := db.New(t.pool)
	ultima, err := q.UltimaSincronizacao(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("última sincronização de templates: %w", err)
	}
	var falhaMeta error
	if t.agora().Sub(ultima.Time) > frescorDaLista {
		if falhaMeta = t.Sincronizar(ctx, tenantID); falhaMeta != nil {
			slog.WarnContext(ctx, "templates: sincronizar ao abrir", "tenant_id", tenantID.String(), "erro", falhaMeta)
		}
	}
	linhas, err := q.ListarTemplates(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listar templates: %w", err)
	}
	if len(linhas) == 0 && falhaMeta != nil && !errors.Is(falhaMeta, meta.ErrSemCredencial) {
		return nil, ErrMetaIndisponivel
	}
	itens := make([]TemplateJSON, 0, len(linhas))
	for _, l := range linhas {
		j, err := linhaTemplate(l).json()
		if err != nil {
			return nil, err
		}
		itens = append(itens, j)
	}
	return itens, nil
}
