package main

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Voz do Caco (spec 079): a resposta do agente da equipe falada pela OpenAI, com o teto de IA do agente interno.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		f := falanteComTeto{fala.NovoOpenAI(d.m.chaves.Fonte().De(chaves.OpenAI), &http.Client{}), tetoDe(d.cfg, d.pool, "voz")}
		return chat.RotasVozCaco(d.usuarios.Validador(), d.pool, d.e.midias, f)
	})
}

type falanteComTeto struct {
	o    *fala.OpenAI
	teto orquestrador.Teto
}

var errTetoVoz = errors.New("teto de IA do mês")

// Falar recusa com o teto estourado e soma o custo estimado de cada fala gerada.
func (f falanteComTeto) Falar(ctx context.Context, tenant pgtype.UUID, texto string) ([]byte, error) {
	if f.teto.Estourado(ctx, tenant) {
		return nil, errTetoVoz
	}
	audio, centavos, err := f.o.Falar(ctx, texto)
	if err == nil {
		f.teto.Somar(ctx, tenant, centavos)
	}
	return audio, err
}
