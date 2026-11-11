package tarefa

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/midia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// NovoAnexo é o arquivo do POST; Comentario e Chave inválidos (zero) = da tarefa e sem repetição protegida.
type NovoAnexo struct {
	Nome       string
	Dados      []byte
	Comentario pgtype.UUID
	Chave      pgtype.UUID
}

// errChaveRepetidaAnexo desfaz a transação quando outro envio com a mesma chave chegou antes.
var errChaveRepetidaAnexo = errors.New("idempotency-key repetida")

// EnviarAnexo guarda o arquivo (tipo detectado pelos bytes) e liga à tarefa ou ao comentário dela; a mesma chave
// devolve o anexo já gravado. Se a transação falhar, o arquivo sai do disco.
func EnviarAnexo(ctx context.Context, b Transacional, arq Arquivos, quem sessao.Identidade, tarefa pgtype.UUID, n NovoAnexo) (AnexoTarefa, error) {
	acesso, err := tarefaVisivel(ctx, b, quem, tarefa)
	if err != nil {
		return AnexoTarefa{}, err
	}
	id, ok, err := anexoDaChave(ctx, b, quem.TenantID, tarefa, n.Chave)
	if err == nil && !ok {
		id, err = gravarAnexo(ctx, b, arq, quem, acesso, n)
	}
	if errors.Is(err, errChaveRepetidaAnexo) {
		id, _, err = anexoDaChave(ctx, b, quem.TenantID, tarefa, n.Chave)
	}
	if err != nil {
		return AnexoTarefa{}, err
	}
	return anexoMontado(ctx, b, quem.TenantID, tarefa, id)
}

func gravarAnexo(ctx context.Context, b Transacional, arq Arquivos, quem sessao.Identidade, acesso db.AcessoDaTarefaRow, n NovoAnexo) (pgtype.UUID, error) {
	var midiaID, id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		if midiaID, err = arq.GuardarAvulsa(ctx, tx, quem.TenantID, n.Dados, midia.MimeDe(n.Dados, n.Nome), n.Nome); err != nil {
			return fmt.Errorf("guardar arquivo: %w", err)
		}
		a, err := db.New(tx).CriarAnexo(ctx, db.CriarAnexoParams{TenantID: quem.TenantID, TarefaID: acesso.ID, ComentarioID: n.Comentario,
			MidiaID: midiaID, Nome: n.Nome, EnviadoPor: quem.UsuarioID, ChaveIdempotencia: n.Chave})
		if errors.Is(err, pgx.ErrNoRows) {
			return errChaveRepetidaAnexo
		}
		if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23503" {
			return recusaDoCampo("Comentário não é desta tarefa", "comentarioId")
		}
		if err != nil {
			return fmt.Errorf("criar anexo: %w", err)
		}
		id = a.ID
		return avisarListaDaTarefa(ctx, tx, quem.TenantID, acesso)
	})
	if err != nil && midiaID.Valid {
		removerArquivos(ctx, arq, quem.TenantID, []pgtype.UUID{midiaID})
	}
	if err == nil {
		slog.InfoContext(ctx, "tarefa: anexo_guardado", "tenant_id", quem.TenantID.String(), "anexo_id", id.String())
	}
	return id, err
}

func anexoDaChave(ctx context.Context, b Banco, tenant, tarefa, chave pgtype.UUID) (pgtype.UUID, bool, error) {
	if !chave.Valid {
		return pgtype.UUID{}, false, nil
	}
	id, err := db.New(b).AnexoPorChave(ctx, db.AnexoPorChaveParams{TenantID: tenant, TarefaID: tarefa, ChaveIdempotencia: chave})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, false, nil
	}
	if err != nil {
		return pgtype.UUID{}, false, fmt.Errorf("anexo pela chave: %w", err)
	}
	return id, true, nil
}

func anexoMontado(ctx context.Context, b Banco, tenant, tarefa, id pgtype.UUID) (AnexoTarefa, error) {
	todos, err := anexosDaTarefaTodos(ctx, db.New(b), tenant, tarefa)
	if err != nil {
		return AnexoTarefa{}, err
	}
	for _, a := range todos {
		if a.ID == id.String() {
			return a.AnexoTarefa, nil
		}
	}
	return AnexoTarefa{}, ErrAnexoNaoEncontrado
}

// lerAnexo lê o multipart: arquivo (obrigatório, até 25 MB) e comentarioId (opcional).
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
	if len(dados) > anexoMaximo {
		return NovoAnexo{}, errCorpoGrande
	}
	n := NovoAnexo{Nome: nomeDoAnexo(cab.Filename), Dados: dados}
	if len(dados) == 0 {
		return NovoAnexo{}, errors.New("arquivo vazio")
	}
	if c := r.FormValue("comentarioId"); c != "" && n.Comentario.Scan(c) != nil {
		return NovoAnexo{}, errors.New("comentarioId inválido")
	}
	return n, nil
}

// nomeDoAnexo tira a pasta e os caracteres de controle e corta no limite; vazio vira "arquivo".
func nomeDoAnexo(nome string) string {
	nome = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, path.Base(strings.ReplaceAll(nome, `\`, "/")))
	if nome = strings.TrimSpace(nome); nome == "" || nome == "." || nome == "/" {
		return "arquivo"
	}
	if r := []rune(nome); len(r) > nomeAnexoMax {
		return string(r[:nomeAnexoMax])
	}
	return nome
}

func enviarAnexoHTTP(b Transacional, arq Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefaVisivelDoCaminho(w, r, b)
		if !ok {
			return
		}
		chave, ok := chaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		n, err := lerAnexo(r)
		if err != nil {
			recusarCorpo(w, err)
			return
		}
		n.Chave = chave
		quem, _ := sessao.Ler(r.Context())
		a, err := EnviarAnexo(r.Context(), b, arq, quem, id, n)
		if err != nil {
			falharConversa(w, r, "enviar anexo", err)
			return
		}
		responder(w, http.StatusCreated, a)
	}
}
