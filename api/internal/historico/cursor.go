package historico

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
)

// cursorDados vai cifrado (AEAD) no cursor: adulterado não decifra, sem chave nova (arquivo de interfaces da 094).
type cursorDados struct {
	Fotografia string  `json:"f"`
	Base       string  `json:"b"`
	Consulta   string  `json:"q"`
	Ordenar    string  `json:"o"`
	Ultima     posicao `json:"u"`
	Escopo     string  `json:"e"`
	Versao     int64   `json:"v"`
}

func associadoCursor(tenant pgtype.UUID) []byte {
	return []byte("historico-cursor|" + tenant.String())
}

// cifrarCursor prende o cursor ao tenant pelo dado associado.
func cifrarCursor(c *cifra.Cifra, tenant pgtype.UUID, d cursorDados) (string, error) {
	claro, err := json.Marshal(d)
	if err != nil {
		return "", fmt.Errorf("montar cursor: %w", err)
	}
	cifrado, err := c.Cifrar(claro, associadoCursor(tenant))
	if err != nil {
		return "", fmt.Errorf("cifrar cursor: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(cifrado), nil
}

// lerCursor confere o cursor contra o pedido de agora: adulterado, de outro tenant, outra fotografia ou outra
// consulta é ErrCursorInvalido; escopo ou versão das permissões diferentes é ErrPermissoesMudaram.
func lerCursor(c *cifra.Cifra, tenant pgtype.UUID, texto string, agora cursorDados) (posicao, error) {
	cifrado, err := base64.RawURLEncoding.DecodeString(texto)
	if err != nil {
		return posicao{}, ErrCursorInvalido
	}
	claro, err := c.Decifrar(cifrado, associadoCursor(tenant))
	if err != nil {
		return posicao{}, ErrCursorInvalido
	}
	var d cursorDados
	if err := json.Unmarshal(claro, &d); err != nil || d.Ultima.Linha < 1 {
		return posicao{}, ErrCursorInvalido
	}
	if d.Fotografia != agora.Fotografia || d.Base != agora.Base || d.Consulta != agora.Consulta || d.Ordenar != agora.Ordenar {
		return posicao{}, ErrCursorInvalido
	}
	if d.Escopo != agora.Escopo || d.Versao != agora.Versao {
		return posicao{}, ErrPermissoesMudaram
	}
	return d.Ultima, nil
}
