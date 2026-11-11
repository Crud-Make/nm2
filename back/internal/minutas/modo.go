package minutas

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// Modos do pedido (spec 056, item 6), como no contrato; vazio no corpo vira minuta.
const (
	ModoMinuta  = "minuta"
	ModoChat    = "chat"
	ModoAnalise = "analise"
)

// ErrSemDocumento é a rota de versão chamada numa minuta do modo chat, que não tem documento: vira 409.
var ErrSemDocumento = errors.New("minutas: conversa não tem documento")

// modoComPadroes aplica as regras de cada modo às opções: o chat é sempre Rápido (item 7) e começa Curto (item 8).
func modoComPadroes(modo string, o opcoes) (string, opcoes) {
	if modo == "" {
		modo = ModoMinuta
	}
	if modo == ModoChat {
		o.esforco = EsforcoRapido
		if o.tamanho == "" {
			o.tamanho = TamanhoCurto
		}
	}
	return modo, o.comPadroes()
}

// modoValido confere o modo e o que só o modo minuta aceita: Planejada e origem; o chat não leva perfil e exige a
// primeira mensagem.
func modoValido(p Pedido, modo string, o opcoes) bool {
	if !slices.Contains([]string{ModoMinuta, ModoChat, ModoAnalise}, modo) {
		return false
	}
	if modo != ModoMinuta && (o.planejamento == PlanejamentoPlanejada || p.OrigemID.Valid) {
		return false
	}
	if modo == ModoChat && p.PerfilID.Valid {
		return false
	}
	return modo != ModoChat || strings.TrimSpace(p.Instrucao) != ""
}

// acharDocumento é o acharPara das rotas que leem ou mudam versão: a conversa do chat não tem documento.
func (m *Modulo) acharDocumento(ctx context.Context, q Quem, id pgtype.UUID) (db.Minuta, error) {
	l, err := m.acharPara(ctx, q, id)
	if err == nil && l.Modo == ModoChat {
		return db.Minuta{}, ErrSemDocumento
	}
	return l, err
}
