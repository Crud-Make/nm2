package main

import (
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	agctl "github.com/Crud-Make/nm2/api/internal/agente/controladoria"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/nome"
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

// BuscarPasta procura nas ativas; sem nenhuma, nas arquivadas; sem nenhuma, nas de nome parecido. As duas últimas vão sem o id.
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
	if a.TemMais = len(ps) > controladoria.MaxPastas; err != nil || len(ps) > 0 {
		return a, err
	}
	qs, err := controladoria.PastasParecidas(ctx, p.pool, tenant, termo)
	for _, x := range qs[:min(len(qs), controladoria.MaxPastas)] {
		a.Parecidas = append(a.Parecidas, agctl.Pasta{Nome: x.Nome, Arquivada: x.Arquivada})
	}
	a.TemMais = len(qs) > controladoria.MaxPastas
	return a, err
}

// clienteCitado é o cliente que a pergunta ao acervo cita, resolvido para a busca na base.
type clienteCitado struct {
	pasta   pgtype.UUID
	porNome bool   // pasta achada pelo nome: o histórico do ClickUp não é da pasta, então sem trecho busca em tudo
	busca   string // a pergunta com o nome do cliente (que não vai às buscas de lei)
	aviso   string // qual nome parecido foi usado, ou a pergunta de qual deles é
}

// acharCitado fica com a pasta quando é uma só. Sem o nome exato vale o parecido, porque aqui só se lê: um só é usado, mais de
// um vira pergunta e a busca segue como veio.
func acharCitado(ctx context.Context, pool *pgxpool.Pool, t, pasta pgtype.UUID, cliente, pergunta string) clienteCitado {
	c := clienteCitado{pasta: pasta, busca: pergunta}
	if cliente == "" {
		return c
	}
	p := portaControladoria{pool: pool}
	a, err := p.BuscarPasta(ctx, t, cliente)
	if n := len(a.Parecidas); err == nil && n > 0 {
		nomes := make([]string, n)
		for i, x := range a.Parecidas {
			nomes[i] = x.Nome
		}
		if c.aviso = nome.Aviso(cliente, nomes); n == 1 {
			cliente = nomes[0]
			a, err = p.BuscarPasta(ctx, t, cliente)
		}
	}
	if err == nil && len(a.Pastas) == 1 {
		c.pasta, c.porNome = a.Pastas[0].ID, true
	}
	if !strings.Contains(strings.ToLower(pergunta), strings.ToLower(cliente)) {
		c.busca += " " + cliente // o nome entra na busca por palavra mesmo sem pasta única
	}
	return c
}

// comAviso junta o aviso do nome ao que já houver: o acervo mostra um só.
func comAviso(ts []acervo.Trecho, aviso string) []acervo.Trecho {
	if aviso == "" {
		return ts
	}
	for i := range ts {
		if ts[i].Aviso {
			ts[i].Conteudo = aviso + "\n\n" + ts[i].Conteudo
			return ts
		}
	}
	return append(ts, acervo.Trecho{Conteudo: aviso, Aviso: true})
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
