package main

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// pastaDoCliente liga a porta tarefa.PastaDoCliente (spec 100) à controladoria, e a memória do Caco ao conhecimento.
type pastaDoCliente struct {
	pool   *pgxpool.Pool
	midias *midia.Modulo
	base   *conhecimento.Servico
}

var _ tarefa.PastaDoCliente = pastaDoCliente{}

func autorDaPasta(a tarefa.AutorPasta) controladoria.Autor {
	return controladoria.Autor{UsuarioID: a.UsuarioID, Caco: a.Caco}
}

func (p pastaDoCliente) Identificar(ctx context.Context, tenant pgtype.UUID, c tarefa.CandidatoPasta) (tarefa.IdentificacaoPasta, error) {
	id, err := controladoria.IdentificarCliente(ctx, p.pool, tenant, controladoria.CandidatoImportado{
		NomeTarefa: c.NomeTarefa, NomeLista: c.NomeLista, Textos: c.Textos,
	})
	return tarefa.IdentificacaoPasta{ClienteID: id.ClienteID, Regra: id.Regra, Motivo: id.Motivo, Candidatos: id.Candidatos}, err
}

func (p pastaDoCliente) CriarPastaImportada(ctx context.Context, tenant pgtype.UUID, a tarefa.AutorPasta, nome string) (pgtype.UUID, string, error) {
	return controladoria.CriarPastaImportada(ctx, p.pool, tenant, autorDaPasta(a), nome)
}

func (p pastaDoCliente) AnexarNaPasta(ctx context.Context, tenant, cliente pgtype.UUID, a tarefa.AutorPasta, anexos []tarefa.AnexoDaPasta) (int, error) {
	ms := make([]controladoria.MidiaImportada, 0, len(anexos))
	for _, x := range anexos {
		ms = append(ms, controladoria.MidiaImportada{MidiaID: x.MidiaID, Nome: x.Nome})
	}
	return controladoria.AnexarImportados(ctx, p.pool, tenant, cliente, autorDaPasta(a), ms)
}

func (p pastaDoCliente) TrocarNaPasta(ctx context.Context, tx pgx.Tx, tenant, cliente pgtype.UUID, a tarefa.AutorPasta, novas map[pgtype.UUID]pgtype.UUID) error {
	return controladoria.TrocarImportados(ctx, tx, tenant, cliente, autorDaPasta(a), novas)
}

func (p pastaDoCliente) Autorizado(ctx context.Context, tenant, cliente pgtype.UUID) (bool, error) {
	return controladoria.ClienteAutorizado(ctx, p.pool, tenant, cliente)
}

// Memorizar manda à memória do cliente (EnviarDoCliente) ou, sem cliente, ao material interno (Enviar). A mídia que
// não se lê fica fora da memória, com aviso no log: o documento continua na pasta.
func (p pastaDoCliente) Memorizar(ctx context.Context, tenant pgtype.UUID, a tarefa.AutorPasta, m tarefa.MemoriaDaPasta) error {
	if p.base == nil {
		return nil
	}
	dados := m.Dados
	if dados == nil && m.MidiaID.Valid {
		var err error
		if dados, err = p.midias.Ler(tenant, m.MidiaID, midia.MaximoUpload); err != nil {
			slog.WarnContext(ctx, "clicknm.memoria_do_anexo", "tenant_id", tenant.String(), "erro", err)
			return nil
		}
	}
	quem := sessao.Identidade{TenantID: tenant, UsuarioID: a.UsuarioID, Papel: sessao.Admin}
	if m.ClienteID.Valid {
		return p.base.EnviarDoCliente(ctx, quem, m.ClienteID, pgtype.UUID{}, m.Nome, dados)
	}
	_, err := p.base.Enviar(ctx, quem, m.Nome, m.Nome, dados)
	return err
}

// importadorClickUp é o worker tarefa.importar_clickup com a porta da pasta do cliente (spec 055-K e 100) e a máscara de
// credenciais da base ligadas (spec 102, cenário 13).
func importadorClickUp(pool *pgxpool.Pool, e envio, m modulos) *tarefa.ImportadorClickUp {
	return tarefa.NovoImportadorClickUp(pool, e.midias, e.cifra, clienteClickUp, conhecimento.MascararCredenciais).
		ComPasta(pastaDoCliente{pool: pool, midias: e.midias, base: m.base})
}
