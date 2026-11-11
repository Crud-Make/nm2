package tarefa

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Campo personalizado citado na config da visualização (spec 055-D, item 29): do tenant, fora da lixeira e com o
// dono visível; o mesmo campo vai uma vez ao banco.

func (c *conferencia) lerCampo(caminho string, id *string) (campoDaConfig, error) {
	var uid pgtype.UUID
	if uid.Scan(*id) != nil {
		return campoDaConfig{}, erroConfig(caminho, "Campo não encontrado")
	}
	*id = uid.String()
	if cc, ok := c.campos[*id]; ok {
		return cc, nil
	}
	linha, err := buscarCampo(c.ctx, c.q, c.quem.TenantID, uid, false)
	if err == nil {
		err = c.donoDoCampoVisivel(linha)
	}
	if errors.Is(err, ErrNoNaoEncontrado) {
		return campoDaConfig{}, erroConfig(caminho, "Campo não encontrado")
	}
	if err != nil {
		return campoDaConfig{}, err
	}
	p, err := campoDe(linha)
	if err != nil {
		return campoDaConfig{}, err
	}
	c.campos[*id] = campoDaConfig{tipo: p.Tipo, cfg: p.Config}
	return c.campos[*id], nil
}

// donoDoCampoVisivel: o campo de espaço privado sem acesso é como o inexistente.
func (c *conferencia) donoDoCampoVisivel(l db.Campo) error {
	if err := donoVisivelDasColunas(c.ctx, c.q, c.quem, l.EspacoID, l.PastaID, l.ListaID); err != nil {
		return fmt.Errorf("dono do campo: %w", err)
	}
	return nil
}
