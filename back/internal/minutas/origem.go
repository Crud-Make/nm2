package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// ErrOrigemInvalida é a origem de outro contato, que não é chat nem análise, ou descartada: vira 422.
var ErrOrigemInvalida = errors.New("minutas: origem inválida")

// conferirOrigem barra a origem que o pedido não pode usar (spec 056, item 6): invisível a quem pede é 404, como a
// de outro tenant; de outro contato, de outro modo ou descartada é 422. A minuta que sai de origem sigilosa nasce
// sigilosa: herda quem a vê e a tarja larga (item 15).
func (m *Modulo) conferirOrigem(ctx context.Context, p *Pedido) error {
	if !p.OrigemID.Valid {
		return nil
	}
	o, err := m.acharPara(ctx, Quem{TenantID: p.TenantID, UsuarioID: p.CriadaPor, Admin: p.Admin}, p.OrigemID)
	if err != nil {
		return err
	}
	if o.ContatoID != p.ContatoID || (o.Modo != ModoChat && o.Modo != ModoAnalise) || o.Estado == EstadoDescartada {
		return ErrOrigemInvalida
	}
	p.Sigilosa = p.Sigilosa || o.Sigilosa
	return nil
}

// textoOrigem é a seção "Conversa anterior" (pares respondidos) ou "Análise anterior" (versão atual), ainda com os
// dados reais: entra no caso e passa pela mesma tarja. Origem apagada (origem_id nulo) ou sem texto volta vazia.
func (m *Modulo) textoOrigem(ctx context.Context, mi db.Minuta) (string, error) {
	if !mi.OrigemID.Valid {
		return "", nil
	}
	o, err := db.New(m.pool).AcharMinuta(ctx, db.AcharMinutaParams{TenantID: mi.TenantID, ID: mi.OrigemID})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("achar origem: %w", err)
	}
	var b strings.Builder
	switch o.Modo {
	case ModoChat:
		err = m.escreverConversaAnterior(ctx, &b, o)
	case ModoAnalise:
		err = m.escreverAnaliseAnterior(ctx, &b, o)
	}
	return b.String(), err
}

func (m *Modulo) escreverConversaAnterior(ctx context.Context, b *strings.Builder, o db.Minuta) error {
	msgs, err := m.mensagensDa(ctx, o)
	if err != nil {
		return err
	}
	var t strings.Builder
	for _, p := range paresRespondidos(msgs) {
		fmt.Fprintf(&t, "Advogado: %s\nIA: %s\n\n", p.pergunta, p.resposta)
	}
	secao(b, "Conversa anterior com a IA sobre este caso", t.String())
	return nil
}

func (m *Modulo) escreverAnaliseAnterior(ctx context.Context, b *strings.Builder, o db.Minuta) error {
	if o.VersaoAtual < 1 {
		return nil
	}
	v, err := db.New(m.pool).AcharVersao(ctx, db.AcharVersaoParams{TenantID: o.TenantID, MinutaID: o.ID, Numero: o.VersaoAtual})
	if err != nil {
		return fmt.Errorf("achar versão da análise: %w", err)
	}
	var doc No
	if err := json.Unmarshal(v.Conteudo, &doc); err != nil {
		return fmt.Errorf("ler análise: %w", err)
	}
	var t strings.Builder
	textoDoNo(&t, doc)
	secao(b, "Análise anterior deste caso", t.String())
	return nil
}
