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

// Anexos da tarefa importada (spec 055-K): copiados para midias, até 100 MB cada (o limite de midias); o maior e o de endereço recusado vão
// para o relatório. O que já está no mapa não é baixado de novo.

// falhaAnexoGrande é o motivo da falha do anexo acima do limite; a tela abre a tarefa no ClickUp (spec 100, item 14).
const falhaAnexoGrande = "anexo acima de 100 MB"

// anexoBaixado é o anexo do ClickUp já lido, pronto para gravar.
type anexoBaixado struct {
	anexo clickup.Anexo
	dados []byte
}

// comAnexos completa a tarefa da página com os anexos: o ClickUp só os devolve na tarefa pedida sozinha (GET /task/{id}),
// nunca na listagem (docs/referencia/clickup/tarefas.md).
func (e *execucao) comAnexos(ctx context.Context, t clickup.Tarefa) (clickup.Tarefa, error) {
	inteira, err := e.cliente.Tarefa(ctx, t.ID)
	if _, recusa := errors.AsType[*clickup.ErrResposta](err); recusa { // apagada ou sem acesso desde a listagem
		e.relerInteira(e.conferido.tarefas[t.ID].onde.Lista)
		e.relatorio.falhou(falhaImportacao{Tipo: "anexo", IDExterno: t.ID, Motivo: "o ClickUp não entregou os anexos da tarefa"})
		return t, nil
	}
	if err != nil {
		return t, fmt.Errorf("anexos da tarefa: %w", err)
	}
	e.relatorio.anotarTarefas(inteira) // o título do anexo também pode trazer credencial
	t.Anexos = inteira.Anexos
	return t, nil
}

// baixarAnexos baixa, fora da transação, os anexos da tarefa que ainda não estão no mapa.
func (e *execucao) baixarAnexos(ctx context.Context, t clickup.Tarefa) ([]anexoBaixado, error) {
	if len(t.Anexos) == 0 {
		return nil, nil
	}
	externos := make([]string, 0, len(t.Anexos))
	for _, a := range t.Anexos {
		externos = append(externos, a.ID)
	}
	ja, err := e.doMapa(ctx, db.New(e.banco), "anexo", externos)
	if err != nil {
		return nil, err
	}
	e.somarTotal("anexo", len(t.Anexos))
	var baixados []anexoBaixado
	for _, a := range t.Anexos {
		if _, ok := ja[a.ID]; ok {
			continue
		}
		dados, err := e.baixarAnexo(ctx, t.ID, a)
		if err != nil {
			return nil, err
		}
		if dados != nil {
			baixados = append(baixados, anexoBaixado{anexo: a, dados: dados})
		}
	}
	return baixados, nil
}

// baixarAnexo devolve os bytes; o anexo que não veio vai para o relatório e volta nil, sem parar a importação, e a próxima
// rodada relê a lista e tenta de novo (spec 102, cenário 17).
// shortcut: a lista com anexo que nunca entra é relida inteira em toda rodada; se a rodada ficar lenta, reler só a tarefa.
func (e *execucao) baixarAnexo(ctx context.Context, tarefa string, a clickup.Anexo) ([]byte, error) {
	falha := falhaImportacao{Tipo: "anexo", IDExterno: a.ID, Nome: a.Titulo, TarefaIDExterno: tarefa, Tamanho: max(a.Tamanho, 0)}
	onde, dados, err := e.conferido.tarefas[tarefa].onde, []byte(nil), clickup.ErrGrande
	if a.Tamanho <= clickup.MaxAnexo {
		dados, _, err = e.cliente.BaixarAnexo(ctx, a.URL)
	}
	_, recusa := errors.AsType[*clickup.ErrResposta](err)
	switch {
	case err != nil && ctx.Err() != nil: // acabou o prazo do job, não é falha do anexo
		return nil, fmt.Errorf("baixar anexo: %w", err)
	case errors.Is(err, clickup.ErrGrande):
		e.bloquear("anexo", a.ID, motivoAnexoGrande, onde, 0)
		falha.Motivo = falhaAnexoGrande
	case errors.Is(err, clickup.ErrAnexoRecusado):
		falha.Motivo = "endereço do anexo recusado"
	case recusa, errors.Is(err, clickup.ErrForaDoAr):
		falha.Motivo = "o ClickUp não entregou o anexo"
	case err != nil:
		return nil, fmt.Errorf("baixar anexo: %w", err)
	case len(dados) == 0:
		falha.Motivo = "anexo vazio no ClickUp"
	default:
		return dados, nil
	}
	e.relerInteira(onde.Lista)
	e.relatorio.falhou(falha)
	return nil, nil
}

