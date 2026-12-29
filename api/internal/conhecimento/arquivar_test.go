package conhecimento

import (
	"errors"
	"testing"
)

// Pela tela sai a fonte do Drive; a do ClickUp e a ligada à pasta de um cliente ficam, e nenhuma troca o texto.
func TestArquivarPelaTela(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	doDrive := b.indexada(t, b.a, "Drive · Modelos/a.md", tipoDocumento, "honorários")
	doClickUp := b.indexada(t, b.a, "ClickUp · Lista / tarefa", tipoDocumento, "honorários")
	daPasta := b.indexada(t, b.a, "Drive · Clientes/b.md", tipoDocumento, "honorários")
	if _, err := b.pool.Exec(ctx, `WITH c AS (INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente') RETURNING id)
		UPDATE fontes_conhecimento SET cliente_id = (SELECT id FROM c) WHERE tenant_id = $1 AND id = $2`, tenant, daPasta); err != nil {
		t.Fatal(err)
	}
	texto := "outro"
	if _, err := b.s.Editar(ctx, tenant, doDrive, nil, &texto); !errors.Is(err, errImportada) {
		t.Errorf("editou o texto da fonte do Drive: %v", err)
	}
	if err := b.s.arquivarPelaTela(ctx, b.b.TenantID, doDrive); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("outro escritório arquivou: %v", err)
	}
	if err := b.s.arquivarPelaTela(ctx, tenant, doDrive); err != nil || b.estado(t, b.a, doDrive) != estadoArquivada {
		t.Errorf("fonte do Drive não saiu pela tela: %v", err)
	}
	if err := b.s.arquivarPelaTela(ctx, tenant, doClickUp); !errors.Is(err, errImportada) {
		t.Errorf("arquivou a do ClickUp: %v", err)
	}
	if err := b.s.arquivarPelaTela(ctx, tenant, daPasta); !errors.Is(err, errImportada) {
		t.Errorf("arquivou a da pasta do cliente: %v", err)
	}
}
