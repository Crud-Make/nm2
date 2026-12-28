package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/midia"
)

// trocarPaginas troca na pasta as mídias velhas pelas novas, na transação do mapa: uma queda não deixa as duas lá. Devolve
// as velhas que saíram de midias, para o arquivo delas sair depois do commit.
func (e *execucao) trocarPaginas(ctx context.Context, tx pgx.Tx, cliente pgtype.UUID, novas map[pgtype.UUID]pgtype.UUID) ([]pgtype.UUID, error) {
	if e.pasta != nil {
		if err := e.pasta.TrocarNaPasta(ctx, tx, e.tenant, cliente, AutorPasta{UsuarioID: e.criadaPor}, novas); err != nil {
			return nil, fmt.Errorf("trocar página de Doc na pasta do cliente: %w", err)
		}
	}
	var velhas []pgtype.UUID
	for velha := range novas {
		err := e.arquivos.ApagarAvulsa(ctx, tx, e.tenant, velha)
		if errors.Is(err, midia.ErrMidiaNaoEncontrada) {
			continue // apagada à mão no NM
		}
		if err != nil {
			return nil, fmt.Errorf("apagar mídia velha de página de Doc: %w", err)
		}
		velhas = append(velhas, velha)
	}
	return velhas, nil
}
