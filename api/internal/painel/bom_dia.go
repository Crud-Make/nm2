package painel

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Tipos das situações do Bom dia, em ordem de gravidade (spec 093: dinheiro e prazos primeiro).
const (
	ValorEmAtraso         = "valor_em_atraso"
	ProcessosRevisao      = "processos_revisao"
	ContratosSemResp      = "contratos_sem_responsavel"
	OportunidadesParadas  = "oportunidades_sem_acompanhamento"
	ConversaoComercial    = "conversao_comercial"
	maxPrioridades        = 5
	maxTextoPrioridade    = 300
	limiarConversaoPontos = 10
)

// TiposBomDia é a ordem de gravidade das situações.
var TiposBomDia = []string{ValorEmAtraso, ProcessosRevisao, ContratosSemResp, OportunidadesParadas, ConversaoComercial}

// ErrTipoSituacao vira 404; ErrPrioridades vira 422.
var (
	ErrTipoSituacao = errors.New("painel: situação desconhecida")
	ErrPrioridades  = errors.New("painel: prioridades inválidas")
)

// SituacaoBomDia é o schema SituacaoBomDia do contrato; os números vêm só do SQL.
type SituacaoBomDia struct {
	Tipo          string `json:"tipo"`
	Quantidade    int    `json:"quantidade"`
	ValorCentavos *int64 `json:"valorCentavos,omitempty"`
	Variacao      *int   `json:"variacao,omitempty"`
}

// PrioridadeBomDia é o schema PrioridadeBomDia do contrato.
type PrioridadeBomDia struct {
	Ordem    int    `json:"ordem"`
	Texto    string `json:"texto"`
	Situacao string `json:"situacao,omitempty"`
}

// RegistroSituacao é o schema RegistroSituacaoBomDia do contrato.
type RegistroSituacao struct {
	ID     pgtype.UUID `json:"id"`
	Nome   string      `json:"nome"`
	Motivo string      `json:"motivo"`
	Link   string      `json:"link"`
}

// Contagem é o que as fontes devolvem: as cinco situações (mesmo as zeradas) e as fontes que não têm dado.
type Contagem struct {
	Situacoes []SituacaoBomDia
	SemDados  []string
}

// FontesBomDia conta as situações e lista os registros de cada uma, sempre no tenant dado (funil, financeiro, processo).
type FontesBomDia interface {
	Contar(ctx context.Context, tenant pgtype.UUID, agora time.Time) (Contagem, error)
	Registros(ctx context.Context, tenant pgtype.UUID, tipo string, agora time.Time) ([]RegistroSituacao, error)
}

// BomDiaGuardado é a linha de bom_dia (UNIQUE tenant_id, dia).
type BomDiaGuardado struct {
	Situacoes      []SituacaoBomDia
	FontesSemDados []string
	Texto          string
	Prioridades    []PrioridadeBomDia
	Aprovadas      bool
	GeradoEm       time.Time
}

// GuardaBomDia lê e grava bom_dia; Gravar é upsert que não toca aprovadas_por/aprovadas_em.
type GuardaBomDia interface {
	Ler(ctx context.Context, tenant pgtype.UUID, dia time.Time) (BomDiaGuardado, bool, error)
	Gravar(ctx context.Context, tenant pgtype.UUID, dia time.Time, g BomDiaGuardado) error
	Aprovar(ctx context.Context, tenant pgtype.UUID, dia time.Time, p []PrioridadeBomDia, por pgtype.UUID, em time.Time) error
}

// BomDiaDoCaco é o schema BomDia do contrato (BomDia é a linha da tabela).
type BomDiaDoCaco struct {
	Saudacao       string             `json:"saudacao"`
	Texto          string             `json:"texto"`
	Situacoes      []SituacaoBomDia   `json:"situacoes"`
	Prioridades    []PrioridadeBomDia `json:"prioridades"`
	Aprovadas      bool               `json:"aprovadas"`
	GeradoEm       time.Time          `json:"geradoEm"`
	FontesSemDados []string           `json:"fontesSemDados"`
}

// Caco gera o Bom dia do Caco (spec 093) com o modelo, o teto de gasto e a suspensão do tenant.
type Caco struct {
	Fontes   FontesBomDia
	Guarda   GuardaBomDia
	Nomes    Nomes
	Modelo   ia.Modelo
	TemChave func(ctx context.Context) bool
	Teto     func(ctx context.Context, quem sessao.Identidade) bool
	Suspenso func(ctx context.Context, tenant pgtype.UUID) (bool, error)
	Somar    func(ctx context.Context, quem sessao.Identidade, centavos float64)
}

// DiaSP é o dia civil de São Paulo, à meia-noite UTC (como o pgtype.Date espera).
func DiaSP(agora time.Time) time.Time {
	l := agora.In(fusoSP)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, time.UTC)
}

// Ver devolve o Bom dia de hoje; gera na primeira leitura se o job das 07:00 não gerou.
func (c *Caco) Ver(ctx context.Context, quem sessao.Identidade, agora time.Time) (BomDiaDoCaco, error) {
	g, ok, err := c.Guarda.Ler(ctx, quem.TenantID, DiaSP(agora))
	if err != nil {
		return BomDiaDoCaco{}, fmt.Errorf("ler bom dia: %w", err)
	}
	if !ok {
		if g, err = c.Gerar(ctx, quem.TenantID, agora); err != nil {
			return BomDiaDoCaco{}, err
		}
	}
	return c.montar(ctx, quem, agora, g), nil
}

