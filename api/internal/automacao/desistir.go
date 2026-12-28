package automacao

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/automacao/acao"
	"github.com/Crud-Make/nm2/api/internal/aviso"
)

// intervaloAviso: no máximo um aviso de automação falhando por escritório a cada 15 min (item 15).
const intervaloAviso = 15 * time.Minute

// prazoDesistir: a desistência grava num contexto próprio, porque o do job pode já ter vencido.
const prazoDesistir = 5 * time.Second

// desistir fecha a execução depois da última tentativa: o que faltava vira falha, e a Central ganha o aviso crítico.
func (m *Modulo) desistir(ctx context.Context, tenantID, id pgtype.UUID, causa error) error {
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoDesistir)
	defer cancelar()
	slog.ErrorContext(ctx, "automacao.execucao_desistida", "tenant_id", tenantID.String(), "execucao_id", id.String(), "erro", causa)
	p, ok, err := m.carregar(ctx, tenantID, id)
	if err != nil || !ok {
		return err
	}
	if err := m.salvar(ctx, tenantID, id, completar(p.feitas, p.regra.Acoes, acao.Falhou, motivoErroInterno), time.Time{}); err != nil {
		return err
	}
	err = aviso.AbrirEspacado(ctx, m.pool, aviso.Novo{
		TenantID: tenantID, Tipo: aviso.AutomacaoFalhando, Gravidade: aviso.Critico,
		Titulo: "Automação falhando", Corpo: "A regra " + p.regra.Nome + " não conseguiu terminar depois de 5 tentativas.",
		RefTipo: "automacao",
	}, intervaloAviso)
	if err != nil {
		return fmt.Errorf("avisar automação falhando: %w", err)
	}
	return nil
}
