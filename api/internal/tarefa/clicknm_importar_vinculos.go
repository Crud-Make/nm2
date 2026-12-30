package tarefa

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Fase vinculos (spec 100, itens 1 a 8): liga as tarefas importadas do ClickUp à pasta do cliente. Quem acha o cliente
// e grava na pasta é a controladoria, pela porta PastaDoCliente; aqui só se grava tarefas.cliente_id, e nunca por cima
// de um vínculo. Percorre o mapa do escritório (não só esta importação), 25 tarefas por passo, com o cursor, menos o que
// esta rodada deixou de fora.

const loteVinculos = 25

// importarVinculos trata um lote de tarefas do mapa depois do cursor; sem porta ligada não faz nada.
func importarVinculos(ctx context.Context, e *execucao) (bool, error) {
	if e.pasta == nil {
		return true, nil
	}
	q := db.New(e.banco)
	fora, err := q.TarefasForaDaRodada(ctx, db.TarefasForaDaRodadaParams{TenantID: e.tenant, ImportacaoID: e.id, EspacoIds: e.espacoIDs})
	if err != nil {
		return false, fmt.Errorf("tarefas fora da rodada: %w", err)
	}
	if err := acharTravadas(ctx, e, q, fora); err != nil {
		return false, err
	}
	ts, err := q.TarefasParaVincular(ctx, db.TarefasParaVincularParams{
		TenantID: e.tenant, Depois: e.cursor.Tarefa, Fora: fora, Limite: loteVinculos,
	})
	if err != nil {
		return false, fmt.Errorf("tarefas para vincular: %w", err)
	}
	e.relatorio.vinculos()
	for _, t := range ts {
		if err := e.vincularTarefa(ctx, q, t, fora); err != nil {
			return false, err
		}
	}
	proximo := e.cursor
	if len(ts) > 0 {
		proximo.Tarefa = ts[len(ts)-1].IDExterno
	}
	if err := e.gravar(ctx, proximo, nil); err != nil || len(ts) == loteVinculos {
		return false, err
	}
	// Depois do último passo: só é gravado com o cursor da fase seguinte, então repetir o passo não soma duas vezes.
	retidos, err := q.ContarAnexosRetidos(ctx, db.ContarAnexosRetidosParams{TenantID: e.tenant, Fora: fora})
	if err != nil {
		return false, fmt.Errorf("contar anexos retidos: %w", err)
	}
	e.relatorio.somarAnexosRetidos(int(retidos))
	return true, nil
}

// acharTravadas guarda, antes de ligar qualquer uma, as tarefas sem cliente que apontam um com o processamento travado: a
// subtarefa herda o cliente da de cima sem ser identificada, e esta não pode herdar (spec 100, item 19). A fase docs também as
// consulta, pelo cursor (spec 102, cenário 25).
// shortcut: identifica o mapa inteiro num passo só; acima de umas 20 mil tarefas, dividir em passos com o cursor.
func acharTravadas(ctx context.Context, e *execucao, q *db.Queries, fora []pgtype.UUID) error {
	if e.cursor.Tarefa != "" {
		return nil
	}
	e.travadas = nil
	p := db.TarefasParaVincularParams{TenantID: e.tenant, Fora: fora, Limite: loteVinculos}
	for {
		ts, err := q.TarefasParaVincular(ctx, p)
		if err != nil {
			return fmt.Errorf("tarefas para vincular: %w", err)
		}
		for _, t := range ts {
			p.Depois = t.IDExterno
			if t.ClienteID.Valid {
				continue
			}
			id, err := identificar(ctx, e, t)
			if err != nil {
				return err
			}
			if id.Travado {
				e.travadas = append(e.travadas, t.ID)
			}
		}
		if len(ts) < loteVinculos {
			return nil
		}
	}
}

func identificar(ctx context.Context, e *execucao, t db.TarefasParaVincularRow) (IdentificacaoPasta, error) {
	id, err := e.pasta.Identificar(ctx, e.tenant, CandidatoPasta{
		NomeTarefa: t.Nome, NomeLista: t.Lista, Textos: append([]string{t.Nome, t.Texto}, t.Campos...),
	})
	if err != nil {
		return id, fmt.Errorf("identificar cliente: %w", err)
	}
	return id, nil
}

