package chat

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Ouvido transcreve o áudio gravado na conversa com o agente (spec 063); o orquestrador cumpre, com o teto do mês.
type Ouvido interface {
	Ouvir(ctx context.Context, tenant pgtype.UUID, audio []byte) Escuta
}

// Escuta é o que o áudio virou: o texto entendido, ou a resposta fixa do agente e o motivo (vazio, indisponivel, teto).
type Escuta struct {
	Texto, Resposta, Motivo string
}

// EventoAudioNaoEntendido mede o áudio que não virou pergunta (spec 063, Valor e medição): só ids e o motivo.
var EventoAudioNaoEntendido = eventos.Declarar("agente_interno.audio_nao_entendido.v1")

// ouvirSeNovo transcreve só o áudio novo da conversa do agente e põe o texto entendido na mensagem;
// repetir o idCliente não chama o provedor (devolve Escuta vazia e a gravação devolve a mensagem já gravada).
func ouvirSeNovo(ctx context.Context, b Banco, ouvido Ouvido, pr *preparo, dados []byte) (Escuta, error) {
	_, err := db.New(b).MensagemDoIDCliente(ctx, db.MensagemDoIDClienteParams{TenantID: pr.p.TenantID,
		AutorID: pr.p.AutorID, IDCliente: pr.p.IDCliente})
	if err == nil {
		return Escuta{}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Escuta{}, fmt.Errorf("mensagem do idCliente: %w", err)
	}
	e := ouvido.Ouvir(ctx, pr.p.TenantID, dados)
	pr.p.Texto = e.Texto
	if utf8.RuneCountInString(e.Texto) > maxTexto { // shortcut: corta a fala acima de 4000 caracteres (CHECK da 0081)
		pr.p.Texto = string([]rune(e.Texto)[:maxTexto])
	}
	return e, nil
}

// depoisDoAudio, na transação da mensagem: o texto entendido vira a pergunta ao agente; senão o agente responde
// com o texto fixo e nada vai ao modelo.
func depoisDoAudio(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, conversa, mensagem pgtype.UUID, e Escuta) error {
	if e.Resposta == "" {
		return perguntarAoAgente(ctx, tx, quem, conversa, mensagem, entradaVoz)
	}
	if _, err := ResponderComoAgente(ctx, tx, quem.TenantID, conversa, e.Resposta, pgtype.UUID{}); err != nil {
		return err
	}
	err := eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoAudioNaoEntendido, Chave: mensagem.String(),
		Dados: eventos.Dados{"conversaId": conversa.String(), "mensagemId": mensagem.String(),
			"usuarioId": quem.UsuarioID.String(), "motivo": e.Motivo}})
	return embrulhar("publicar áudio não entendido", err)
}
