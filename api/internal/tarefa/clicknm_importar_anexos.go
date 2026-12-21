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

// motivoAnexoGrande é o motivo da falha do anexo acima do limite; a tela abre a tarefa no ClickUp (spec 096, item 14).
const motivoAnexoGrande = "anexo acima de 100 MB"

// anexoBaixado é o anexo do ClickUp já lido, pronto para gravar.
type anexoBaixado struct {
	anexo clickup.Anexo
	dados []byte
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

// baixarAnexo devolve os bytes; o anexo que não pode vir (grande, recusado, sumido) vai para o relatório e volta nil.
func (e *execucao) baixarAnexo(ctx context.Context, tarefa string, a clickup.Anexo) ([]byte, error) {
	falha := falhaImportacao{Tipo: "anexo", IDExterno: a.ID, Nome: a.Titulo, TarefaIDExterno: tarefa, Tamanho: max(a.Tamanho, 0)}
	if a.Tamanho > clickup.MaxAnexo {
		falha.Motivo = motivoAnexoGrande
		e.relatorio.falhou(falha)
		return nil, nil
	}
	dados, _, err := e.cliente.BaixarAnexo(ctx, a.URL)
	_, recusa := errors.AsType[*clickup.ErrResposta](err)
	switch {
	case errors.Is(err, clickup.ErrGrande):
		falha.Motivo = motivoAnexoGrande
	case errors.Is(err, clickup.ErrAnexoRecusado):
		falha.Motivo = "endereço do anexo recusado"
	case recusa:
		falha.Motivo = "o ClickUp não entregou o anexo"
	case err != nil:
		return nil, fmt.Errorf("baixar anexo: %w", err)
	case len(dados) == 0:
		falha.Motivo = "anexo vazio no ClickUp"
	default:
		return dados, nil
	}
	e.relatorio.falhou(falha)
	return nil, nil
}

// gravarAnexos guarda os arquivos e liga à tarefa, grava o mapa e, por fim, os valores dos campos de arquivos;
// devolve as mídias guardadas, para quem chamou apagar do disco se a transação voltar.
func (e *execucao) gravarAnexos(ctx context.Context, tx pgx.Tx, l *loteTarefas, tarefa pgtype.UUID, t clickup.Tarefa, as []anexoBaixado) ([]pgtype.UUID, error) {
	var midias []pgtype.UUID
	q := db.New(tx)
	for _, b := range as {
		nome := nomeDoAnexo(b.anexo.Titulo)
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
	return midias, e.gravarArquivosDosCampos(ctx, tx, l, tarefa, t)
}

// gravarArquivosDosCampos preenche os campos de arquivos com os anexos já importados da tarefa.
func (e *execucao) gravarArquivosDosCampos(ctx context.Context, tx pgx.Tx, l *loteTarefas, tarefa pgtype.UUID, t clickup.Tarefa) error {
	externos := make([]string, 0, len(t.Anexos))
	for _, a := range t.Anexos {
		externos = append(externos, a.ID)
	}
	anexos, err := e.doMapa(ctx, db.New(tx), "anexo", externos)
	if err != nil {
		return err
	}
	ids := l.ids
	ids.anexos = anexos
	for _, cf := range t.Campos {
		if c, ok := l.campos[cf.ID]; ok && c.Tipo == tipoCampoArquivos {
			if err := e.gravarValorImportado(ctx, tx, tarefa, t.ID, cf, c, ids); err != nil {
				return err
			}
		}
	}
	return nil
}
