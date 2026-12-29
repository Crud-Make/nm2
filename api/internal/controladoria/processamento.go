package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ErrProcessamentoTravado é o cliente cujos arquivos aguardam autorização expressa para serem processados.
var ErrProcessamentoTravado = errors.New("processamento do cliente aguarda autorização")

// ProcessamentoAutorizado diz se os arquivos do cliente podem ser vinculados e lidos; inexistente é ErrClienteNaoEncontrado.
func ProcessamentoAutorizado(ctx context.Context, b Banco, tenant, cliente pgtype.UUID) (bool, error) {
	var ok bool
	err := b.QueryRow(ctx, `SELECT processamento_autorizado FROM clientes WHERE tenant_id = $1 AND id = $2`, tenant, cliente).Scan(&ok)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrClienteNaoEncontrado
	}
	if err != nil {
		return false, fmt.Errorf("ler trava de processamento: %w", err)
	}
	return ok, nil
}

// exigirProcessamento devolve ErrProcessamentoTravado quando o cliente está travado.
func exigirProcessamento(ctx context.Context, b Banco, tenant, cliente pgtype.UUID) error {
	ok, err := ProcessamentoAutorizado(ctx, b, tenant, cliente)
	if err == nil && !ok {
		return ErrProcessamentoTravado
	}
	return err
}

// AlterarProcessamento trava ou autoriza e registra no histórico quem e quando. Ao autorizar, vincula os importados que
// ficaram aguardando; os documentos da pasta voltam à leitura do Caco pela data da autorização (caco.DocumentosPendentes).
func AlterarProcessamento(ctx context.Context, b Transacional, tenant, cliente pgtype.UUID, autorizado bool, a Autor) error {
	return pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error {
		var antes bool
		err := tx.QueryRow(ctx, `SELECT processamento_autorizado FROM clientes WHERE tenant_id = $1 AND id = $2 AND arquivado_em IS NULL FOR UPDATE`,
			tenant, cliente).Scan(&antes)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrClienteNaoEncontrado
		}
		if err != nil {
			return fmt.Errorf("ler trava de processamento: %w", err)
		}
		if antes == autorizado {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE clientes SET processamento_autorizado = $3, processamento_alterado_em = now()
			WHERE tenant_id = $1 AND id = $2`, tenant, cliente, autorizado); err != nil {
			return fmt.Errorf("gravar trava de processamento: %w", err)
		}
		acao := "processamento_travado"
		if autorizado {
			acao = "processamento_autorizado"
		}
		if err := registrarHistorico(ctx, tx, tenant, cliente, a, acao, map[string]bool{"autorizado": antes}, map[string]bool{"autorizado": autorizado}); err != nil {
			return err
		}
		if autorizado {
			_, err = VincularImportados(ctx, tx, tenant, cliente, a)
		}
		return err
	})
}

func processamentoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, ok := idDoCaminho(w, r, tituloNaoEncontrado)
		if !ok {
			return
		}
		var corpo struct {
			Autorizado *bool `json:"autorizado"`
		}
		if err := lerCorpo(r, &corpo); err != nil || corpo.Autorizado == nil {
			sessao.Problema(w, http.StatusBadRequest, "autorizado obrigatorio")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		err := AlterarProcessamento(r.Context(), b, quem.TenantID, cliente, *corpo.Autorizado, Autor{UsuarioID: quem.UsuarioID})
		if errors.Is(err, ErrClienteNaoEncontrado) {
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
			return
		}
		if err != nil {
			falhar(w, r, "alterar processamento", err)
			return
		}
		responder(w, http.StatusOK, map[string]bool{"autorizado": *corpo.Autorizado})
	}
}
