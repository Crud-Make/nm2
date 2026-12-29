package formulario

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Leitura e estado do formulário (spec 055-F): ver, listar, publicar, despublicar, trocar o token e apagar.

// buscarFormulario acha o não apagado do tenant numa lista que a pessoa vê; o resto é ErrFormularioNaoEncontrado.
func buscarFormulario(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.BuscarFormularioRow, error) {
	f, err := q.BuscarFormulario(ctx, db.BuscarFormularioParams{TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return f, ErrFormularioNaoEncontrado
	}
	if err != nil {
		return f, fmt.Errorf("buscar formulário: %w", err)
	}
	if _, err := tarefa.ListaVisivel(ctx, q, quem, f.ListaID); errors.Is(err, tarefa.ErrNoNaoEncontrado) {
		return f, ErrFormularioNaoEncontrado
	} else if err != nil {
		return f, err
	}
	return f, nil
}

// formularioDe converte a linha; JSON gravado ilegível é erro, não formulário vazio.
func formularioDe(f db.BuscarFormularioRow) (Formulario, error) {
	saida := Formulario{ID: f.ID.String(), ListaID: f.ListaID.String(), Nome: f.Nome, Descricao: f.Descricao,
		Token: f.Token, Publicado: f.PublicadoEm.Valid, CriadoEm: f.CriadoEm.Time, AtualizadoEm: f.AtualizadoEm.Time}
	if err := json.Unmarshal(f.Perguntas, &saida.Perguntas); err != nil {
		return saida, fmt.Errorf("ler perguntas do formulário: %w", err)
	}
	if saida.Perguntas == nil {
		saida.Perguntas = []PerguntaFormulario{}
	}
	if err := json.Unmarshal(f.Config, &saida.Config); err != nil {
		return saida, fmt.Errorf("ler config do formulário: %w", err)
	}
	if saida.Config.ResponsavelIDs == nil {
		saida.Config.ResponsavelIDs = []string{}
	}
	if c := saida.Config.Capa; c != nil {
		// a imagem (imagemId) sai da resposta; só GET .../capa a devolve. temImagem diz se ela existe.
		saida.Config.Capa = &CapaFormulario{Titulo: c.Titulo, Subtitulo: c.Subtitulo, TemImagem: c.ImagemID != ""}
	}
	if f.PublicadoEm.Valid {
		saida.PublicadoEm = &f.PublicadoEm.Time
	}
	if f.CriadoPor.Valid && f.CriadoPorNome != "" {
		saida.CriadoPor = &tarefa.Responsavel{ID: f.CriadoPor.String(), Nome: f.CriadoPorNome}
	}
	return saida, nil
}

// VerFormulario é o formulário com perguntas, config e token.
func VerFormulario(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, id pgtype.UUID) (Formulario, error) {
	f, err := buscarFormulario(ctx, db.New(b), quem, id)
	if err != nil {
		return Formulario{}, err
	}
	return formularioDe(f)
}

// ListarFormularios devolve os formulários não apagados da lista, até 200.
func ListarFormularios(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, lista pgtype.UUID) ([]Formulario, error) {
	q := db.New(b)
	if _, err := tarefa.ListaVisivel(ctx, q, quem, lista); err != nil {
		return nil, err
	}
	linhas, err := q.ListarFormularios(ctx, db.ListarFormulariosParams{TenantID: quem.TenantID, ListaID: lista})
	if err != nil {
		return nil, fmt.Errorf("listar formulários: %w", err)
	}
	saida := make([]Formulario, 0, len(linhas))
	for _, l := range linhas {
		f, err := formularioDe(db.BuscarFormularioRow(l))
		if err != nil {
			return nil, err
		}
		saida = append(saida, f)
	}
	return saida, nil
}

// Mudanças de estado do formulário; cada uma devolve sem linha quando ele não existe ou foi apagado.
var (
	publicar = func(ctx context.Context, q *db.Queries, t, id pgtype.UUID) error {
		_, err := q.PublicarFormulario(ctx, db.PublicarFormularioParams{TenantID: t, ID: id})
		return err
	}
	despublicar = func(ctx context.Context, q *db.Queries, t, id pgtype.UUID) error {
		_, err := q.DespublicarFormulario(ctx, db.DespublicarFormularioParams{TenantID: t, ID: id})
		return err
	}
	trocarToken = func(ctx context.Context, q *db.Queries, t, id pgtype.UUID) error {
		_, err := q.TrocarTokenFormulario(ctx, db.TrocarTokenFormularioParams{Token: novoToken(), TenantID: t, ID: id})
		return err
	}
)

// PublicarFormulario abre o link; já publicado fica como está.
func PublicarFormulario(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, id pgtype.UUID) (Formulario, error) {
	return mudarFormulario(ctx, b, quem, id, "publicar", publicar)
}

// DespublicarFormulario fecha o link (404, igual a token inexistente).
func DespublicarFormulario(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, id pgtype.UUID) (Formulario, error) {
	return mudarFormulario(ctx, b, quem, id, "despublicar", despublicar)
}

// NovoTokenFormulario troca o token; o link antigo para na hora e a publicação não muda.
func NovoTokenFormulario(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, id pgtype.UUID) (Formulario, error) {
	return mudarFormulario(ctx, b, quem, id, "trocar token", trocarToken)
}

func mudarFormulario(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, id pgtype.UUID, onde string,
	mudar func(context.Context, *db.Queries, pgtype.UUID, pgtype.UUID) error) (Formulario, error) {
	q := db.New(b)
	if _, err := buscarFormulario(ctx, q, quem, id); err != nil {
		return Formulario{}, err
	}
	err := mudar(ctx, q, quem.TenantID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Formulario{}, ErrFormularioNaoEncontrado
	}
	if err != nil {
		return Formulario{}, fmt.Errorf("%s formulário: %w", onde, err)
	}
	return VerFormulario(ctx, b, quem, id)
}

// ApagarFormulario marca apagado_em; o link para na hora e as tarefas criadas ficam.
func ApagarFormulario(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, id pgtype.UUID) error {
	q := db.New(b)
	if _, err := buscarFormulario(ctx, q, quem, id); err != nil {
		return err
	}
	n, err := q.ApagarFormulario(ctx, db.ApagarFormularioParams{TenantID: quem.TenantID, ID: id})
	if err != nil {
		return fmt.Errorf("apagar formulário: %w", err)
	}
	if n == 0 {
		return ErrFormularioNaoEncontrado
	}
	return nil
}
