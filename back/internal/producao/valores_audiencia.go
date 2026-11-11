package producao

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia"
)

// valoresDaAudiencia preenche processo_vara e testemunhas_lista com a audiência do tenant da sessão (spec 033,
// cenário 27). Audiência de outro escritório é ErrAudienciaNaoEncontrada; sem testemunhas o marcador fica
// [testemunhas_lista] para a revisão, como no NM ONE (useProducaoJuridica.ts:329).
func valoresDaAudiencia(ctx context.Context, b Banco, tenantID, audienciaID pgtype.UUID, v map[string]string) error {
	if !audienciaID.Valid {
		return nil
	}
	a, err := audiencia.Ver(ctx, b, tenantID, audienciaID)
	if errors.Is(err, audiencia.ErrNaoEncontrada) {
		return ErrAudienciaNaoEncontrada
	}
	if err != nil {
		return fmt.Errorf("ler audiência: %w", err)
	}
	if a.Vara != "" {
		v["processo_vara"] = a.Vara
	}
	ts, err := audiencia.ListarTestemunhas(ctx, b, tenantID, audienciaID)
	if err != nil {
		return fmt.Errorf("listar testemunhas: %w", err)
	}
	if lista := ListaDeTestemunhas(ts); lista != "" {
		v["testemunhas_lista"] = lista
	}
	return nil
}

// ListaDeTestemunhas numera uma por linha: "1. Nome — CPF 000, endereço" (formato do NM ONE).
func ListaDeTestemunhas(ts []audiencia.Testemunha) string {
	linhas := make([]string, 0, len(ts))
	for i, t := range ts {
		var partes []string
		if t.Cpf != "" {
			partes = append(partes, "CPF "+t.Cpf)
		}
		if t.Endereco != "" {
			partes = append(partes, t.Endereco)
		}
		l := strconv.Itoa(i+1) + ". " + t.Nome
		if len(partes) > 0 {
			l += " — " + strings.Join(partes, ", ")
		}
		linhas = append(linhas, l)
	}
	return strings.Join(linhas, "\n")
}
