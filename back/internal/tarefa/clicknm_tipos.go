package tarefa

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// maxTipos é o teto de tipos do escritório (spec 055, item 20).
const maxTipos = 20

const (
	tituloNomeTipo   = "Nome deve ter de 1 a 40 caracteres"
	tituloIconeTipo  = "Ícone deve ter até 40 caracteres"
	tituloTipoRepete = "Já existe um tipo com esse nome"
	tituloTetoTipos  = "O escritório já tem 20 tipos"
)

// TipoTarefa é o schema TipoTarefa.
type TipoTarefa struct {
	ID    string `json:"id"`
	Nome  string `json:"nome"`
	Icone string `json:"icone,omitempty"`
}

// ListarTipos devolve os tipos do escritório por nome.
func ListarTipos(ctx context.Context, b Banco, tenant pgtype.UUID) ([]TipoTarefa, error) {
	ls, err := db.New(b).ListarTiposTarefa(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("listar tipos: %w", err)
	}
	out := make([]TipoTarefa, 0, len(ls))
	for _, l := range ls {
		out = append(out, TipoTarefa{ID: l.ID.String(), Nome: l.Nome, Icone: l.Icone.String})
	}
	return out, nil
}

func conferirTipo(nome, icone *string) error {
	if nome != nil {
		*nome = strings.TrimSpace(*nome)
		if textoInvalido(*nome, 40) {
			return regra422(tituloNomeTipo)
		}
	}
	if icone != nil && (len([]rune(*icone)) > 40 || temNUL(*icone)) {
		return regra422(tituloIconeTipo)
	}
	return nil
}

// CriarTipo cria o tipo: passar de 20 é 422, nome repetido (sem diferenciar maiúscula) é 409.
func CriarTipo(ctx context.Context, b Transacional, quem sessao.Identidade, nome string, icone *string) (TipoTarefa, error) {
	if err := conferirTipo(&nome, icone); err != nil {
		return TipoTarefa{}, err
	}
	ic := pgtype.Text{}
	if icone != nil {
		ic = textoOuNulo(*icone)
	}
	var id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		// a árvore serializa as escritas do tenant: a contagem do teto não corre com outra criação
		if err := travarArvore(ctx, q, quem.TenantID); err != nil {
			return err
		}
		var err error
		id, err = q.CriarTipoTarefa(ctx, db.CriarTipoTarefaParams{TenantID: quem.TenantID, Nome: nome, Icone: ic, Limite: maxTipos})
		if !semLinha(err) {
			return wrapSe("criar tipo", err)
		}
		n, err := q.ContarTiposTarefa(ctx, quem.TenantID)
		if err != nil {
			return fmt.Errorf("contar tipos: %w", err)
		}
		if n >= maxTipos {
			return regra422(tituloTetoTipos)
		}
		return &errConflito{tituloTipoRepete}
	})
	return TipoTarefa{ID: id.String(), Nome: nome, Icone: ic.String}, err
}

func wrapSe(onde string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", onde, err)
}

// EditarTipo renomeia ou troca o ícone (mudarIcone com nil tira); nome repetido é 409.
func EditarTipo(ctx context.Context, b Banco, tenant, id pgtype.UUID, nome *string, mudarIcone bool, icone *string) (TipoTarefa, error) {
	if err := conferirTipo(nome, icone); err != nil {
		return TipoTarefa{}, err
	}
	p := db.EditarTipoTarefaParams{TenantID: tenant, ID: id, MudarIcone: mudarIcone}
	if nome != nil {
		p.Nome = pgtype.Text{String: *nome, Valid: true}
	}
	if icone != nil {
		p.Icone = textoOuNulo(*icone)
	}
	n, err := db.New(b).EditarTipoTarefa(ctx, p)
	if repetido(err) {
		return TipoTarefa{}, &errConflito{tituloTipoRepete}
	}
	if err != nil {
		return TipoTarefa{}, fmt.Errorf("editar tipo: %w", err)
	}
	if n == 0 {
		return TipoTarefa{}, ErrNoNaoEncontrado
	}
	return umTipo(ctx, b, tenant, id)
}

// umTipo acha o tipo entre os do escritório (até 20); o de outro tenant é ErrNoNaoEncontrado.
func umTipo(ctx context.Context, b Banco, tenant, id pgtype.UUID) (TipoTarefa, error) {
	ts, err := ListarTipos(ctx, b, tenant)
	if err != nil {
		return TipoTarefa{}, err
	}
	for _, t := range ts {
		if t.ID == id.String() {
			return t, nil
		}
	}
	return TipoTarefa{}, ErrNoNaoEncontrado
}

func tipoExiste(ctx context.Context, b Banco, tenant, id pgtype.UUID) error {
	_, err := umTipo(ctx, b, tenant, id)
	return err
}

// ApagarTipo apaga o tipo; as tarefas dele ficam com tipo_id nulo e voltam a ser tarefa.
func ApagarTipo(ctx context.Context, b Banco, tenant, id pgtype.UUID) error {
	n, err := db.New(b).ApagarTipoTarefa(ctx, db.ApagarTipoTarefaParams{TenantID: tenant, ID: id})
	if err != nil {
		return fmt.Errorf("apagar tipo: %w", err)
	}
	if n == 0 {
		return ErrNoNaoEncontrado
	}
	return nil
}
