package minutas

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// conferirPedido barra antes de gravar o contato, o modelo ou o documento de outro tenant (404) e o documento que
// não está pronto (409): a minuta não nasce com contexto faltando. Devolve o nome do contato para a resposta; a origem
// sigilosa liga o sigilo do pedido.
func (m *Modulo) conferirPedido(ctx context.Context, p *Pedido) (string, error) {
	nomes, err := contato.Nomes(ctx, m.pool, p.TenantID, []pgtype.UUID{p.ContatoID})
	if err != nil {
		return "", err
	}
	nome, ok := nomes[p.ContatoID]
	if !ok {
		return "", ErrNaoEncontrada
	}
	if err := m.conferirModelo(ctx, p.TenantID, p.ModeloID); err != nil {
		return "", err
	}
	if err := m.conferirOrigem(ctx, p); err != nil {
		return "", err
	}
	return nome, m.conferirDocumentos(ctx, p.TenantID, p.ContatoID, p.DocumentoIDs)
}

func (m *Modulo) conferirModelo(ctx context.Context, tenant, modeloID pgtype.UUID) error {
	if !modeloID.Valid {
		return nil
	}
	mod, err := db.New(m.pool).AcharModelo(ctx, db.AcharModeloParams{TenantID: tenant, ID: modeloID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !mod.Ativo) {
		return ErrNaoEncontrada
	}
	if err != nil {
		return fmt.Errorf("achar modelo: %w", err)
	}
	if mod.Estado != "pronto" {
		return DocumentoNaoPronto{ID: mod.ArquivoID, Estado: mod.Estado}
	}
	return nil
}

func (m *Modulo) conferirDocumentos(ctx context.Context, tenant, contatoID pgtype.UUID, ids []pgtype.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	docs, err := db.New(m.pool).ListarDocumentosContato(ctx, db.ListarDocumentosContatoParams{TenantID: tenant, ContatoID: contatoID})
	if err != nil {
		return fmt.Errorf("listar documentos: %w", err)
	}
	estados := make(map[pgtype.UUID]string, len(docs))
	for _, d := range docs {
		estados[d.ID] = d.Estado
	}
	for _, id := range ids {
		estado, ok := estados[id]
		if !ok {
			return ErrNaoEncontrada
		}
		if estado != "pronto" {
			return DocumentoNaoPronto{ID: id, Estado: estado}
		}
	}
	return nil
}

// agendar põe o job na transação da minuta: ou os dois, ou nenhum.
func (m *Modulo) agendar(ctx context.Context, tx pgx.Tx, tenant, minuta pgtype.UUID) error {
	if _, err := m.fila.InsertTx(ctx, tx, GerarArgs{TenantID: tenant.String(), MinutaID: minuta.String()}, nil); err != nil {
		return fmt.Errorf("agendar geração: %w", err)
	}
	return nil
}

// constraintPerfilMinuta é a FK de minutas para perfis_escrita (migration 0128).
const constraintPerfilMinuta = "minutas_perfil_fk"

// conferirPerfil barra o perfil de outra pessoa ou de outro tenant (404) e devolve o nome para o "Veio de".
func (m *Modulo) conferirPerfil(ctx context.Context, p Pedido) (string, error) {
	if !p.PerfilID.Valid {
		return "", nil
	}
	if !p.CriadaPor.Valid {
		return "", ErrPerfilNaoEncontrado // o perfil é de um advogado; o agente não tem
	}
	r, err := db.New(m.pool).AcharPerfilEscrita(ctx, db.AcharPerfilEscritaParams{TenantID: p.TenantID, ID: p.PerfilID, DonoID: p.CriadaPor})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrPerfilNaoEncontrado
	}
	if err != nil {
		return "", fmt.Errorf("achar perfil: %w", err)
	}
	return r.Nome, nil
}

// erroDaMinuta traduz o perfil apagado entre a conferência e o INSERT em ErrPerfilNaoEncontrado.
func erroDaMinuta(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.ConstraintName == constraintPerfilMinuta {
		return ErrPerfilNaoEncontrado
	}
	return fmt.Errorf("criar minuta: %w", err)
}
