package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/financeiro"
)

// Item 29: janela aberta manda texto; fechada ou nunca aberta manda o template; sem template aprovado, ErrSemTemplate.
func TestEnvioDaCobranca(t *testing.T) {
	agora := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	p := financeiro.PedidoCobranca{Texto: "Olá", Valores: map[string]string{"1": "Maria"}}
	aprovado := func(context.Context, pgtype.UUID) (conversa.Modelo, bool, error) {
		return conversa.Modelo{Suportado: true}, true, nil
	}
	ausente := func(context.Context, pgtype.UUID) (conversa.Modelo, bool, error) {
		return conversa.Modelo{}, false, nil
	}
	naoSuportado := func(context.Context, pgtype.UUID) (conversa.Modelo, bool, error) { return conversa.Modelo{}, true, nil }
	casos := []struct {
		nome      string
		janela    time.Time
		template  func(context.Context, pgtype.UUID) (conversa.Modelo, bool, error)
		comModelo bool
		erro      error
	}{
		{"janela aberta: texto", agora.Add(time.Hour), ausente, false, nil},
		{"janela fechada: template", agora.Add(-time.Minute), aprovado, true, nil},
		{"nunca abriu: template", time.Time{}, aprovado, true, nil},
		{"fechada sem template", agora.Add(-time.Minute), ausente, false, financeiro.ErrSemTemplate},
		{"fechada com template não suportado", agora.Add(-time.Minute), naoSuportado, false, financeiro.ErrSemTemplate},
	}
	for _, c := range casos {
		e, err := envioDaCobranca(t.Context(), p, c.janela, agora, c.template)
		if !errors.Is(err, c.erro) || (err == nil && (e.Template != nil) != c.comModelo) || (err == nil && e.Texto != "Olá") {
			t.Errorf("%s: envio %+v, erro %v", c.nome, e, err)
		}
	}
}
