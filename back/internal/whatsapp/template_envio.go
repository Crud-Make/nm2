package whatsapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/whatsapp/internal/db"
)

// payloadTemplate é o objeto template do POST /{phone-number-id}/messages: nome, idioma e o corpo com os parâmetros.
// Template nomeado leva parameter_name em cada parâmetro; posicional só o texto, na ordem do corpo.
func payloadTemplate(t *conversa.EnvioTemplate) map[string]any {
	saida := map[string]any{"name": t.Nome, "language": map[string]string{"code": t.Idioma}}
	if len(t.Parametros) == 0 {
		return saida
	}
	params := make([]map[string]string, 0, len(t.Parametros))
	for _, p := range t.Parametros {
		item := map[string]string{"type": "text", "text": p.Valor}
		if t.Nomeado {
			item["parameter_name"] = p.Nome
		}
		params = append(params, item)
	}
	saida["components"] = []any{map[string]any{"type": "body", "parameters": params}}
	return saida
}

// Modelo entrega o template ao envio (conversa.Modelos); de outro escritório, não encontrado.
func (t *Templates) Modelo(ctx context.Context, tenantID, id pgtype.UUID) (conversa.Modelo, error) {
	l, err := db.New(t.pool).TemplatePorID(ctx, db.TemplatePorIDParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return conversa.Modelo{}, conversa.ErrModeloNaoEncontrado
	}
	if err != nil {
		return conversa.Modelo{}, fmt.Errorf("template por id: %w", err)
	}
	var c conteudoTemplate
	if err := json.Unmarshal(l.Componentes, &c); err != nil {
		return conversa.Modelo{}, fmt.Errorf("componentes do template %s: %w", l.ID.String(), err)
	}
	d := derivar(c)
	nomes := make([]string, 0, len(d.Variaveis))
	for _, v := range d.Variaveis {
		nomes = append(nomes, v.Nome)
	}
	return conversa.Modelo{
		ID: l.ID, Nome: l.Nome, Idioma: l.Idioma, Situacao: l.Situacao, Texto: d.Texto,
		Variaveis: nomes, Nomeado: d.Nomeado, Suportado: d.Suportado,
	}, nil
}
