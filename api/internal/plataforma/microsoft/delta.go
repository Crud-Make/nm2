package microsoft

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Email é o que a leitura usa de uma mensagem da caixa de entrada.
type Email struct {
	ID         string
	Remetente  string
	Assunto    string
	Texto      string
	RecebidoEm time.Time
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
}

// Só os criados: marcar como lido não é movimentação nova.
const deltaInicial = "/me/mailFolders/inbox/messages/delta?changeType=created&$select=id,subject,from,receivedDateTime,body,bodyPreview"

// LerPagina lê uma página da consulta delta; cursor vazio começa a sincronização.
func (c *Cliente) LerPagina(ctx context.Context, acesso, cursor string) (Pagina, error) {
	endereco := cursor
	if endereco == "" {
		endereco = c.graph + deltaInicial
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
	req.Header.Set("Prefer", `outlook.body-content-type="text", odata.maxpagesize=50`)
	resp, err := c.http.Do(req)
	if err != nil {
		return Pagina{}, fmt.Errorf("ler caixa de entrada no graph: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Pagina{}, fmt.Errorf("ler caixa de entrada no graph: status %d", resp.StatusCode)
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
			ID: m.ID, Remetente: m.From.EmailAddress.Address, Assunto: m.Subject, Texto: texto, RecebidoEm: m.ReceivedDateTime,
		})
	}
	return p, nil
}
