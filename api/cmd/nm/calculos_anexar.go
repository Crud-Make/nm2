package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// tipoDocumentoCalculo é a chave da lista tipo_documento que o anexo do cálculo leva, quando o escritório a tem.
const tipoDocumentoCalculo = "calculo"

// anexadorDeCalculo liga o calculo.Anexador aos anexos da pasta (spec 031-D): a Idempotency-Key vale por pasta, como
// no envio da tela, e o anexo é ligado ao processo do cálculo (spec 077).
type anexadorDeCalculo struct {
	pool *pgxpool.Pool
	arq  controladoria.Arquivos
}

var errSemMidia = errors.New("armazenamento de mídia não ligado")

func (a anexadorDeCalculo) Anexar(ctx context.Context, quem sessao.Identidade, cliente, processo pgtype.UUID, nome, mime string,
	conteudo []byte, chave pgtype.UUID) (pgtype.UUID, error) {
	if a.arq == nil {
		return pgtype.UUID{}, errSemMidia
	}
	n := controladoria.NovoAnexo{Nome: nome, Origem: "upload", Dados: conteudo, Chave: chave, Tipo: tipoDocumentoCalculo}
	id, err := controladoria.EnviarAnexo(ctx, a.pool, a.arq, quem.TenantID, quem.UsuarioID, cliente, n)
	if errors.Is(err, controladoria.ErrTipoDocumento) {
		n.Tipo = "" // a lista do escritório não tem "calculo": vai com nome livre
		id, err = controladoria.EnviarAnexo(ctx, a.pool, a.arq, quem.TenantID, quem.UsuarioID, cliente, n)
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("anexo do cálculo (%s): %w", mime, err)
	}
	if !processo.Valid {
		return id, nil
	}
	err = controladoria.MoverAnexo(ctx, a.pool, quem.TenantID, cliente, id, processo, controladoria.Autor{UsuarioID: quem.UsuarioID})
	if errors.Is(err, controladoria.ErrProcessoDeFora) {
		// processo que não é desta pasta: o arquivo fica na pasta, sem processo
		slog.WarnContext(ctx, "calculo: anexo sem processo", "tenant_id", quem.TenantID.String(), "anexo_id", id.String())
		return id, nil
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("ligar anexo do cálculo ao processo: %w", err)
	}
	return id, nil
}
