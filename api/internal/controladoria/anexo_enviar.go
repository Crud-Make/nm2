package controladoria

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// NovoAnexo é o arquivo enviado para a pasta.
type NovoAnexo struct {
	Nome   string
	Origem string
	Dados  []byte
}

// EnviarAnexo guarda o arquivo na pasta ativa do escritório (spec 031-D, cenário 29); o nome mostrado é o original.
func EnviarAnexo(ctx context.Context, b Transacional, arq Arquivos, tenant, usuario, cliente pgtype.UUID, n NovoAnexo) (pgtype.UUID, error) {
	if int64(len(n.Dados)) > anexoMaximo {
		return pgtype.UUID{}, ErrAnexoGrande
	}
	mime := midia.MimeDe(n.Dados, n.Nome)
	if !mimesAnexo[mime] {
		return pgtype.UUID{}, ErrAnexoTipo
	}
	var id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		midiaID, err := arq.GuardarAvulsa(ctx, tx, tenant, n.Dados, mime, n.Nome)
		if err != nil {
			return fmt.Errorf("guardar arquivo: %w", err)
		}
		a, err := db.New(tx).InserirAnexo(ctx, db.InserirAnexoParams{TenantID: tenant, ClienteID: cliente, Nome: n.Nome,
			MidiaID: midiaID, Origem: n.Origem, EnviadoPor: usuario})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrClienteNaoEncontrado
		}
		if err != nil {
			return fmt.Errorf("inserir anexo: %w", err)
		}
		id = a.ID
		return nil
	})
	if err != nil {
		return pgtype.UUID{}, err
	}
	slog.InfoContext(ctx, "anexo_guardado", "tenant_id", tenant.String(), "cliente_id", cliente.String(), "anexo_id", id.String())
	return id, nil
}

func enviarAnexoHTTP(b Transacional, arq Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, ok := idDoCaminho(w, r, tituloNaoEncontrado)
		if !ok {
			return
		}
		n, err := lerAnexo(r)
		if err != nil {
			recusarCorpo(w, err, "anexo invalido")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		id, err := EnviarAnexo(r.Context(), b, arq, quem.TenantID, quem.UsuarioID, cliente, n)
		switch {
		case errors.Is(err, ErrClienteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
		case errors.Is(err, ErrAnexoGrande):
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		case errors.Is(err, ErrAnexoTipo):
			sessao.Problema(w, http.StatusUnsupportedMediaType, "tipo de arquivo nao aceito")
		case err != nil:
			falhar(w, r, "enviar anexo", err)
		default:
			responder(w, http.StatusCreated, map[string]string{"id": id.String()})
		}
	}
}

// lerAnexo lê o multipart: arquivo (obrigatório), origem e nome (opcionais).
func lerAnexo(r *http.Request) (NovoAnexo, error) {
	f, cab, err := r.FormFile("arquivo")
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		return NovoAnexo{}, errCorpoGrande
	}
	if err != nil {
		return NovoAnexo{}, fmt.Errorf("ler arquivo: %w", err)
	}
	defer f.Close() //nolint:errcheck // só leitura
	dados, err := io.ReadAll(io.LimitReader(f, anexoMaximo+1))
	if err != nil {
		return NovoAnexo{}, fmt.Errorf("ler arquivo: %w", err)
	}
	n := NovoAnexo{Nome: strings.TrimSpace(r.FormValue("nome")), Origem: r.FormValue("origem"), Dados: dados}
	if n.Nome == "" {
		n.Nome = strings.TrimSpace(cab.Filename)
	}
	if n.Origem == "" {
		n.Origem = "upload"
	}
	if n.Nome == "" || len(n.Nome) > 255 || !origensAnexo[n.Origem] || len(dados) == 0 {
		return NovoAnexo{}, errors.New("anexo incompleto")
	}
	return n, nil
}
