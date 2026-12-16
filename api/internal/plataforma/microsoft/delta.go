package microsoft

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrCursorVencido avisa que o Graph perdeu o estado do delta e a sincronização tem de recomeçar.
var ErrCursorVencido = errors.New("cursor delta vencido no microsoft graph")

// Email é o que a leitura usa de uma mensagem da caixa de entrada.
type Email struct {
	ID        string
	Remetente string
	// Encaminhou: quem encaminhou sem trocar o From (Gmail põe em X-Forwarded-For; Resent-From no redirecionamento).
	Encaminhou []string
	Assunto    string
	Texto      string
	RecebidoEm time.Time
	// Rotulos: labelIds do Gmail (INBOX, SPAM, CATEGORY_PROMOTIONS...); vazio no Outlook.
	Rotulos []string
	// EmMassa: o Gmail trouxe List-Unsubscribe (newsletter, propaganda).
	EmMassa bool
	// Anexos: arquivos baixados do e-mail (só Gmail, spec 086); vazio no Outlook.
	Anexos []Anexo
}

// Anexo é um arquivo do e-mail já baixado.
type Anexo struct {
	Nome  string
	Dados []byte
}

// Pagina traz os e-mails e onde continuar: o nextLink no meio, o deltaLink no fim.
type Pagina struct {
	Emails  []Email
	Proxima string
	Fim     bool
}

type mensagem struct {
	ID               string    `json:"id"`
	Subject          string    `json:"subject"`
	ReceivedDateTime time.Time `json:"receivedDateTime"`
	BodyPreview      string    `json:"bodyPreview"`
	Body             struct {
		Content string `json:"content"`
	} `json:"body"`
	From struct {
		EmailAddress struct {
			Address string `json:"address"`
		} `json:"emailAddress"`
	} `json:"from"`
	InternetMessageHeaders []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"internetMessageHeaders"`
}

// Só os criados: marcar como lido não é movimentação nova.
const deltaInicial = "/me/mailFolders/inbox/messages/delta?changeType=created&$select=id,subject,from,receivedDateTime,body,bodyPreview,internetMessageHeaders"

// LerPagina lê uma página da consulta delta; cursor vazio começa a sincronização pelos recebidos a partir de desde.
func (c *Cliente) LerPagina(ctx context.Context, acesso, cursor string, desde time.Time) (Pagina, error) {
	endereco := cursor
	if endereco == "" {
		endereco = c.graph + deltaInicial + "&$filter=" + url.QueryEscape("receivedDateTime ge "+desde.UTC().Format(time.RFC3339))
	}
	// O cursor vem do banco: o token só vai para o Graph, nunca para outro host.
	if !strings.HasPrefix(endereco, c.graph+"/") {
		return Pagina{}, errors.New("cursor delta fora do microsoft graph")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endereco, nil)
	if err != nil {
		return Pagina{}, fmt.Errorf("montar leitura do graph: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+acesso)
	// ImmutableId: o id do e-mail, chave da movimentação, não muda quando ele troca de pasta.
	req.Header.Set("Prefer", `outlook.body-content-type="text", odata.maxpagesize=50, IdType="ImmutableId"`)
	resp, err := c.http.Do(req)
	if err != nil {
		return Pagina{}, fmt.Errorf("ler caixa de entrada no graph: %w", err)
	}
	defer func() { _ = resp.Body.Close() }() // só leitura: erro ao fechar não muda o resultado
	if resp.StatusCode != http.StatusOK {
		return Pagina{}, erroDoGraph(resp)
	}
	return paginaDe(io.LimitReader(resp.Body, 32<<20))
}

func paginaDe(corpo io.Reader) (Pagina, error) {
	var r struct {
		Value     []mensagem `json:"value"`
		NextLink  string     `json:"@odata.nextLink"`
		DeltaLink string     `json:"@odata.deltaLink"`
	}
	if err := json.NewDecoder(corpo).Decode(&r); err != nil {
		return Pagina{}, fmt.Errorf("ler página do graph: %w", err)
	}
	p := Pagina{Proxima: r.NextLink, Fim: r.NextLink == ""}
	if p.Fim {
		p.Proxima = r.DeltaLink
	}
	if p.Proxima == "" {
		return Pagina{}, errors.New("página do graph sem nextLink nem deltaLink")
	}
	for _, m := range r.Value {
		texto := m.Body.Content
		if texto == "" {
			texto = m.BodyPreview
		}
		p.Emails = append(p.Emails, Email{
			ID: m.ID, Remetente: m.From.EmailAddress.Address, Encaminhou: encaminhou(m), Assunto: m.Subject, Texto: texto, RecebidoEm: m.ReceivedDateTime,
		})
	}
	return p, nil
}

// encaminhou tira os endereços dos cabeçalhos de encaminhamento; o Graph só os manda com $select.
func encaminhou(m mensagem) []string {
	var r []string
	for _, h := range m.InternetMessageHeaders {
		switch strings.ToLower(h.Name) {
		case "x-forwarded-for", "resent-from":
			for _, t := range strings.FieldsFunc(h.Value, func(c rune) bool { return strings.ContainsRune(" ,;<>\t\"", c) }) {
				if strings.Contains(t, "@") {
					r = append(r, t)
				}
			}
		}
	}
	return r
}

// erroDoGraph reconhece o cursor vencido: 410 ou os códigos de estado de sincronização perdido.
func erroDoGraph(resp *http.Response) error {
	var r struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r) // corpo de erro é opcional
	switch strings.ToLower(r.Error.Code) {
	case "syncstatenotfound", "syncstateinvalid", "resyncrequired":
		return ErrCursorVencido
	}
	if resp.StatusCode == http.StatusGone {
		return ErrCursorVencido
	}
	return fmt.Errorf("ler caixa de entrada no graph: status %d, código %q", resp.StatusCode, r.Error.Code)
}
