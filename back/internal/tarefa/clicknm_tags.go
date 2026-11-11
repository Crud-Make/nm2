package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// maxTagsPorEspaco é o teto do contrato (lista-max do GET de tags).
const maxTagsPorEspaco = 500

const (
	tituloNomeTag   = "Nome deve ter de 1 a 40 caracteres"
	tituloCorTag    = "Cor inválida"
	tituloTagRepete = "Já existe uma tag com esse nome no espaço"
	tituloTetoTags  = "O espaço já tem 500 tags"
)

var corDaTag = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// errConflito vira 409 com o título (nome repetido).
type errConflito struct{ titulo string }

func (e *errConflito) Error() string { return e.titulo }

// ListarTags devolve as tags do espaço visível, por nome.
func ListarTags(ctx context.Context, b Banco, quem sessao.Identidade, espaco pgtype.UUID) ([]TagTarefa, error) {
	q := db.New(b)
	if _, err := espacoVisivel(ctx, q, quem, espaco); err != nil {
		return nil, err
	}
	ls, err := q.ListarTagsDoEspaco(ctx, db.ListarTagsDoEspacoParams{TenantID: quem.TenantID, EspacoID: espaco})
	if err != nil {
		return nil, fmt.Errorf("listar tags: %w", err)
	}
	out := make([]TagTarefa, 0, len(ls))
	for _, l := range ls {
		out = append(out, TagTarefa{ID: l.ID.String(), EspacoID: espaco.String(), Nome: l.Nome, Cor: l.Cor})
	}
	return out, nil
}

// conferirTag apara o nome e confere nome e cor (nil = não muda).
func conferirTag(nome, cor *string) error {
	if nome != nil {
		*nome = strings.TrimSpace(*nome)
		if textoInvalido(*nome, 40) {
			return regra422(tituloNomeTag)
		}
	}
	if cor != nil && !corDaTag.MatchString(*cor) {
		return regra422(tituloCorTag)
	}
	return nil
}

// CriarTag cria a tag no espaço: nome repetido (sem diferenciar maiúscula) é 409, passar de 500 é 422.
func CriarTag(ctx context.Context, b Transacional, quem sessao.Identidade, espaco pgtype.UUID, nome, cor string) (TagTarefa, error) {
	if err := conferirTag(&nome, &cor); err != nil {
		return TagTarefa{}, err
	}
	var id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		// a árvore serializa as escritas do tenant: a contagem do teto não corre com outra criação
		if err := travarArvore(ctx, q, quem.TenantID); err != nil {
			return err
		}
		if _, err := espacoVisivel(ctx, q, quem, espaco); err != nil {
			return err
		}
		var err error
		id, err = q.CriarTag(ctx, db.CriarTagParams{TenantID: quem.TenantID, EspacoID: espaco, Nome: nome, Cor: textoOuNulo(cor), Limite: maxTagsPorEspaco})
		if semLinha(err) {
			return tetoOuRepetida(ctx, q, quem.TenantID, espaco)
		}
		if err != nil {
			return fmt.Errorf("criar tag: %w", err)
		}
		return nil
	})
	return TagTarefa{ID: id.String(), EspacoID: espaco.String(), Nome: nome, Cor: cor}, err
}

func tetoOuRepetida(ctx context.Context, q *db.Queries, tenant, espaco pgtype.UUID) error {
	n, err := q.ContarTagsDoEspaco(ctx, db.ContarTagsDoEspacoParams{TenantID: tenant, EspacoID: espaco})
	if err != nil {
		return fmt.Errorf("contar tags: %w", err)
	}
	if n >= maxTagsPorEspaco {
		return regra422(tituloTetoTags)
	}
	return &errConflito{tituloTagRepete}
}

// tagVisivel carrega a tag com a regra do espaço dela.
func tagVisivel(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.BuscarTagRow, error) {
	t, err := q.BuscarTag(ctx, db.BuscarTagParams{TenantID: quem.TenantID, ID: id})
	if semLinha(err) {
		return t, ErrNoNaoEncontrado
	}
	if err != nil {
		return t, fmt.Errorf("buscar tag: %w", err)
	}
	_, err = espacoVisivel(ctx, q, quem, t.EspacoID)
	return t, err
}

// EditarTag renomeia ou troca a cor; nome repetido no espaço é 409.
func EditarTag(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID, nome, cor *string) (TagTarefa, error) {
	if err := conferirTag(nome, cor); err != nil {
		return TagTarefa{}, err
	}
	q := db.New(b)
	if _, err := tagVisivel(ctx, q, quem, id); err != nil {
		return TagTarefa{}, err
	}
	p := db.EditarTagParams{TenantID: quem.TenantID, ID: id}
	if nome != nil {
		p.Nome = pgtype.Text{String: *nome, Valid: true}
	}
	if cor != nil {
		p.Cor = pgtype.Text{String: *cor, Valid: true}
	}
	if _, err := q.EditarTag(ctx, p); repetido(err) {
		return TagTarefa{}, &errConflito{tituloTagRepete}
	} else if err != nil {
		return TagTarefa{}, fmt.Errorf("editar tag: %w", err)
	}
	t, err := tagVisivel(ctx, q, quem, id)
	return TagTarefa{ID: t.ID.String(), EspacoID: t.EspacoID.String(), Nome: t.Nome, Cor: t.Cor}, err
}

// ApagarTag apaga a tag e tira das tarefas (cascade).
func ApagarTag(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) error {
	q := db.New(b)
	if _, err := tagVisivel(ctx, q, quem, id); err != nil {
		return err
	}
	if _, err := q.ApagarTag(ctx, db.ApagarTagParams{TenantID: quem.TenantID, ID: id}); err != nil {
		return fmt.Errorf("apagar tag: %w", err)
	}
	return nil
}

func repetido(err error) bool {
	pe, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pe.Code == "23505"
}

// responderOuFalhar responde o corpo (ou 204 sem corpo) ou o erro do caso de uso do ClickNM.
func responderOuFalhar(w http.ResponseWriter, r *http.Request, onde string, status int, corpo any, err error) {
	if c, ok := errors.AsType[*errConflito](err); ok {
		sessao.Problema(w, http.StatusConflict, c.titulo)
		return
	}
	if errors.Is(err, ErrChecklistNaoEncontrado) {
		sessao.Problema(w, http.StatusNotFound, tituloChecklistNaoEncontrado)
		return
	}
	if errors.Is(err, ErrNaoEncontrada) {
		falhar(w, r, onde, err)
		return
	}
	if err != nil {
		falharClickNM(w, r, onde, err)
		return
	}
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}
	responder(w, status, corpo)
}