// gravarAnexos guarda os arquivos e liga à tarefa, grava o mapa e, por fim, os valores dos campos de arquivos;
// devolve as mídias guardadas, para quem chamou apagar do disco se a transação voltar.
func (e *execucao) gravarAnexos(ctx context.Context, tx pgx.Tx, l *loteTarefas, tarefa pgtype.UUID, t clickup.Tarefa, as []anexoBaixado) ([]pgtype.UUID, error) {
	var midias []pgtype.UUID
	q := db.New(tx)
	for _, b := range as {
		nome := NomeDoAnexo(b.anexo.Titulo)
		m, err := e.arquivos.GuardarAvulsa(ctx, tx, e.tenant, b.dados, midia.MimeDe(b.dados, nome), nome)
		if err != nil {
			return midias, fmt.Errorf("guardar anexo importado: %w", err)
		}
		midias = append(midias, m)
		r, err := q.CriarAnexo(ctx, db.CriarAnexoParams{TenantID: e.tenant, TarefaID: tarefa, MidiaID: m, Nome: nome})
		if err != nil {
			return midias, fmt.Errorf("criar anexo importado: %w", err)
		}
		if err := e.mapear(ctx, q, "anexo", []string{b.anexo.ID}, []pgtype.UUID{r.ID}); err != nil {
			return midias, err
		}
		e.contar("anexo", true)
	}
	if err := e.gravarArquivosDosCampos(ctx, tx, l, tarefa, t); err != nil {
		return midias, err
	}
	return midias, apontarNomesCortados(ctx, e, q, t)
}

// apontarNomesCortados aponta também o anexo que já estava no NM; o que não entrou tem a falha dele.
func apontarNomesCortados(ctx context.Context, e *execucao, q *db.Queries, t clickup.Tarefa) error {
	var longos []string
	for _, a := range t.Anexos {
		if _, cortado := CortarRunas(textoLimpo(a.Titulo), nomeAnexoMax); cortado {
			longos = append(longos, a.ID)
		}
	}
	if len(longos) == 0 {
		return nil
	}
	noNM, err := e.doMapa(ctx, q, "anexo", longos)
	for _, a := range t.Anexos {
		if _, ok := noNM[a.ID]; ok {
			apontarCorte(e, falhaImportacao{Tipo: "anexo", IDExterno: a.ID, Nome: a.Titulo, TarefaIDExterno: t.ID}, a.Titulo, nomeAnexoMax)
		}
	}
	return err
}

// gravarArquivosDosCampos preenche os campos de arquivos que a fase de tarefas deixou pendentes com os anexos já
// importados, se o NM não mexeu nos campos e não há conflito aberto; a tarefa está travada por quem chama.
func (e *execucao) gravarArquivosDosCampos(ctx context.Context, tx pgx.Tx, l *loteTarefas, tarefa pgtype.UUID, t clickup.Tarefa) error {
	q := db.New(tx)
	lados, err := ladosDasTarefas(ctx, q, e.tenant, t.ID)
	if err != nil {
		return err
	}
	lado, ok := lados[t.ID]
	if !ok || !lado.podeCompletar(pendenteArquivos, campoPersonaliz) {
		return nil
	}
	externos := make([]string, 0, len(t.Anexos))
	for _, a := range t.Anexos {
		externos = append(externos, a.ID)
	}
	anexos, err := e.doMapa(ctx, q, "anexo", externos)
	if err != nil {
		return err
	}
	ids, todos := l.ids, true
	ids.anexos = anexos
	for _, cf := range t.Campos {
		c, ok := l.campos[cf.ID]
		if !ok || c.Tipo != TipoCampoArquivos {
			continue
		}
		if err := e.gravarValorImportado(ctx, tx, tarefa, t.ID, cf, c, ids); err != nil {
			return err
		}
		todos = todos && todosNoMapa(citadosNoValor(cf.Valor), anexos)
	}
	return lado.completou(ctx, q, e, t.ID, pendenteArquivos, campoPersonaliz, todos)
}
