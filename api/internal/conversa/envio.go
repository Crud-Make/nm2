package conversa

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

// Envio é o que a conversa pede ao canal para mandar ao cliente.
type Envio struct {
	Para    string // wa_id ou IGSID como a Meta mandou: nunca reformatado (spec 005, cenário 14)
	Texto   string
	Arquivo *Arquivo
	// Template não nil: o canal manda o template aprovado em vez de texto (spec 009).
	Template *EnvioTemplate
	// CanalWhatsappID é o número da conversa; zero é o número padrão do escritório (spec 012, item 13).
	CanalWhatsappID pgtype.UUID
}

// Arquivo é a mídia já validada e convertida para o canal.
type Arquivo struct {
	Dados       []byte
	Mime        string
	Tipo        string // imagem, video, audio ou documento
	NomeArquivo string
	Legenda     string
	Voz         bool
	URL         string // Instagram: o arquivo vai por URL pública de curta validade
}

// Enviador é a fronteira com a Meta, um por canal; devolve o id que a Meta deu à mensagem.
type Enviador interface {
	Enviar(ctx context.Context, tenantID pgtype.UUID, e Envio) (string, error)
}
