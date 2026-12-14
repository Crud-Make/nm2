package usuario

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

// Foto da pessoa e logo do escritório: o arquivo fica na mídia (decisão 008), servido só por rota com sessão.

// Arquivos é o que a foto e a logo usam da mídia; o *midia.Modulo cumpre.
type Arquivos interface {
	GuardarAvulsa(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, dados []byte, mime, nome string) (pgtype.UUID, error)
	ApagarAvulsa(ctx context.Context, tx pgx.Tx, tenant, id pgtype.UUID) error
	RemoverArquivo(tenant, id pgtype.UUID) error
	ServirAvulsa(w http.ResponseWriter, r *http.Request, tenant, id pgtype.UUID, baixar bool)
}

const (
	imagemMaxima    = 2 << 20
	corpoMaxImagem  = imagemMaxima + 64<<10
	errImagemGrande = "imagem acima de 2 MB"
)

var mimesImagem = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

// vinculo lê (travando a linha) e grava o id da imagem de um dono: a foto do usuário ou a logo do escritório.
type vinculo struct {
	nome   string
	ler    func(ctx context.Context, q *db.Queries, quem sessao.Identidade) (pgtype.UUID, error)
	gravar func(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) error
}

var fotoDoUsuario = vinculo{
	nome: "foto",
	ler: func(ctx context.Context, q *db.Queries, quem sessao.Identidade) (pgtype.UUID, error) {
		return q.FotoDoUsuario(ctx, db.FotoDoUsuarioParams{TenantID: quem.TenantID, ID: quem.UsuarioID})
	},
	gravar: func(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) error {
		return q.GravarFoto(ctx, db.GravarFotoParams{FotoMidia: id, TenantID: quem.TenantID, ID: quem.UsuarioID})
	},
}

var logoDoEscritorio = vinculo{
	nome: "logo",
	ler: func(ctx context.Context, q *db.Queries, quem sessao.Identidade) (pgtype.UUID, error) {
		return q.LogoDoEscritorio(ctx, quem.TenantID)
	},
	gravar: func(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) error {
		return q.GravarLogo(ctx, db.GravarLogoParams{LogoMidia: id, TenantID: quem.TenantID})
	},
}

// trocarImagem grava a nova (ou nenhuma, com dados nil) e tira a velha na mesma transação; os arquivos saem do disco fora dela.
func trocarImagem(ctx context.Context, m *Modulo, arq Arquivos, v vinculo, quem sessao.Identidade, dados []byte, mime string) error {
	var nova, velha pgtype.UUID
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		atual, err := v.ler(ctx, q, quem)
		if err != nil {
			return fmt.Errorf("ler %s: %w", v.nome, err)
		}
		if dados != nil {
			if nova, err = arq.GuardarAvulsa(ctx, tx, quem.TenantID, dados, mime, v.nome); err != nil {
				return fmt.Errorf("guardar %s: %w", v.nome, err)
			}
		}
		if atual.Valid {
			if err := arq.ApagarAvulsa(ctx, tx, quem.TenantID, atual); err != nil && !errors.Is(err, midia.ErrMidiaNaoEncontrada) {
				return fmt.Errorf("apagar %s velha: %w", v.nome, err)
			}
			velha = atual
		}
		return v.gravar(ctx, q, quem, nova)
	})
	if err != nil {
		removerImagem(ctx, arq, quem.TenantID, nova)
		return err
	}
	removerImagem(ctx, arq, quem.TenantID, velha)
	return nil
}

func removerImagem(ctx context.Context, arq Arquivos, tenant, id pgtype.UUID) {
	if !id.Valid {
		return
	}
	if err := arq.RemoverArquivo(tenant, id); err != nil {
		slog.ErrorContext(ctx, "usuario_imagem_orfa", "tenant_id", tenant.String(), "midia_id", id.String(), "erro", err)
	}
}

func (m *Modulo) trocarImagemHTTP(arq Arquivos, v vinculo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context()) // Proteger garante a identidade
		dados, err := lerImagem(w, r)
		if _, grande := errors.AsType[*http.MaxBytesError](err); grande || len(dados) > imagemMaxima {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, errImagemGrande)
			return
		}
		if err != nil {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Envie a imagem no campo arquivo")
			return
		}
		mime := http.DetectContentType(dados)
		if !mimesImagem[mime] {
			sessao.Problema(w, http.StatusUnprocessableEntity, "A imagem precisa ser png, jpeg ou webp")
			return
		}
		m.concluirImagem(w, r, trocarImagem(r.Context(), m, arq, v, quem, dados, mime))
	}
}

func (m *Modulo) removerImagemHTTP(arq Arquivos, v vinculo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		m.concluirImagem(w, r, trocarImagem(r.Context(), m, arq, v, quem, nil, ""))
	}
}

func (m *Modulo) concluirImagem(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		slog.ErrorContext(r.Context(), "usuario: trocar imagem", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// servirImagem responde a imagem cujo id ler devolve; sem imagem, 404.
func servirImagem(w http.ResponseWriter, r *http.Request, arq Arquivos, tenant pgtype.UUID, id pgtype.UUID, err error) {
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !id.Valid) {
		sessao.Problema(w, http.StatusNotFound, "sem imagem")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "usuario: ler imagem", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	arq.ServirAvulsa(w, r, tenant, id, false)
}

// lerImagem lê o campo arquivo do multipart, até um byte além do limite para recusar com 413.
func lerImagem(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, corpoMaxImagem)
	f, _, err := r.FormFile("arquivo")
	if err != nil {
		return nil, fmt.Errorf("ler imagem: %w", err)
	}
	defer f.Close() //nolint:errcheck // só leitura
	dados, err := io.ReadAll(io.LimitReader(f, imagemMaxima+1))
	if err != nil {
		return nil, fmt.Errorf("ler imagem: %w", err)
	}
	if len(dados) == 0 {
		return nil, errors.New("imagem vazia")
	}
	return dados, nil
}
