package tarefa

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// maxRelacao é o teto de tarefas no valor do tipo relacao (spec 055-C).
const maxRelacao = 50

// mascararRelacoes troca a tarefa invisível do valor de relação por {"semAcesso":true}, numa query só, como a Atividade.
func mascararRelacoes(ctx context.Context, b Banco, quem sessao.Identidade, vs []ValorCampo, relacoes map[string]bool) error {
	if podeVerPrivado(quem.Papel) {
		return nil
	}
	var ids []pgtype.UUID
	for _, v := range vs {
		if relacoes[v.CampoID] {
			ids = append(ids, idsDoValor(v.Valor)...)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	vistos, err := refsVisiveis(ctx, b, quem, ids)
	if err != nil {
		return err
	}
	for i := range vs {
		if relacoes[vs[i].CampoID] && vs[i].Valor != nil {
			vs[i].Valor = mascarar(vs[i].Valor, vistos)
		}
	}
	return nil
}

// comOcultas devolve o valor novo da relação com as tarefas do atual que a pessoa não vê: quem não as vê não as tira.
func comOcultas(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, campoID string, atual, novo []byte) ([]byte, error) {
	if podeVerPrivado(quem.Papel) || atual == nil {
		return novo, nil
	}
	ids := idsDoValor(atual)
	vistos, err := refsVisiveis(ctx, tx, quem, ids)
	if err != nil {
		return nil, err
	}
	todas := idsDoValor(novo)
	n := len(todas)
	for _, id := range ids {
		if !vistos[id] {
			todas = append(todas, id)
		}
	}
	if len(todas) == n {
		return novo, nil
	}
	if len(todas) > maxRelacao {
		return nil, regraCampo(campoID, tituloValorCampo)
	}
	j, err := json.Marshal(todas)
	if err != nil {
		return nil, fmt.Errorf("valor da relação: %w", err)
	}
	return j, nil
}
