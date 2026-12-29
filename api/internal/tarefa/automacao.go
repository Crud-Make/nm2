package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// OrigemFormulario é a origem da tarefa criada pelo envio da página pública; a fonte do evento é a mesma palavra.
const OrigemFormulario = "formulario"

// FonteFormulario é a fonte do tarefa.criada.v1 do envio, para a automação filtrar (spec 055-E1).
const FonteFormulario Fonte = "formulario"

// Os oito eventos de tarefa disparam regra de automação (spec 055-E1); o gatilho é folha, sem ciclo de import.
func init() {
	ligacoes := []struct {
		evento eventos.Nome
		g      gatilho.Gatilho
	}{
		{EventoCriada, gatilho.TarefaCriada}, {EventoStatusMudou, gatilho.TarefaStatusMudou},
		{EventoAtualizada, gatilho.TarefaAtualizada}, {EventoAtribuida, gatilho.TarefaAtribuida},
		{EventoComentada, gatilho.TarefaComentada}, {EventoDesbloqueada, gatilho.TarefaDesbloqueada},
		{EventoMovida, gatilho.TarefaMovida}, {EventoConcluida, gatilho.TarefaConcluida},
	}
	for _, l := range ligacoes {
		eventos.AssinarNaTransacao(l.evento, "automacao", gatilho.Assinante(l.g))
	}
}

// Fontes que só o evento leva (o histórico grava a importação e a recorrência como sistema e automação).
const (
	FonteImportacao  Fonte = "importacao"
	FonteRecorrencia Fonte = "recorrencia"
)

// DadosDoFato são os dados de todo evento de tarefa: o id e quem causou o fato (spec 055-E1), mais pares de enum.
func DadosDoFato(tarefa pgtype.UUID, fonte Fonte, enums ...string) eventos.Dados {
	d := eventos.Dados{"tarefaId": tarefa.String(), "fonte": string(fonte)}
	for i := 0; i+1 < len(enums); i += 2 {
		d[enums[i]] = enums[i+1]
	}
	return d
}

// fonteDaCriacao tira a fonte da origem gravada; a origem pessoa sem quem criou é o agente agindo pela rota.
func fonteDaCriacao(origem string, criadaPor pgtype.UUID) Fonte {
	switch {
	case origem == string(FonteImportacao):
		return FonteImportacao
	case origem == string(FonteRecorrencia):
		return FonteRecorrencia
	case origem == OrigemFormulario:
		return FonteFormulario
	case origensDeAgente[origem] || !criadaPor.Valid:
		return FonteAgente
	}
	return FontePessoa
}

// AlvoTarefa é a tarefa como o motor de automação a vê na hora do disparo. Os ids vazios vêm inválidos; o grupo é o
// do status (nao_iniciado, ativo, fechado).
type AlvoTarefa struct {
	ID, ListaID, PastaID, EspacoID, PaiID, StatusID, TipoID pgtype.UUID
	Grupo, Prioridade, Nome, Tipo                           string
	Responsaveis, Tags                                      []pgtype.UUID
	Prazo                                                   pgtype.Timestamptz
	Arquivada                                               bool
}

// AlvoDaTarefa lê a tarefa sem sessão de pessoa, para o motor de automação; apagada ou de outro tenant dá
// ErrNaoEncontrada, arquivada volta com Arquivada.
func AlvoDaTarefa(ctx context.Context, b Banco, tenantID, tarefaID pgtype.UUID) (AlvoTarefa, error) {
	r, err := db.New(b).AlvoDaTarefa(ctx, db.AlvoDaTarefaParams{TenantID: tenantID, ID: tarefaID})
	if errors.Is(err, pgx.ErrNoRows) {
		return AlvoTarefa{}, ErrNaoEncontrada
	}
	if err != nil {
		return AlvoTarefa{}, fmt.Errorf("ler tarefa da automação: %w", err)
	}
	return AlvoTarefa{
		ID: r.ID, ListaID: r.ListaID, PastaID: r.PastaID, EspacoID: r.EspacoID, PaiID: r.TarefaPaiID, StatusID: r.StatusID,
		TipoID: r.TipoID, Grupo: r.Grupo, Prioridade: r.Prioridade, Nome: r.Descricao, Tipo: r.Tipo,
		Responsaveis: r.Responsaveis, Tags: r.Tags, Prazo: r.Prazo, Arquivada: r.ArquivadaEm.Valid,
	}, nil
}

// NoExiste diz se o nó (espaco, pasta ou lista) é deste tenant, para o escopo da regra; tipo desconhecido é falso.
func NoExiste(ctx context.Context, b Banco, tenantID pgtype.UUID, noTipo string, noID pgtype.UUID) (bool, error) {
	existe, err := db.New(b).NoDoTenantExiste(ctx, db.NoDoTenantExisteParams{NoTipo: noTipo, TenantID: tenantID, NoID: noID})
	if err != nil {
		return false, fmt.Errorf("conferir nó do escopo: %w", err)
	}
	return existe, nil
}

// CadastroExiste diz se o status, a lista ou a tag (tipo status|lista|tag) é deste tenant, para validar a ação da regra.
func CadastroExiste(ctx context.Context, b Banco, tenantID pgtype.UUID, tipo string, id pgtype.UUID) (bool, error) {
	existe, err := db.New(b).CadastroDoTenantExiste(ctx, db.CadastroDoTenantExisteParams{Tipo: tipo, TenantID: tenantID, ID: id})
	if err != nil {
		return false, fmt.Errorf("conferir %s da ação: %w", tipo, err)
	}
	return existe, nil
}

// ForaDaEquipe devolve os ids que não são de pessoa ativa do tenant.
func ForaDaEquipe(ctx context.Context, b Banco, tenantID pgtype.UUID, ids []pgtype.UUID) ([]pgtype.UUID, error) {
	fora, err := db.New(b).ForaDaEquipe(ctx, db.ForaDaEquipeParams{Ids: ids, TenantID: tenantID})
	if err != nil {
		return nil, fmt.Errorf("conferir equipe: %w", err)
	}
	return fora, nil
}
