package formulario

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Capa do formulário (spec 055-F2): a imagem é mídia avulsa do tenant e o id fica em config.capa.imagemId; a página
// pública a busca pelo token. Trocar ou tirar apaga a velha na mesma transação, e o arquivo sai depois do commit.

// corpo-max do contrato no POST .../capa: 5 MB.
const corpoMaxCapaFormulario = 5 << 20

const (
	tituloCapaNaoImagem = "A capa precisa ser uma imagem"
	tituloSemCapa       = "Formulário sem capa"
)

// SubirCapaFormulario grava a imagem nova e tira a anterior, se havia.
func SubirCapaFormulario(ctx context.Context, b tarefa.Transacional, arq tarefa.Arquivos, quem sessao.Identidade, id pgtype.UUID, dados []byte) (Formulario, error) {
	if _, err := buscarFormulario(ctx, db.New(b), quem, id); err != nil {
		return Formulario{}, err
	}
	tipo := midia.MimeDe(dados, "")
	if !strings.HasPrefix(tipo, "image/") {
		return Formulario{}, &tarefa.ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: tituloCapaNaoImagem}
	}
	var nova, velha pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		if nova, err = arq.GuardarAvulsa(ctx, tx, quem.TenantID, dados, tipo, "capa"); err != nil {
			return fmt.Errorf("guardar capa do formulário: %w", err)
		}
		velha, err = db.New(tx).GravarImagemCapaFormulario(ctx, db.GravarImagemCapaFormularioParams{ImagemID: nova.String(),
			TenantID: quem.TenantID, ID: id})
		if err != nil {
			return erroDaCapa(err)
		}
		return apagarMidiaDaCapa(ctx, tx, arq, quem.TenantID, velha)
	})
	if err != nil {
		tarefa.RemoverArquivos(ctx, arq, quem.TenantID, []pgtype.UUID{nova})
		return Formulario{}, err
	}
	tarefa.RemoverArquivos(ctx, arq, quem.TenantID, idsValidos(velha))
	return VerFormulario(ctx, b, quem, id)
}

// ApagarCapaFormulario tira a imagem; sem imagem também devolve o formulário.
func ApagarCapaFormulario(ctx context.Context, b tarefa.Transacional, arq tarefa.Arquivos, quem sessao.Identidade, id pgtype.UUID) (Formulario, error) {
	if _, err := buscarFormulario(ctx, db.New(b), quem, id); err != nil {
		return Formulario{}, err
	}
	var velha pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		velha, err = db.New(tx).TirarImagemCapaFormulario(ctx, db.TirarImagemCapaFormularioParams{TenantID: quem.TenantID, ID: id})
		if err != nil {
			return erroDaCapa(err)
		}
		return apagarMidiaDaCapa(ctx, tx, arq, quem.TenantID, velha)
	})
	if err != nil {
		return Formulario{}, err
	}
	tarefa.RemoverArquivos(ctx, arq, quem.TenantID, idsValidos(velha))
	return VerFormulario(ctx, b, quem, id)
}

func erroDaCapa(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrFormularioNaoEncontrado
	}
	return fmt.Errorf("gravar capa do formulário: %w", err)
}

// apagarMidiaDaCapa tira a linha da mídia anterior; já apagada ou sem anterior, nada.
func apagarMidiaDaCapa(ctx context.Context, tx pgx.Tx, arq tarefa.Arquivos, tenant, velha pgtype.UUID) error {
	if !velha.Valid {
		return nil
	}
	if err := arq.ApagarAvulsa(ctx, tx, tenant, velha); err != nil && !errors.Is(err, midia.ErrMidiaNaoEncontrada) {
		return fmt.Errorf("apagar capa velha do formulário: %w", err)
	}
	return nil
}

func idsValidos(id pgtype.UUID) []pgtype.UUID {
	if !id.Valid {
		return nil
	}
	return []pgtype.UUID{id}
}

func subirCapaFormularioHTTP(b tarefa.Transacional, arq tarefa.Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := formularioDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := buscarFormulario(r.Context(), db.New(b), quem, id); err != nil {
			responderFormulario(w, r, "achar formulário", 0, nil, err)
			return
		}
		dados, err := lerCapaFormulario(r)
		if err != nil {
			tarefa.RecusarCorpo(w, err)
			return
		}
		f, err := SubirCapaFormulario(r.Context(), b, arq, quem, id, dados)
		responderFormulario(w, r, "subir capa do formulário", http.StatusOK, f, err)
	}
}

// lerCapaFormulario lê o campo arquivo do multipart; o corpo já vem limitado a 5 MB.
func lerCapaFormulario(r *http.Request) ([]byte, error) {
	f, _, err := r.FormFile("arquivo")
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		return nil, tarefa.ErrCorpoGrande
	}
	if err != nil {
		return nil, fmt.Errorf("ler capa do formulário: %w", err)
	}
	defer f.Close() //nolint:errcheck // só leitura
	dados, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("ler capa do formulário: %w", err)
	}
	if len(dados) == 0 {
		return nil, errors.New("capa vazia")
	}
	return dados, nil
}

func apagarCapaFormularioHTTP(b tarefa.Transacional, arq tarefa.Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := formularioDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		f, err := ApagarCapaFormulario(r.Context(), b, arq, quem, id)
		responderFormulario(w, r, "apagar capa do formulário", http.StatusOK, f, err)
	}
}

// verCapaPublicaHTTP serve a imagem pelo token; despublicado, apagado ou sem capa dão o mesmo 404.
func verCapaPublicaHTTP(b tarefa.Transacional, arq tarefa.Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, err := formularioPorToken(r.Context(), b, r.PathValue("token"))
		if err != nil {
			responderFormulario(w, r, "ver capa do formulário", 0, nil, err)
			return
		}
		var imagem pgtype.UUID
		if f.config.Capa == nil || imagem.Scan(f.config.Capa.ImagemID) != nil {
			sessao.Problema(w, http.StatusNotFound, tituloSemCapa)
			return
		}
		arq.ServirAvulsa(w, r, f.tenant, imagem, false)
	}
}
