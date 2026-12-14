package controladoria

import (
	"cmp"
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

// NovoAnexo é o arquivo enviado para a pasta; Chave inválida (zero) = sem repetição protegida.
// Item, quando vem, é o item do barema que o arquivo comprova (cenário 33).
type NovoAnexo struct {
	Nome   string
	Origem string
	Dados  []byte
	Chave  pgtype.UUID
	Item   pgtype.UUID
	Tipo   string // chave da lista tipo_documento; vazio = nome livre (spec 070)
}

// errChaveRepetida desfaz a transação quando outro envio com a mesma chave chegou antes.
var errChaveRepetida = errors.New("idempotency-key repetida")

// errChaveSumiu diz que o anexo da chave foi apagado entre o rollback e a releitura; nunca vira 201 com id vazio.
var errChaveSumiu = errors.New("anexo da idempotency-key sumiu")

// EnviarAnexo guarda o arquivo na pasta ativa do escritório (spec 031-D, cenário 29); o nome mostrado é o original.
// A chave vale por cliente (Thiago, 04/11): a mesma chave na mesma pasta devolve o anexo já criado.
// Se esse anexo some antes da releitura, tenta gravar de novo uma vez.
func EnviarAnexo(ctx context.Context, b Transacional, arq Arquivos, tenant, usuario, cliente pgtype.UUID, n NovoAnexo) (pgtype.UUID, error) {
	if int64(len(n.Dados)) > anexoMaximo {
		return pgtype.UUID{}, ErrAnexoGrande
	}
	if err := tipoDocumentoAtivo(ctx, b, tenant, n.Tipo); err != nil {
		return pgtype.UUID{}, err
	}
	mime := midia.MimeDe(n.Dados, n.Nome)
	if !mimesAnexo[mime] {
		return pgtype.UUID{}, ErrAnexoTipo
	}
	id, err := tentarAnexo(ctx, b, arq, tenant, usuario, cliente, mime, n)
	if errors.Is(err, errChaveSumiu) {
		id, err = tentarAnexo(ctx, b, arq, tenant, usuario, cliente, mime, n)
	}
	if err != nil {
		return pgtype.UUID{}, err
	}
	slog.InfoContext(ctx, "anexo_guardado", "tenant_id", tenant.String(), "cliente_id", cliente.String(), "anexo_id", id.String())
	return id, nil
}

// tentarAnexo devolve o anexo da chave ou grava um novo; qualquer erro depois de gravar o arquivo apaga o arquivo do disco.
func tentarAnexo(ctx context.Context, b Transacional, arq Arquivos, tenant, usuario, cliente pgtype.UUID, mime string, n NovoAnexo) (pgtype.UUID, error) {
	if id, ok, err := anexoDaChave(ctx, b, tenant, cliente, n.Chave); err != nil || ok {
		return id, err
	}
	var midiaID, id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		if midiaID, err = arq.GuardarAvulsa(ctx, tx, tenant, n.Dados, mime, n.Nome); err != nil {
			return fmt.Errorf("guardar arquivo: %w", err)
		}
		if id, err = inserirAnexo(ctx, tx, tenant, usuario, cliente, midiaID, n); err != nil {
			return err
		}
		return ligarItemAoAnexo(ctx, tx, tenant, usuario, cliente, n.Item, id)
	})
	if err != nil && midiaID.Valid {
		if errRm := arq.RemoverArquivo(tenant, midiaID); errRm != nil {
			slog.ErrorContext(ctx, "anexo_arquivo_orfao", "tenant_id", tenant.String(), "midia_id", midiaID.String(), "erro", errRm)
		}
	}
	if !errors.Is(err, errChaveRepetida) {
		return id, err
	}
	id, ok, err := anexoDaChave(ctx, b, tenant, cliente, n.Chave)
	if err == nil && !ok {
		err = errChaveSumiu
	}
	return id, err
}

