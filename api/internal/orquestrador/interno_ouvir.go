package orquestrador

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/plataforma/transcricao"
)

// prazoOuvir é o teto da transcrição feita durante o envio do áudio (spec 063); sem repetição automática.
const prazoOuvir = 60 * time.Second

// Textos fixos do áudio que não virou pergunta (spec 063, Falhas); nenhum chama modelo.
const (
	textoNaoEntendi = "Não entendi o áudio. Fale de novo ou digite."
	textoNaoOuvi    = "Não consegui ouvir o áudio agora. Tente de novo em instantes ou digite."
)

// Motivos do agente_interno.audio_nao_entendido.v1.
const (
	motivoVazio        = "vazio"
	motivoIndisponivel = "indisponivel"
	motivoTeto         = "teto"
)

// Transcritor é o provedor de transcrição da plataforma (decisão 018).
type Transcritor interface {
	Transcrever(ctx context.Context, nome string, audio []byte) (transcricao.Resultado, error)
}

// Ouvido transcreve o áudio da conversa com o agente dentro do teto do mês (spec 023); cumpre chat.Ouvido.
type Ouvido struct {
	teto        Teto
	transcritor Transcritor
}

// NovoOuvido recebe do main o teto e o transcritor.
func NovoOuvido(teto Teto, t Transcritor) *Ouvido { return &Ouvido{teto: teto, transcritor: t} }

// Ouvir não transcreve com o teto estourado; soma o custo e nunca registra o áudio nem o texto.
func (o *Ouvido) Ouvir(ctx context.Context, tenant pgtype.UUID, audio []byte) chat.Escuta {
	if o.teto.Estourado(ctx, tenant) {
		return chat.Escuta{Resposta: textoSemLimite, Motivo: motivoTeto}
	}
	prazo, cancelar := context.WithTimeout(ctx, prazoOuvir)
	defer cancelar()
	r, err := o.transcritor.Transcrever(prazo, "audio.m4a", audio)
	o.teto.Somar(ctx, tenant, r.CustoCentavos)
	if err != nil {
		slog.WarnContext(ctx, "agente_interno.nao_ouviu", "tenant_id", tenant.String(), "erro", err)
		return chat.Escuta{Resposta: textoNaoOuvi, Motivo: motivoIndisponivel}
	}
	texto := strings.TrimSpace(r.Texto)
	if texto == "" {
		return chat.Escuta{Resposta: textoNaoEntendi, Motivo: motivoVazio}
	}
	return chat.Escuta{Texto: texto}
}
