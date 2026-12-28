package conversa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// mensagensNoContexto é quantas mensagens o turno lê (spec 018, cenário 7).
const mensagensNoContexto = 20

// Contexto é o que o turno do agente lê da conversa antes de chamar o modelo.
type Contexto struct {
	Atendimento     string // ia, aguardando_humano ou humano
	Canal           string
	ContatoID       pgtype.UUID
	ContatoNome     string
	ContatoWhatsapp string // o número do contato no WhatsApp; vazio no Instagram
	Bloqueado       bool   // pediu para não receber mensagens (spec 008)
	CanalCaiu       bool   // o canal da conversa está desconectado ou sumiu (spec 018, cenário 3)
	CelularEmUso    bool   // a equipe escreveu a este cliente pelo celular do QR code nas últimas 24 h (spec 068)
	JanelaAberta    bool
	Resumo          string
	Compromissos    []string // nunca nil
	Mensagens       []MensagemDoContexto
	Notas           []string
	UltimaEntradaID pgtype.UUID
	UltimaEntradaEm time.Time   // zero: o cliente nunca escreveu
	CanalWhatsappID pgtype.UUID // número da conversa; nulo no Instagram (o roteador filtra por ele, spec 029)
	AgenteID        pgtype.UUID // agente criado que atende a conversa; zero = Atendimento geral (spec 029)
	// O "digitando" da Meta precisa do wamid da última entrada.
	ultimaEntradaIDExterno string
}

// MensagemDoContexto é uma mensagem já em texto: a mídia vira o nome dela entre colchetes ("[áudio]").
type MensagemDoContexto struct {
	Direcao    string // entrada ou saida
	Tipo       string // o type da Meta: text, audio, image...
	Autor      string // cliente, ia ou humano; vazio na enviada fora do sistema
	Texto      string
	EnviadaEm  time.Time
	Respondida bool // entrada que a equipe ou um turno da IA já respondeu (spec 018, cenário 5)
}

// ContextoDoAgente lê a conversa, as últimas 20 mensagens (mais antiga primeiro) e as notas; de outro tenant dá ErrNaoEncontrada.
func ContextoDoAgente(ctx context.Context, b Banco, tenant, conversa pgtype.UUID) (Contexto, error) {
	q := db.New(b)
	l, err := q.ContextoDoAgente(ctx, db.ContextoDoAgenteParams{TenantID: tenant, ID: conversa})
	if errors.Is(err, pgx.ErrNoRows) {
		return Contexto{}, ErrNaoEncontrada
	}
	if err != nil {
		return Contexto{}, fmt.Errorf("contexto do agente: %w", err)
	}
	c, err := contextoDe(l)
	if err != nil {
		return Contexto{}, err
	}
	if c.Mensagens, err = mensagensDoContexto(ctx, q, tenant, conversa, l.CelularEm); err != nil {
		return Contexto{}, err
	}
	notas, err := ListarNotas(ctx, b, tenant, conversa)
	if err != nil {
		return Contexto{}, err
	}
	for _, n := range notas {
		c.Notas = append(c.Notas, n.Texto)
	}
	return c, nil
}

func contextoDe(l db.ContextoDoAgenteRow) (Contexto, error) {
	compromissos, err := lerCompromissos(l.Compromissos)
	if err != nil {
		return Contexto{}, err
	}
	return Contexto{
		Atendimento: l.Atendimento, Canal: l.Canal, ContatoID: l.ContatoID, ContatoNome: l.ContatoNome,
		ContatoWhatsapp: whatsappDoContato(l.Canal, l.ContatoIDExterno), Bloqueado: l.Bloqueado, CanalCaiu: l.CanalCaiu, CelularEmUso: l.CelularEmUso,
		JanelaAberta: l.Canal == "evolution" || l.JanelaAbertaAte.Valid && l.JanelaAbertaAte.Time.After(time.Now()), // o QR code não tem janela (decisão 031)
		Resumo:       l.Resumo, Compromissos: compromissos,
		UltimaEntradaID: l.UltimaEntradaID, UltimaEntradaEm: l.UltimaEntradaEm.Time,
		ultimaEntradaIDExterno: l.UltimaEntradaIDExterno.String, CanalWhatsappID: l.CanalWhatsappID, AgenteID: l.AgenteID,
	}, nil
}

// whatsappDoContato: no WhatsApp o id externo do contato é o número dele; no Instagram não há número.
func whatsappDoContato(canal, idExterno string) string {
	if canal == "instagram" {
		return ""
	}
	return idExterno
}

func mensagensDoContexto(ctx context.Context, q *db.Queries, tenant, conversa pgtype.UUID, celularEm pgtype.Timestamptz) ([]MensagemDoContexto, error) {
	linhas, err := q.UltimasMensagens(ctx, db.UltimasMensagensParams{TenantID: tenant, ConversaID: conversa, CelularEm: celularEm, Limite: mensagensNoContexto})
	if err != nil {
		return nil, fmt.Errorf("últimas mensagens: %w", err)
	}
	ms := make([]MensagemDoContexto, 0, len(linhas))
	for _, l := range linhas {
		ms = append(ms, MensagemDoContexto{Direcao: l.Direcao, Tipo: l.Tipo, Autor: l.Autor.String, Texto: textoDoContexto(l.Tipo, l.Conteudo), EnviadaEm: l.EnviadaEm.Time, Respondida: l.Respondida})
	}
	slices.Reverse(ms) // a query traz a mais nova primeiro; o modelo lê na ordem da conversa
	return ms, nil
}

// textoDoContexto: texto como veio; o resto pelo nome que a caixa usa, em minúsculas ("[áudio]", "[foto]").
func textoDoContexto(tipo string, conteudo []byte) string {
	if tipo == "text" {
		return textoDe(conteudo)
	}
	return "[" + strings.ToLower(Previa(tipo, "")) + "]"
}

// lerCompromissos: o jsonb é sempre uma lista de textos; o contrato pede [] e nunca null.
func lerCompromissos(bruto []byte) ([]string, error) {
	compromissos := []string{}
	if len(bruto) == 0 {
		return compromissos, nil
	}
	if err := json.Unmarshal(bruto, &compromissos); err != nil {
		return nil, fmt.Errorf("ler compromissos: %w", err)
	}
	return semNil(compromissos), nil
}
