// Package midia guarda, converte e serve os arquivos das mensagens (decisão 008).
package midia

import "github.com/jackc/pgx/v5/pgtype"

// MaximoUpload é o maior arquivo aceito em qualquer canal: o documento do WhatsApp (100 MB).
const MaximoUpload = 100 << 20

// Tipos da mídia; quem envia traduz para o type da Meta.
const (
	TipoDocumento = "documento"
	TipoImagem    = "imagem"
	TipoVideo     = "video"
	TipoAudio     = "audio"
)

// Canais que a mídia conhece; os mesmos nomes da coluna canal das mensagens.
const (
	CanalWhatsApp  = "whatsapp"
	CanalInstagram = "instagram"
	CanalEvolution = "evolution" // WhatsApp por QR code (spec 068)
)

// Estados da linha em midias: a recebida nasce baixando e vira disponível ou indisponível.
const (
	estadoBaixando     = "baixando"
	estadoDisponivel   = "disponivel"
	estadoIndisponivel = "indisponivel"
)

// Pronta é o arquivo já validado (e convertido, se voz) para enviar à Meta e guardar; quem pediu fecha o Arquivo.
type Pronta struct {
	Arquivo     *Parcial
	Mime        string
	NomeArquivo string
	Tipo        string
}

// Info é o que a tela precisa saber da mídia de uma mensagem.
type Info struct {
	Disponivel  bool
	Mime        string
	NomeArquivo string
	Legenda     string
	Tamanho     int64
	Voz         bool
}

// Recebida é a mídia que chegou pelo webhook e ainda precisa ser baixada da Meta.
type Recebida struct {
	TenantID    pgtype.UUID
	MensagemID  pgtype.UUID
	Canal       string
	Origem      string // WhatsApp: o media id; Instagram: a payload.url
	Mime        string
	NomeArquivo string
	Legenda     string
	Voz         bool
}

// RecusadaError é o arquivo que o canal não aceita; Motivo vai para o detail do 422.
type RecusadaError struct {
	Motivo string
}

func (e *RecusadaError) Error() string { return "midia recusada: " + e.Motivo }
