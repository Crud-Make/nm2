package tarefa

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// Títulos do 404 de vínculo: o contrato pede que o título diga qual vínculo está fora do escritório.
const (
	tituloResponsavel  = "Responsável não encontrado"
	tituloCliente      = "Cliente não encontrado"
	tituloProcesso     = "Processo não encontrado"
	tituloAudiencia    = "Audiência não encontrada"
	tituloMovimentacao = "Movimentação não encontrada"
	tituloContato      = "Contato não encontrado"
	tituloTestemunha   = "Testemunha não encontrada"
)

// ErrVinculo é o vínculo inexistente ou de outro escritório; vira 404 com o título.
type ErrVinculo struct{ Titulo string }

func (e *ErrVinculo) Error() string { return "vínculo fora do escritório: " + e.Titulo }

// colunasFK ligam a coluna da FK composta da 0075 ao título do 404: o vínculo apagado entre a conferência e a gravação.
var colunasFK = []struct{ coluna, titulo string }{
	{"responsavel_id", tituloResponsavel}, {"cliente_id", tituloCliente}, {"processo_id", tituloProcesso},
	{"audiencia_id", tituloAudiencia}, {"movimentacao_id", tituloMovimentacao}, {"contato_id", tituloContato},
	{"testemunha_id", tituloTestemunha},
}

// vinculoDaFK traduz a violação de FK (23503) no vínculo que faltou; outro erro volta como veio.
func vinculoDaFK(err error) error {
	pg, ok := errors.AsType[*pgconn.PgError](err)
	if !ok || pg.Code != "23503" {
		return err
	}
	for _, c := range colunasFK {
		if strings.Contains(pg.ConstraintName, c.coluna) {
			return &ErrVinculo{c.titulo}
		}
	}
	return err
}

// Nomes resolve o nome dos usuários do tenant (porta do módulo usuario); id de outro tenant não volta.
type Nomes func(ctx context.Context, tenantID pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error)

// Donos são as portas dos módulos donos que o main entrega; hoje só o usuario, que não tem função de pacote.
type Donos struct {
	Nomes Nomes
}

// Vinculos são os ids opcionais que a tarefa aponta. A testemunha não tem conferência prévia: a FK composta da 0123
// barra a de outro escritório e vinculoDaFK devolve o 404 (spec 033, item 20).
type Vinculos struct {
	ClienteID, ProcessoID, AudienciaID, MovimentacaoID, TestemunhaID pgtype.UUID
}

// conferirResponsavel confere que o usuário é do tenant; id inválido (sem responsável) passa.
func (d Donos) conferirResponsavel(ctx context.Context, tenant, id pgtype.UUID) error {
	if !id.Valid {
		return nil
	}
	nomes, err := d.Nomes(ctx, tenant, []pgtype.UUID{id})
	if err != nil {
		return fmt.Errorf("conferir responsável: %w", err)
	}
	if _, ok := nomes[id]; !ok {
		return &ErrVinculo{tituloResponsavel}
	}
	return nil
}

// conferir pergunta a cada módulo dono se o id é do tenant, pela função exportada de leitura dele.
func (v Vinculos) conferir(ctx context.Context, b Banco, tenant pgtype.UUID) error {
	checagens := []struct {
		id      pgtype.UUID
		titulo  string
		naoTem  error
		existir func() error
	}{
		{v.ClienteID, tituloCliente, controladoria.ErrClienteNaoEncontrado, func() error {
			_, err := controladoria.Ver(ctx, b, tenant, v.ClienteID)
			return err
		}},
		{v.ProcessoID, tituloProcesso, processo.ErrNaoEncontrada, func() error {
			_, err := processo.VerProcesso(ctx, b, tenant, v.ProcessoID)
			return err
		}},
		{v.AudienciaID, tituloAudiencia, audiencia.ErrNaoEncontrada, func() error {
			_, err := audiencia.Ver(ctx, b, tenant, v.AudienciaID)
			return err
		}},
		{v.MovimentacaoID, tituloMovimentacao, processo.ErrNaoEncontrada, func() error {
			_, err := processo.VerMovimentacao(ctx, b, tenant, v.MovimentacaoID)
			return err
		}},
	}
	for _, c := range checagens {
		if !c.id.Valid {
			continue
		}
		err := c.existir()
		if errors.Is(err, c.naoTem) {
			return &ErrVinculo{c.titulo}
		}
		if err != nil {
			return fmt.Errorf("conferir vínculo (%s): %w", c.titulo, err)
		}
	}
	return nil
}
