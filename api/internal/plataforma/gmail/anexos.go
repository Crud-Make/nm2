package gmail

import (
	"context"
	"encoding/base64"
	"errors"
	"net/url"

	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
)

// AnexosMaximo é o teto somado dos anexos baixados de um e-mail (spec 086); o que passa fica de fora.
const AnexosMaximo = 200 << 20

// anexos baixa os arquivos da mensagem até o teto: o pequeno já vem no corpo, o grande pede attachments.get
// (https://developers.google.com/workspace/gmail/api/reference/rest/v1/users.messages.attachments/get).
// A falha de um anexo só o deixa de fora; token revogado para a leitura.
func (c *Caixa) anexos(ctx context.Context, msg string, p parte) ([]microsoft.Anexo, error) {
	var r []microsoft.Anexo
	total := int64(0)
	var andar func(p parte) error
	andar = func(p parte) error {
		if p.Filename != "" && total+p.Body.Size <= AnexosMaximo {
			dado := p.Body.Data
			if p.Body.AttachmentID != "" {
				var b struct {
					Data string `json:"data"`
				}
				err := c.get(ctx, "/messages/"+url.PathEscape(msg)+"/attachments/"+url.PathEscape(p.Body.AttachmentID), &b)
				if errors.Is(err, ErrRevogado) || ctx.Err() != nil {
					return err
				}
				dado = b.Data
			}
			if bs, err := decodificar(dado); err == nil && len(bs) > 0 && total+int64(len(bs)) <= AnexosMaximo {
				total += int64(len(bs))
				r = append(r, microsoft.Anexo{Nome: p.Filename, Dados: bs})
			}
		}
		for _, f := range p.Parts {
			if err := andar(f); err != nil {
				return err
			}
		}
		return nil
	}
	if err := andar(p); err != nil {
		return nil, err
	}
	return r, nil
}

// decodificar lê o base64url do Gmail, com ou sem preenchimento.
func decodificar(s string) ([]byte, error) {
	if b, err := base64.URLEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawURLEncoding.DecodeString(s)
}