// anexoDaChave acha o anexo já criado com a chave nesta pasta; sem chave, não procura.
func anexoDaChave(ctx context.Context, q db.DBTX, tenant, cliente, chave pgtype.UUID) (pgtype.UUID, bool, error) {
	if !chave.Valid {
		return pgtype.UUID{}, false, nil
	}
	id, err := db.New(q).AnexoPorChave(ctx, db.AnexoPorChaveParams{TenantID: tenant, ClienteID: cliente, ChaveIdempotencia: chave})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, false, nil
	}
	if err != nil {
		return pgtype.UUID{}, false, fmt.Errorf("anexo pela chave: %w", err)
	}
	return id, true, nil
}

// inserirAnexo grava a linha; sem linha de volta, ou a chave já foi usada ou a pasta não é ativa deste escritório.
func inserirAnexo(ctx context.Context, tx pgx.Tx, tenant, usuario, cliente, midiaID pgtype.UUID, n NovoAnexo) (pgtype.UUID, error) {
	a, err := db.New(tx).InserirAnexo(ctx, db.InserirAnexoParams{TenantID: tenant, ClienteID: cliente, Nome: n.Nome,
		MidiaID: midiaID, Origem: n.Origem, EnviadoPor: usuario, ChaveIdempotencia: n.Chave, Tipo: textoOuNulo(n.Tipo)})
	if errors.Is(err, pgx.ErrNoRows) {
		if _, repetida, errChave := anexoDaChave(ctx, tx, tenant, cliente, n.Chave); errChave != nil || repetida {
			return pgtype.UUID{}, cmp.Or(errChave, errChaveRepetida)
		}
		return pgtype.UUID{}, ErrClienteNaoEncontrado
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("inserir anexo: %w", err)
	}
	ev := db.RegistrarEventoAnexoParams{TenantID: tenant, ClienteID: cliente, Nome: n.Nome, AutorID: usuario}
	if err := db.New(tx).RegistrarEventoAnexo(ctx, ev); err != nil {
		return pgtype.UUID{}, fmt.Errorf("evento do anexo: %w", err)
	}
	return a.ID, nil
}

func enviarAnexoHTTP(b Transacional, arq Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, ok := idDoCaminho(w, r, tituloNaoEncontrado)
		if !ok {
			return
		}
		var chave pgtype.UUID
		if k := r.Header.Get("Idempotency-Key"); k != "" && chave.Scan(k) != nil {
			sessao.Problema(w, http.StatusBadRequest, tituloChaveInvalida)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := pastaDoTenant(r.Context(), b, quem.TenantID, cliente); err != nil {
			falharAnexo(w, r, err)
			return
		}
		n, err := lerAnexo(r)
		if err != nil {
			recusarCorpo(w, err, "anexo invalido")
			return
		}
		n.Chave = chave
		id, err := EnviarAnexo(r.Context(), b, arq, quem.TenantID, quem.UsuarioID, cliente, n)
		switch {
		case errors.Is(err, ErrClienteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
		case errors.Is(err, ErrItemDeOutraPasta):
			sessao.Problema(w, http.StatusUnprocessableEntity, "O item do barema não é desta pasta")
		case errors.Is(err, ErrTipoDocumento):
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloTipoDocumento)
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

// lerAnexo lê o multipart: arquivo (obrigatório), origem, nome e itemBaremaId (opcionais).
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
	n := NovoAnexo{Nome: strings.TrimSpace(r.FormValue("nome")), Origem: r.FormValue("origem"), Dados: dados, Tipo: r.FormValue("tipo")}
	if n.Nome == "" {
		n.Nome = strings.TrimSpace(cab.Filename)
	}
	if n.Origem == "" {
		n.Origem = "upload"
	}
	if n.Nome == "" || len(n.Nome) > 255 || !origensAnexo[n.Origem] || len(dados) == 0 {
		return NovoAnexo{}, errors.New("anexo incompleto")
	}
	if item := r.FormValue("itemBaremaId"); item != "" && n.Item.Scan(item) != nil {
		return NovoAnexo{}, errors.New("itemBaremaId inválido")
	}
	return n, nil
}
