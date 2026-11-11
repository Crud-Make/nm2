package funil

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// prazoParecer é o timeout da chamada ao modelo (cenário 29).
const prazoParecer = 60 * time.Second

// Estados do schema ParecerContato.
const (
	EstadoPronto      = "pronto"
	EstadoSemConversa = "sem_conversa"
	EstadoSemParecer  = "sem_parecer"
)

// Teto é o gasto de IA do mês do escritório (spec 023), que mora no módulo agente.
type Teto struct {
	Estourado func(ctx context.Context, tenant pgtype.UUID) bool
	Somar     func(ctx context.Context, tenant pgtype.UUID, centavos float64)
}

// Cadastro devolve o cadastro do agente de Atendimento do escritório (spec 029); vazio = sem cadastro.
type Cadastro func(ctx context.Context, tenant pgtype.UUID) (string, error)

// Parecerista gera o parecer do contato (spec 036-C) com o provedor da plataforma (025) e o teto (023).
type Parecerista struct {
	banco    Banco
	modelo   ia.Modelo
	teto     Teto
	cadastro Cadastro
}

// NovoParecerista monta o caso de uso; o modelo usa a chave da Central de chaves.
func NovoParecerista(b Banco, modelo ia.Modelo, teto Teto, cadastro Cadastro) *Parecerista {
	return &Parecerista{banco: b, modelo: modelo, teto: teto, cadastro: cadastro}
}

// ResultadoParecer é o schema ParecerContato.
type ResultadoParecer struct {
	Estado     string        `json:"estado"`
	Motivo     string        `json:"motivo,omitempty"`
	ConversaID string        `json:"conversaId,omitempty"`
	Parecer    *ParecerSaida `json:"parecer,omitempty"`
}

// Parecer devolve o guardado para a última mensagem ou gera um novo (itens 21 a 29); falha do modelo não é erro.
func (p *Parecerista) Parecer(ctx context.Context, tenant, contato pgtype.UUID) (ResultadoParecer, error) {
	q := db.New(p.banco)
	alvo, err := q.AlvoDoParecer(ctx, db.AlvoDoParecerParams{TenantID: tenant, ID: contato})
	if errors.Is(err, pgx.ErrNoRows) {
		return ResultadoParecer{}, ErrContatoNaoEncontrado
	}
	if err != nil {
		return ResultadoParecer{}, fmt.Errorf("alvo do parecer: %w", err)
	}
	res := ResultadoParecer{Estado: EstadoSemConversa}
	if alvo.ConversaID.Valid {
		res.ConversaID = alvo.ConversaID.String()
	}
	if !alvo.UltimaMensagemID.Valid {
		return res, nil
	}
	etapas, err := Etapas(ctx, p.banco, tenant)
	if err != nil {
		return ResultadoParecer{}, err
	}
	bruto, err := q.ParecerGuardado(ctx, db.ParecerGuardadoParams{TenantID: tenant, ContatoID: contato, AteMensagemID: alvo.UltimaMensagemID})
	switch {
	case err == nil:
		var c conteudoParecer
		if json.Unmarshal(bruto, &c) == nil {
			res.Estado, res.Parecer = EstadoPronto, c.saida(etapas)
			return res, nil
		}
	case !errors.Is(err, pgx.ErrNoRows):
		return ResultadoParecer{}, fmt.Errorf("parecer guardado: %w", err)
	}
	c, motivo, err := p.gerar(ctx, tenant, alvo, etapas)
	if err != nil || motivo != "" {
		res.Estado, res.Motivo = EstadoSemParecer, motivo
		return res, err
	}
	res.Estado, res.Parecer = EstadoPronto, c.saida(etapas)
	return res, nil
}

// gerar lê a conversa, confere o teto, chama o modelo fora de transação e guarda (decisão 003, cenário 37).
func (p *Parecerista) gerar(ctx context.Context, tenant pgtype.UUID, alvo db.AlvoDoParecerRow, etapas []Etapa) (conteudoParecer, string, error) {
	q := db.New(p.banco)
	msgs, err := q.UltimasMensagens(ctx, db.UltimasMensagensParams{TenantID: tenant, ContatoID: alvo.ID})
	if err != nil {
		return conteudoParecer{}, "", fmt.Errorf("mensagens do parecer: %w", err)
	}
	fatos, err := q.FatosDoContato(ctx, db.FatosDoContatoParams{TenantID: tenant, ContatoID: alvo.ID})
	if err != nil {
		return conteudoParecer{}, "", fmt.Errorf("fatos do parecer: %w", err)
	}
	cadastro, err := p.cadastro(ctx, tenant)
	if err != nil {
		return conteudoParecer{}, "", fmt.Errorf("cadastro do parecer: %w", err)
	}
	if p.teto.Estourado(ctx, tenant) {
		return conteudoParecer{}, motivoParecerTeto, nil
	}
	c, uso, motivo := p.chamar(ctx, tenant, pedidoParecer(msgs, fatos, cadastro, etapas))
	if motivo != "" {
		return conteudoParecer{}, motivo, nil
	}
	p.guardar(ctx, tenant, alvo, c, uso)
	return c, "", nil
}

// chamar pede o parecer e soma o gasto, inclusive da chamada que falhou (item 28).
func (p *Parecerista) chamar(ctx context.Context, tenant pgtype.UUID, pedido ia.Pedido) (conteudoParecer, ia.Uso, string) {
	ctxIA, cancelar := context.WithTimeout(ctx, prazoParecer)
	defer cancelar()
	r, err := p.modelo.Conversar(ctxIA, pedido)
	p.teto.Somar(ctx, tenant, r.Uso.CustoCentavos)
	slog.InfoContext(ctx, "parecer_gerado", "tenant_id", tenant.String(), "tokens_entrada", r.Uso.Entrada,
		"tokens_saida", r.Uso.Saida, "ok", err == nil)
	switch {
	case errors.Is(err, ia.ErrChaveRecusada):
		return conteudoParecer{}, r.Uso, motivoParecerSemChave
	case errors.Is(err, ia.ErrIndisponivel), errors.Is(err, context.DeadlineExceeded):
		return conteudoParecer{}, r.Uso, motivoParecerForaDoAr
	case err != nil:
		slog.WarnContext(ctx, "funil: parecer recusado", "tenant_id", tenant.String(), "erro", err)
		return conteudoParecer{}, r.Uso, motivoParecerFormato
	}
	c, ok := lerParecer(r.Texto)
	if !ok {
		return conteudoParecer{}, r.Uso, motivoParecerFormato
	}
	return c, r.Uso, ""
}

// guardar grava o parecer; se falhar, a tela recebe o parecer e a próxima abertura lê de novo (cenário 37).
func (p *Parecerista) guardar(ctx context.Context, tenant pgtype.UUID, alvo db.AlvoDoParecerRow, c conteudoParecer, uso ia.Uso) {
	bruto, err := json.Marshal(c)
	if err == nil {
		err = db.New(p.banco).GuardarParecer(ctx, db.GuardarParecerParams{
			TenantID: tenant, ContatoID: alvo.ID, AteMensagemID: alvo.UltimaMensagemID, Conteudo: bruto,
			Modelo: uso.Modelo, TokensEntrada: tokens(uso.Entrada), TokensSaida: tokens(uso.Saida),
		})
	}
	if err != nil {
		slog.WarnContext(ctx, "funil: guardar parecer", "tenant_id", tenant.String(), "erro", err)
	}
}

// tokens cabe a contagem no integer da coluna.
func tokens(n int) int32 {
	if n < 0 || n > math.MaxInt32 {
		return math.MaxInt32
	}
	return int32(n)
}