// vincularTarefa liga a tarefa sem cliente (se a identificação for exata), leva as subtarefas sem cliente junto e
// manda os anexos à pasta; a tarefa já ligada só leva os anexos.
func (e *execucao) vincularTarefa(ctx context.Context, q *db.Queries, t db.TarefasParaVincularRow, fora []pgtype.UUID) error {
	t.Nome = e.limpo(t.Nome) // vai ao relatório e ao nome da pasta criada
	cliente := t.ClienteID
	if !cliente.Valid {
		achado, regra, err := e.acharCliente(ctx, q, t)
		if err != nil || !achado.Valid {
			return err
		}
		n, err := q.LigarTarefaAoCliente(ctx, db.LigarTarefaAoClienteParams{ClienteID: achado, TenantID: e.tenant, ID: t.ID})
		if err != nil {
			return fmt.Errorf("ligar tarefa ao cliente: %w", err)
		}
		if n == 0 { // ligada por outro caminho no meio-tempo: vale a que está lá
			if cliente, err = q.ClienteDaTarefa(ctx, db.ClienteDaTarefaParams{TenantID: e.tenant, ID: t.ID}); err != nil {
				return fmt.Errorf("cliente da tarefa: %w", err)
			}
		} else {
			cliente = achado
			e.relatorio.ligou(regra)
		}
	}
	subs, err := q.LigarSubtarefasAoCliente(ctx, db.LigarSubtarefasAoClienteParams{
		TenantID: e.tenant, TarefaID: t.ID, ClienteID: cliente, Fora: slices.Concat(fora, e.travadas), VePrivado: true,
	})
	if err != nil {
		return fmt.Errorf("ligar subtarefas ao cliente: %w", err)
	}
	for range subs {
		e.relatorio.ligou(regraTarefaPai)
	}
	return e.levarParaPasta(ctx, q, cliente, t, subs)
}

// acharCliente pergunta à porta; sem nenhum candidato, a subtarefa herda da tarefa pai e a tarefa do tipo Cliente
// cria a pasta. Dúvida (2 ou mais) não liga: vai para o relatório com o motivo.
func (e *execucao) acharCliente(ctx context.Context, q *db.Queries, t db.TarefasParaVincularRow) (pgtype.UUID, string, error) {
	id, err := identificar(ctx, e, t)
	if err != nil {
		return pgtype.UUID{}, "", err
	}
	if id.ClienteID.Valid {
		return id.ClienteID, id.Regra, nil
	}
	motivo := id.Motivo
	if id.Candidatos == 0 {
		var regra string
		var achado pgtype.UUID
		achado, regra, motivo, err = e.semCandidato(ctx, q, t, motivo)
		if err != nil || achado.Valid {
			return achado, regra, err
		}
	}
	e.relatorio.semCliente(tarefaSemCliente{IDExterno: t.IDExterno, Nome: t.Nome, Motivo: motivo, Candidatos: id.Candidatos})
	return pgtype.UUID{}, "", nil
}

// semCandidato: a tarefa pai já ligada (a cliente autorizado) passa o cliente; a do tipo Cliente cria a pasta, menos a
// de espaço privado, porque a pasta mostraria o nome dela a toda a equipe.
func (e *execucao) semCandidato(ctx context.Context, q *db.Queries, t db.TarefasParaVincularRow, motivo string) (pgtype.UUID, string, string, error) {
	if t.TarefaPaiID.Valid {
		pai, err := q.ClienteDaTarefa(ctx, db.ClienteDaTarefaParams{TenantID: e.tenant, ID: t.TarefaPaiID})
		if err != nil {
			return pgtype.UUID{}, "", "", fmt.Errorf("cliente da tarefa pai: %w", err)
		}
		if pai.Valid {
			ok, err := e.pasta.Autorizado(ctx, e.tenant, pai)
			if err != nil || ok {
				return pai, regraTarefaPai, "", err
			}
		}
	}
	if !tipoCliente(t.TipoNome) {
		return pgtype.UUID{}, "", motivo, nil
	}
	if t.Privada {
		return pgtype.UUID{}, "", "tarefa de espaço privado não cria pasta", nil
	}
	cliente, porque, err := e.pasta.CriarPastaImportada(ctx, e.tenant, AutorPasta{UsuarioID: e.criadaPor}, t.Nome)
	if err != nil {
		return pgtype.UUID{}, "", "", fmt.Errorf("criar pasta importada: %w", err)
	}
	if porque != "" || !cliente.Valid {
		return pgtype.UUID{}, "", porque, nil
	}
	return cliente, regraPastaCriada, "", nil
}

// tipoCliente: o tipo de tarefa importado do ClickUp chamado Cliente ou Client (spec 100, item 3).
func tipoCliente(nome string) bool {
	n := strings.TrimSpace(nome)
	return strings.EqualFold(n, "cliente") || strings.EqualFold(n, "client")
}

// levarParaPasta manda à pasta os anexos da tarefa e das subtarefas que vieram junto (o mesmo hash não duplica) e,
// com indexar_no_caco e o cliente autorizado, o histórico e os anexos à memória do Caco. O que é de tarefa de espaço
// privado não vai para nenhum dos dois.
func (e *execucao) levarParaPasta(ctx context.Context, q *db.Queries, cliente pgtype.UUID, t db.TarefasParaVincularRow, subs []pgtype.UUID) error {
	anexos, err := anexosParaPasta(ctx, q, e.tenant, t.ID, subs)
	if err != nil {
		return err
	}
	autor := AutorPasta{UsuarioID: e.criadaPor}
	if len(anexos) > 0 {
		n, err := e.pasta.AnexarNaPasta(ctx, e.tenant, cliente, autor, anexos)
		if err != nil {
			return fmt.Errorf("anexar na pasta: %w", err)
		}
		e.relatorio.somarAnexosNaPasta(n)
	}
	if !e.indexar || t.Privada {
		return nil
	}
	return e.memorizarTarefa(ctx, q, cliente, autor, t, anexos)
}
