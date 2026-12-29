package main

import (
	"context"
	"encoding/base64"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	agctl "github.com/Crud-Make/nm2/api/internal/agente/controladoria"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// portaControladoria liga o agente da controladoria (spec 077) às funções exportadas do módulo, com autor Caco.
// arq pode ser nil quando o agente não recebe documento (pergunta em texto).
type portaControladoria struct {
	pool *pgxpool.Pool
	arq  controladoria.Arquivos
	base *conhecimento.Servico
}

var caco = controladoria.Autor{Caco: true}

// BuscarPasta procura nas ativas; sem nenhuma, nas arquivadas, que vão sem o id.
func (p portaControladoria) BuscarPasta(ctx context.Context, tenant pgtype.UUID, termo string) (agctl.Achado, error) {
	a := agctl.Achado{Pastas: []agctl.Pasta{}}
	ps, err := controladoria.BuscarPasta(ctx, p.pool, tenant, termo)
	for _, x := range ps[:min(len(ps), controladoria.MaxPastas)] {
		a.Pastas = append(a.Pastas, agctl.Pasta{ID: x.ID, Nome: x.Nome, CPF: x.CPF})
	}
	if err == nil && len(ps) == 0 {
		ps, err = controladoria.BuscarPastaArquivada(ctx, p.pool, tenant, termo)
		for _, x := range ps[:min(len(ps), controladoria.MaxPastas)] {
			a.Arquivadas = append(a.Arquivadas, agctl.Pasta{Nome: x.Nome, CPF: x.CPF})
		}
	}
	a.TemMais = len(ps) > controladoria.MaxPastas
	return a, err
}

func (p portaControladoria) CriarPasta(ctx context.Context, quem sessao.Identidade, nome, cpf string) (pgtype.UUID, error) {
	return controladoria.CriarPasta(ctx, p.pool, quem.TenantID, caco, nome, cpf)
}

func (p portaControladoria) GuardarDocumento(ctx context.Context, quem sessao.Identidade, cliente pgtype.UUID, cnj, nome string, dados []byte) error {
	processo, err := controladoria.ProcessoDoCliente(ctx, p.pool, quem.TenantID, cliente, cnj)
	if err != nil {
		return err
	}
	_, err = controladoria.GuardarDocumento(ctx, p.pool, p.arq, quem.TenantID, cliente, processo, caco, nome, dados, "agente")
	if err != nil || p.base == nil {
		return err
	}
	// a memória do cliente é extra: a falha fica no log e o documento continua na pasta
	if err := p.base.EnviarDoCliente(ctx, quem, cliente, processo, nome, dados); err != nil {
		slog.WarnContext(ctx, "agente_interno.memoria_do_cliente", "tenant_id", quem.TenantID.String(), "erro", err)
	}
	return nil
}

func (p portaControladoria) RegistrarPendencia(ctx context.Context, quem sessao.Identidade, cliente pgtype.UUID, tipo, texto string) error {
	_, err := controladoria.RegistrarPendencia(ctx, p.pool, quem.TenantID, cliente, caco, tipo, texto)
	return err
}

// LerAnexo lê da base o anexo guardado que o cartão do Caco referencia (spec 092).
func (p portaControladoria) LerAnexo(_ context.Context, tenant pgtype.UUID, fonte string) ([]byte, error) {
	if p.base == nil {
		return nil, errSemBase
	}
	return p.base.LerArquivo(tenant, fonte)
}

var errSemBase = errors.New("base de conhecimento não ligada")

// midiasDoCaco abre o armazenamento de mídia para a controladoria do chat do Caco guardar o anexo aceito no cartão;
// sem configuração, nil (o aceite falha com erro, nada é gravado pela metade).
func midiasDoCaco(cfg config.Config, pool *pgxpool.Pool) controladoria.Arquivos {
	chave, err := base64.StdEncoding.DecodeString(cfg.MidiaChaveURL)
	if err != nil {
		return nil
	}
	m, err := midia.New(pool, midia.Config{Dir: cfg.MidiaDir, ChaveURL: chave, URLPublica: cfg.APIURLPublica})
	if err != nil {
		return nil
	}
	return m
}
