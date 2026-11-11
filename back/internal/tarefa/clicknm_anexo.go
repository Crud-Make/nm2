package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Anexos da tarefa e dos comentários (spec 055-B, item 16): o arquivo fica na mídia (decisão 008), aqui só o vínculo.

// Arquivos é o que os anexos usam da mídia; o *midia.Modulo cumpre.
type Arquivos interface {
	GuardarAvulsa(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, dados []byte, mime, nome string) (pgtype.UUID, error)
	ApagarAvulsa(ctx context.Context, tx pgx.Tx, tenant, id pgtype.UUID) error
	RemoverArquivo(tenant, id pgtype.UUID) error
	ServirAvulsa(w http.ResponseWriter, r *http.Request, tenant, id pgtype.UUID, baixar bool)
}

// Limites do anexo (x-limites do contrato): 25 MB de arquivo, como o chat, mais as partes do multipart.
const (
	anexoMaximo   = 25 << 20
	corpoMaxAnexo = anexoMaximo + 64<<10
	nomeAnexoMax  = 200
)

// ErrAnexoNaoEncontrado vira 404: inexistente, de outro tenant ou de tarefa que a pessoa não vê.
var ErrAnexoNaoEncontrado = errors.New("anexo não encontrado")

const tituloAnexoNaoEncontrado = "Anexo não encontrado"

// AnexoTarefa é o schema AnexoTarefa do contrato.
type AnexoTarefa struct {
	ID           string       `json:"id"`
	TarefaID     string       `json:"tarefaId"`
	ComentarioID string       `json:"comentarioId,omitempty"`
	Nome         string       `json:"nome"`
	Mime         string       `json:"mime"`
	Tamanho      int64        `json:"tamanho"`
	EnviadoPor   *Responsavel `json:"enviadoPor,omitempty"`
	CriadoEm     time.Time    `json:"criadoEm"`
}

type anexoComDono struct {
	AnexoTarefa
	comentario pgtype.UUID
}

// anexosDaTarefaTodos lê os anexos da tarefa e dos comentários dela, mais antigos primeiro.
func anexosDaTarefaTodos(ctx context.Context, q *db.Queries, tenant, tarefa pgtype.UUID) ([]anexoComDono, error) {
	ls, err := q.AnexosDaTarefa(ctx, db.AnexosDaTarefaParams{TenantID: tenant, TarefaID: tarefa})
	if err != nil {
		return nil, fmt.Errorf("anexos da tarefa: %w", err)
	}
	as := make([]anexoComDono, 0, len(ls))
	for _, l := range ls {
		a := AnexoTarefa{ID: l.ID.String(), TarefaID: tarefa.String(), ComentarioID: idOuVazio(l.ComentarioID), Nome: l.Nome,
			Mime: l.Mime, Tamanho: l.Tamanho, EnviadoPor: responsavel(l.EnviadoPor, pgtype.Text{String: l.EnviadoPorNome, Valid: true}),
			CriadoEm: l.CriadoEm.Time}
		as = append(as, anexoComDono{a, l.ComentarioID})
	}
	return as, nil
}

// anexosDaTarefa são os anexos da ficha (verTarefaCompleta): os da tarefa, sem os dos comentários.
func anexosDaTarefa(ctx context.Context, b Banco, quem sessao.Identidade, tarefa pgtype.UUID) ([]AnexoTarefa, error) {
	if _, err := tarefaVisivel(ctx, b, quem, tarefa); err != nil {
		return nil, err
	}
	todos, err := anexosDaTarefaTodos(ctx, db.New(b), quem.TenantID, tarefa)
	if err != nil {
		return nil, err
	}
	soltos := []AnexoTarefa{}
	for _, a := range todos {
		if !a.comentario.Valid {
			soltos = append(soltos, a.AnexoTarefa)
		}
	}
	return soltos, nil
}

// anexoVisivel lê o anexo e confere que a pessoa vê a tarefa dele.
func anexoVisivel(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) (db.BuscarAnexoRow, error) {
	a, err := db.New(b).BuscarAnexo(ctx, db.BuscarAnexoParams{TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return a, ErrAnexoNaoEncontrado
	}
	if err != nil {
		return a, fmt.Errorf("buscar anexo: %w", err)
	}
	if _, err := tarefaVisivel(ctx, b, quem, a.TarefaID); err != nil {
		if errors.Is(err, ErrNaoEncontrada) {
			return a, ErrAnexoNaoEncontrado
		}
		return a, err
	}
	return a, nil
}
