package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// paginaMudada é a página que ainda não está no mapa ou que o ClickUp atualizou depois da última gravação; velha é a mídia
// que o mapa aponta, inválida na página nova.
type paginaMudada struct {
	pagina clickup.PaginaDoc
	velha  pgtype.UUID
}

func (e *execucao) paginasMudadas(ctx context.Context, paginas []clickup.PaginaDoc) ([]paginaMudada, error) {
	externos := make([]string, 0, len(paginas))
	for _, p := range paginas {
		externos = append(externos, string(p.ID))
	}
	linhas, err := db.New(e.banco).MapaDatadoDosExternos(ctx, db.MapaDatadoDosExternosParams{
		TenantID: e.tenant, Fonte: FonteClickUp, Tipo: tipoMapaPaginaDoc, IdsExternos: externos,
	})
	if err != nil {
		return nil, fmt.Errorf("mapa das páginas de Doc: %w", err)
	}
	gravadas := make(map[string]db.MapaDatadoDosExternosRow, len(linhas))
	for _, l := range linhas {
		gravadas[l.IDExterno] = l
	}
	var mudadas []paginaMudada
	for _, p := range paginas {
		gravada, ja := gravadas[string(p.ID)]
		if ja && int64(p.Atualizada) <= gravada.AtualizadoEm.Time.UnixMilli() {
			continue
		}
		mudadas = append(mudadas, paginaMudada{pagina: p, velha: gravada.IDInterno})
	}
	return mudadas, nil
}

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
