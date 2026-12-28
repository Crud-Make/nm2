package chat

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/transcricao"
)

// Ouvido transcreve o áudio gravado na conversa com o agente (spec 063); o orquestrador cumpre, com o teto do mês.
type Ouvido interface {
	Ouvir(ctx context.Context, tenant pgtype.UUID, audio []byte) Escuta
}

// Escuta é o que o áudio virou: o texto entendido, ou a resposta fixa do agente e o motivo (vazio, indisponivel, teto).
type Escuta struct {
	Texto, Resposta, Motivo string
	Cartao                  Cartao // proposta do Caco ao guardar o anexo (spec 092); nil sem cartão
}

// Cartao grava, na transação da mensagem, o cartão que o agente propôs e devolve o id que a resposta leva.
type Cartao func(ctx context.Context, tx pgx.Tx, conversa, mensagem pgtype.UUID) (pgtype.UUID, error)

// Memoria guarda na base de conhecimento o documento anexado na conversa com o agente e devolve o que o agente
// responde; é opcional: quem cumpre o Ouvido pode cumprir também (o main junta os dois).
type Memoria interface {
	Guardar(ctx context.Context, quem sessao.Identidade, pasta pgtype.UUID, nome string, arquivo *midia.Parcial) (string, Cartao)
}

// motivoDocumento marca a Escuta do documento guardado: o agente responde o texto fixo e não há evento de áudio.
const motivoDocumento = "documento"

// EventoAudioNaoEntendido mede o áudio que não virou pergunta (spec 063, Valor e medição): só ids e o motivo.
var EventoAudioNaoEntendido = eventos.Declarar("agente_interno.audio_nao_entendido.v1")

// ouvirSeNovo transcreve só o áudio novo da conversa do agente e põe o texto entendido na mensagem;
// repetir o idCliente não chama o provedor (devolve Escuta vazia e a gravação devolve a mensagem já gravada).
// O anexo que não é gravação (PDF, texto, foto) vai para a memória do escritório, se o ouvido também for Memoria.
func ouvirSeNovo(ctx context.Context, b Banco, ouvido Ouvido, quem sessao.Identidade, pr *preparo, a anexoPronto) (Escuta, error) {
	_, err := db.New(b).MensagemDoIDCliente(ctx, db.MensagemDoIDClienteParams{TenantID: pr.p.TenantID,
		AutorID: pr.p.AutorID, IDCliente: pr.p.IDCliente})
	if err == nil {
		return Escuta{}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Escuta{}, fmt.Errorf("mensagem do idCliente: %w", err)
	}
	if m, ok := ouvido.(Memoria); ok && a.tipo == "arquivo" {
		r, c := m.Guardar(ctx, quem, pr.pasta, a.nome, a.arquivo)
		return Escuta{Resposta: r, Motivo: motivoDocumento, Cartao: c}, nil
	}
	audio, err := a.arquivo.Ler(transcricao.AudioMaximo) // 10 min convertidos dão uns 5 MB: acima disso a duração informada não é a real
	if errors.Is(err, midia.ErrArquivoGrande) {
		return Escuta{}, &ErrRegra{"Áudio vai até 10 minutos"}
	}
	if err != nil {
		return Escuta{}, fmt.Errorf("ler áudio: %w", err)
	}
	e := ouvido.Ouvir(ctx, pr.p.TenantID, audio)
	pr.p.Texto = e.Texto
	if utf8.RuneCountInString(e.Texto) > maxTextoAgente { // shortcut: corta a fala acima de 100000 caracteres (CHECK da 0201)
		pr.p.Texto = string([]rune(e.Texto)[:maxTextoAgente])
	}
	return e, nil
}

// depoisDoAudio, na transação da mensagem: o texto entendido vira a pergunta ao agente; senão o agente responde
// com o texto fixo e nada vai ao modelo.
func depoisDoAudio(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, conversa, mensagem, pasta pgtype.UUID, e Escuta) error {
	if e.Resposta == "" {
		return perguntarAoAgente(ctx, tx, quem, conversa, mensagem, entradaVoz, pasta)
	}
	var proposta pgtype.UUID
	if e.Cartao != nil {
		id, err := e.Cartao(ctx, tx, conversa, mensagem)
		if err != nil {
			return embrulhar("gravar cartão do anexo", err)
		}
		proposta = id
	}
	if _, err := ResponderComoAgente(ctx, tx, quem.TenantID, conversa, e.Resposta, proposta); err != nil || e.Motivo == motivoDocumento {
		return err
	}
	err := eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoAudioNaoEntendido, Chave: mensagem.String(),
		Dados: eventos.Dados{"conversaId": conversa.String(), "mensagemId": mensagem.String(),
			"usuarioId": quem.UsuarioID.String(), "motivo": e.Motivo}})
	return embrulhar("publicar áudio não entendido", err)
}
