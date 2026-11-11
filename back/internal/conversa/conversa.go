// Package conversa guarda as conversas e as mensagens de cada escritório.
package conversa

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

const janelaDeAtendimento = 24 * time.Hour

// Mensagem é o que um canal entrega à conversa, de entrada ou de saída.
type Mensagem struct {
	TenantID  pgtype.UUID
	ContatoID pgtype.UUID
	Canal     string
	IDExterno string
	Tipo      string
	Previa    string
	Conteudo  []byte
	EnviadaEm time.Time
	// CanalWhatsappID é o número do escritório que recebeu; nulo no Instagram (spec 012, item 13).
	CanalWhatsappID pgtype.UUID
}

// Recebida é o resultado de gravar uma entrada; Nova é false (e os ids vazios) quando o id externo já existia.
type Recebida struct {
	ConversaID pgtype.UUID
	MensagemID pgtype.UUID
	Nova       bool
}

// RegistrarRecebida é idempotente pelo id externo: reentrega e corrida não duplicam nem contam duas vezes.
func RegistrarRecebida(ctx context.Context, tx pgx.Tx, m Mensagem) (Recebida, error) {
	q := db.New(tx)
	conversaID, mensagemID, err := inserir(ctx, q, m, "entrada", "recebida")
	if err != nil || !mensagemID.Valid {
		return Recebida{}, err
	}
	em := pgtype.Timestamptz{Time: m.EnviadaEm, Valid: true}
	err = q.AtualizarPorRecebida(ctx, db.AtualizarPorRecebidaParams{
		EnviadaEm: em, Previa: m.Previa, TenantID: m.TenantID, ID: conversaID,
		JanelaAbertaAte: pgtype.Timestamptz{Time: m.EnviadaEm.Add(janelaDeAtendimento), Valid: true},
	})
	if err != nil {
		return Recebida{}, fmt.Errorf("atualizar conversa: %w", err)
	}
	if err := emitirRecebida(ctx, tx, m, conversaID, mensagemID); err != nil {
		return Recebida{}, err
	}
	r := Recebida{ConversaID: conversaID, MensagemID: mensagemID, Nova: true}
	return r, avisar(ctx, q, m.ref(), AvisoMensagemNova)
}

// AtendimentoDe diz quem cuida da conversa (ia, aguardando_humano ou humano); de outro tenant dá ErrNaoEncontrada.
func AtendimentoDe(ctx context.Context, b Banco, tenantID, conversaID pgtype.UUID) (string, error) {
	atendimento, err := db.New(b).AtendimentoDaConversa(ctx, db.AtendimentoDaConversaParams{TenantID: tenantID, ID: conversaID})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNaoEncontrada
	}
	if err != nil {
		return "", fmt.Errorf("atendimento da conversa: %w", err)
	}
	return atendimento, nil
}

// inserir garante a conversa e grava a mensagem; o id da mensagem vem vazio quando o id externo já existia.
func inserir(ctx context.Context, q *db.Queries, m Mensagem, direcao, status string) (conversaID, mensagemID pgtype.UUID, err error) {
	em := pgtype.Timestamptz{Time: m.EnviadaEm, Valid: true}
	conversaID, err = q.GarantirConversa(ctx, db.GarantirConversaParams{
		TenantID: m.TenantID, ContatoID: m.ContatoID, Canal: m.Canal, UltimaMensagemEm: em,
		CanalWhatsappID: m.CanalWhatsappID,
	})
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, fmt.Errorf("garantir conversa: %w", err)
	}
	mensagemID, err = q.InserirMensagem(ctx, db.InserirMensagemParams{
		TenantID: m.TenantID, ConversaID: conversaID, Canal: m.Canal, IDExterno: m.IDExterno,
		Direcao: direcao, Tipo: m.Tipo, Conteudo: m.Conteudo, Status: status, EnviadaEm: em,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return conversaID, pgtype.UUID{}, nil
	}
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, fmt.Errorf("inserir mensagem: %w", err)
	}
	return conversaID, mensagemID, nil
}

func (m Mensagem) ref() Ref {
	return Ref{TenantID: m.TenantID, Canal: m.Canal, IDExterno: m.IDExterno}
}

// rotulos nomeia na lista de conversas o que não é texto, com a palavra que o escritório usa.
var rotulos = map[string]string{
	"image": "Foto", "video": "Vídeo", "audio": "Áudio", "document": "Documento", "file": "Documento",
	"sticker": "Figurinha", "location": "Localização", "contacts": "Contato",
}

// Previa é o texto da lista de conversas: o começo da mensagem, ou o nome do tipo (com a legenda, se houver).
func Previa(tipo, texto string) string {
	if tipo != "text" {
		rotulo, ok := rotulos[tipo]
		if !ok {
			rotulo = "Mensagem"
		}
		if texto == "" {
			return rotulo
		}
		return rotulo + ": " + recortar(texto, 80)
	}
	return recortar(texto, 100)
}

func recortar(texto string, tamanho int) string {
	if utf8.RuneCountInString(texto) <= tamanho {
		return texto
	}
	return string([]rune(texto)[:tamanho]) + "…"
}