// Refazer gera de novo; prioridades já aprovadas ficam.
func (c *Caco) Refazer(ctx context.Context, quem sessao.Identidade, agora time.Time) (BomDiaDoCaco, error) {
	g, err := c.Gerar(ctx, quem.TenantID, agora)
	if err != nil {
		return BomDiaDoCaco{}, err
	}
	return c.montar(ctx, quem, agora, g), nil
}

// Gerar conta, escreve o texto (se houver IA) e grava o Bom dia do dia; serve ao job e à rota.
func (c *Caco) Gerar(ctx context.Context, tenant pgtype.UUID, agora time.Time) (BomDiaGuardado, error) {
	dia := DiaSP(agora)
	n, err := c.Fontes.Contar(ctx, tenant, agora)
	if err != nil {
		return BomDiaGuardado{}, fmt.Errorf("contar situações do bom dia: %w", err)
	}
	g := BomDiaGuardado{Situacoes: visiveis(n.Situacoes), FontesSemDados: n.SemDados, GeradoEm: agora.UTC(),
		Prioridades: []PrioridadeBomDia{}}
	if g.FontesSemDados == nil {
		g.FontesSemDados = []string{}
	}
	if len(g.Situacoes) > 0 && c.comIA(ctx, tenant) {
		g.Texto, g.Prioridades = c.escrever(ctx, tenant, g.Situacoes)
	}
	antes, ok, err := c.Guarda.Ler(ctx, tenant, dia)
	if err != nil {
		return BomDiaGuardado{}, fmt.Errorf("ler bom dia: %w", err)
	}
	if ok && antes.Aprovadas {
		g.Prioridades, g.Aprovadas = antes.Prioridades, true
	}
	if err := c.Guarda.Gravar(ctx, tenant, dia, g); err != nil {
		return BomDiaGuardado{}, fmt.Errorf("gravar bom dia: %w", err)
	}
	return g, nil
}

// comIA: sem modelo, sem chave, teto estourado ou Caco suspenso, só os números.
func (c *Caco) comIA(ctx context.Context, tenant pgtype.UUID) bool {
	if c.Modelo == nil || !c.TemChave(ctx) || c.Teto(ctx, sessao.Identidade{TenantID: tenant}) {
		return false
	}
	susp, err := c.Suspenso(ctx, tenant)
	if err != nil {
		slog.WarnContext(ctx, "painel: suspensão do caco no bom dia", "tenant_id", tenant.String(), "erro", err)
		return false
	}
	return !susp
}

// Aprovar grava a lista do gestor como as prioridades do dia, com quem aprovou e quando.
func (c *Caco) Aprovar(ctx context.Context, quem sessao.Identidade, agora time.Time, p []PrioridadeBomDia) (BomDiaDoCaco, error) {
	if len(p) > maxPrioridades {
		return BomDiaDoCaco{}, ErrPrioridades
	}
	for i := range p {
		if p[i].Ordem < 1 || p[i].Ordem > maxPrioridades || p[i].Texto == "" || len([]rune(p[i].Texto)) > maxTextoPrioridade {
			return BomDiaDoCaco{}, ErrPrioridades
		}
	}
	slices.SortStableFunc(p, func(a, b PrioridadeBomDia) int { return a.Ordem - b.Ordem })
	for i := range p {
		p[i].Ordem = i + 1
	}
	if _, err := c.Ver(ctx, quem, agora); err != nil { // garante a linha do dia antes do UPDATE
		return BomDiaDoCaco{}, err
	}
	if err := c.Guarda.Aprovar(ctx, quem.TenantID, DiaSP(agora), p, quem.UsuarioID, agora.UTC()); err != nil {
		return BomDiaDoCaco{}, fmt.Errorf("aprovar prioridades: %w", err)
	}
	return c.Ver(ctx, quem, agora)
}

// Registros lista o que compõe o número de uma situação.
func (c *Caco) Registros(ctx context.Context, quem sessao.Identidade, tipo string, agora time.Time) ([]RegistroSituacao, error) {
	if !slices.Contains(TiposBomDia, tipo) {
		return nil, ErrTipoSituacao
	}
	r, err := c.Fontes.Registros(ctx, quem.TenantID, tipo, agora)
	if err != nil {
		return nil, fmt.Errorf("registros da situação %s: %w", tipo, err)
	}
	if r == nil {
		r = []RegistroSituacao{}
	}
	return r[:min(len(r), 100)], nil
}

// visiveis deixa só as situações que aparecem (> 0; conversão só com variação de 10 pontos ou mais), na ordem de gravidade.
func visiveis(s []SituacaoBomDia) []SituacaoBomDia {
	out := []SituacaoBomDia{}
	for _, tipo := range TiposBomDia {
		for _, x := range s {
			if x.Tipo != tipo {
				continue
			}
			if tipo == ConversaoComercial {
				if x.Variacao != nil && (*x.Variacao <= -limiarConversaoPontos || *x.Variacao >= limiarConversaoPontos) {
					out = append(out, x)
				}
			} else if x.Quantidade > 0 {
				out = append(out, x)
			}
		}
	}
	return out
}

func (c *Caco) montar(ctx context.Context, quem sessao.Identidade, agora time.Time, g BomDiaGuardado) BomDiaDoCaco {
	saud := cumprimento(agora)
	if nomes, err := c.Nomes(ctx, quem.TenantID, []pgtype.UUID{quem.UsuarioID}); err == nil {
		if p := primeiraPalavra(nomes[quem.UsuarioID]); p != nil {
			saud += ", " + *p
		}
	}
	return BomDiaDoCaco{Saudacao: saud, Texto: g.Texto, Situacoes: g.Situacoes, Prioridades: g.Prioridades,
		Aprovadas: g.Aprovadas, GeradoEm: g.GeradoEm, FontesSemDados: g.FontesSemDados}
}
