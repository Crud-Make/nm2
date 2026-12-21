package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// EventoVinculadaPasta diz que a tarefa (e as subtarefas sem cliente) foi ligada à pasta do cliente (spec 096, item 15).
var EventoVinculadaPasta = eventos.Declarar("tarefa.vinculada_pasta.v1")

// Recusas de vincularTarefaAPasta (spec 096, item 15).
var (
	ErrTarefaDeOutroCliente  = &ErrRegraClickNM{Status: http.StatusConflict, Titulo: "A tarefa já é de outro cliente"}
	ErrClienteSemAutorizacao = &ErrRegraClickNM{Status: http.StatusUnprocessableEntity,
		Titulo: "O cliente não tem processamento autorizado"}
)

// VinculoPasta é a resposta 200 de vincularTarefaAPasta.
type VinculoPasta struct {
	TarefaID      string `json:"tarefaId"`
	ClienteID     string `json:"clienteId"`
	Subtarefas    int    `json:"subtarefas"`
	AnexosNaPasta int    `json:"anexosNaPasta"`
	// ligou diz que esta chamada gravou o vínculo (o Desfazer só vale então); repetir para o mesmo cliente não liga.
	ligou bool
	// subtarefaIDs são as subtarefas que vieram junto, para levar os anexos delas.
	subtarefaIDs []pgtype.UUID
}

// Ligou diz se esta chamada gravou o vínculo da tarefa.
func (v VinculoPasta) Ligou() bool { return v.ligou }

// VincularAPasta liga a tarefa ao cliente, com as subtarefas sem cliente, e leva os anexos à pasta pela porta. Tarefa
// de outro cliente é ErrTarefaDeOutroCliente; cliente sem processamento autorizado (ou alheio) é ErrClienteSemAutorizacao.
// A porta abre a própria transação: chamada depois do commit, nunca com a tarefa travada.
func VincularAPasta(ctx context.Context, b Transacional, p PastaDoCliente, quem sessao.Identidade, a AutorPasta, tarefa, cliente pgtype.UUID) (VinculoPasta, error) {
	ok, err := p.Autorizado(ctx, quem.TenantID, cliente)
	if err != nil {
		return VinculoPasta{}, fmt.Errorf("cliente autorizado: %w", err)
	}
	if !ok {
		return VinculoPasta{}, ErrClienteSemAutorizacao
	}
	v := VinculoPasta{TarefaID: tarefa.String(), ClienteID: cliente.String()}
	err = pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error {
		return ligarNaTransacao(ctx, tx, quem, tarefa, cliente, &v)
	})
	if err != nil {
		return VinculoPasta{}, err
	}
	as, err := db.New(b).AnexosDasTarefas(ctx, db.AnexosDasTarefasParams{TenantID: quem.TenantID, TarefaIds: append([]pgtype.UUID{tarefa}, v.subtarefaIDs...)})
	if err != nil {
		return v, fmt.Errorf("anexos das tarefas: %w", err)
	}
	anexos := make([]AnexoDaPasta, 0, len(as))
	for _, x := range as {
		anexos = append(anexos, AnexoDaPasta{MidiaID: x.MidiaID, Nome: x.Nome})
	}
	if len(anexos) > 0 {
		if v.AnexosNaPasta, err = p.AnexarNaPasta(ctx, quem.TenantID, cliente, a, anexos); err != nil {
			return v, fmt.Errorf("anexar na pasta: %w", err)
		}
	}
	return v, nil
}

// ligarNaTransacao trava a tarefa, confere o dono, grava o vínculo e as subtarefas e publica o evento.
func ligarNaTransacao(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, tarefa, cliente pgtype.UUID, v *VinculoPasta) error {
	var atual pgtype.UUID
	err := tx.QueryRow(ctx, `SELECT cliente_id FROM tarefas WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, quem.TenantID, tarefa).Scan(&atual)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrada
	}
	if err != nil {
		return fmt.Errorf("cliente da tarefa: %w", err)
	}
	if atual.Valid && atual != cliente {
		return ErrTarefaDeOutroCliente
	}
	q := db.New(tx)
	if !atual.Valid {
		if _, err := q.LigarTarefaAoCliente(ctx, db.LigarTarefaAoClienteParams{ClienteID: cliente, TenantID: quem.TenantID, ID: tarefa}); err != nil {
			return fmt.Errorf("ligar tarefa ao cliente: %w", err)
		}
		v.ligou = true
	}
	if v.subtarefaIDs, err = q.LigarSubtarefasAoCliente(ctx, db.LigarSubtarefasAoClienteParams{
		TenantID: quem.TenantID, TarefaID: tarefa, ClienteID: cliente,
	}); err != nil {
		return fmt.Errorf("ligar subtarefas ao cliente: %w", err)
	}
	v.Subtarefas = len(v.subtarefaIDs)
	if !v.ligou && v.Subtarefas == 0 {
		return nil
	}
	dados := dadosDoFato(tarefa, fonteDe(ctx, quem)).ComID("clienteId", cliente)
	return eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoVinculadaPasta, Chave: tarefa.String() + "|" + cliente.String(), Dados: dados})
}

// DesvincularDaPasta é o Desfazer da ferramenta vincular_tarefa_a_pasta: a tarefa e as subtarefas voltam a ficar sem
// cliente, só as que ainda estão naquele cliente. Os anexos já levados ficam na pasta (a pessoa apaga se quiser).
func DesvincularDaPasta(ctx context.Context, b Banco, tenant, cliente, tarefa pgtype.UUID) error {
	if _, err := db.New(b).DesligarTarefasDoCliente(ctx, db.DesligarTarefasDoClienteParams{TenantID: tenant, TarefaID: tarefa, ClienteID: cliente}); err != nil {
		return fmt.Errorf("desligar tarefas do cliente: %w", err)
	}
	return nil
}
