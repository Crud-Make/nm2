package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/api/internal/whatsapp/internal/db"
)

// paginasMax e porPagina limitam a leitura da lista: 50 × 100 templates é bem mais que uma conta de escritório.
const (
	paginasMax  = 50
	porPagina   = "100"
	camposLista = "id,name,language,status,category,rejected_reason,parameter_format,components"
)

type contaWaba struct {
	canalID pgtype.UUID // o número dono do token
	wabaID  string
	token   string
}

// conta lê a conta (waba) e o token do escritório; sem token, meta.ErrSemCredencial.
func (e *Envio) conta(ctx context.Context, tenantID pgtype.UUID) (contaWaba, error) {
	c, err := db.New(e.pool).CanalDeTemplates(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && len(c.TokenCifrado) == 0 {
		return contaWaba{}, meta.ErrSemCredencial
	}
	if err != nil {
		return contaWaba{}, fmt.Errorf("conta do whatsapp para templates: %w", err)
	}
	token, err := e.cifra.Decifrar(c.TokenCifrado, tenantID.Bytes[:])
	if err != nil {
		return contaWaba{}, fmt.Errorf("token do whatsapp: %w", err)
	}
	return contaWaba{canalID: c.ID, wabaID: c.WabaID, token: string(token)}, nil
}

// graph faz uma chamada à Graph API na conta; o erro 190 marca como caído o número do token (spec 007).
func (e *Envio) graph(ctx context.Context, tenantID pgtype.UUID, c contaWaba, metodo, caminho string, consulta url.Values, corpo, saida any) error {
	var leitor *bytes.Reader
	if corpo != nil {
		bruto, err := json.Marshal(corpo)
		if err != nil {
			return fmt.Errorf("montar chamada: %w", err)
		}
		leitor = bytes.NewReader(bruto)
	}
	ctx, cancelar := context.WithTimeout(ctx, meta.PrazoEnvio)
	defer cancelar()
	alvo := e.base + "/" + url.PathEscape(c.wabaID) + caminho
	if len(consulta) > 0 {
		alvo += "?" + consulta.Encode()
	}
	var req *http.Request
	var err error
	if leitor != nil {
		req, err = http.NewRequestWithContext(ctx, metodo, alvo, leitor)
		req.Header.Set("Content-Type", "application/json")
	} else {
		req, err = http.NewRequestWithContext(ctx, metodo, alvo, nil)
	}
	if err != nil {
		return fmt.Errorf("montar requisição: %w", err)
	}
	meta.Bearer(req, c.token)
	err = meta.Chamar(e.http, req, saida)
	e.anotarQueda(ctx, tenantID, c.canalID, err)
	if err != nil {
		return fmt.Errorf("whatsapp templates %s: %w", metodo, err)
	}
	return nil
}

// modeloMeta é um template como a Graph API o devolve.
type modeloMeta struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Language        string          `json:"language"`
	Status          string          `json:"status"`
	Category        string          `json:"category"`
	RejectedReason  string          `json:"rejected_reason"`
	ParameterFormat string          `json:"parameter_format"`
	Components      json.RawMessage `json:"components"`
}

// listarNaMeta lê a lista inteira, página a página; falhou no meio, devolve erro e nada parcial.
func (e *Envio) listarNaMeta(ctx context.Context, tenantID pgtype.UUID, c contaWaba) ([]modeloMeta, error) {
	var todos []modeloMeta
	depois := ""
	for range paginasMax {
		consulta := url.Values{"fields": {camposLista}, "limit": {porPagina}}
		if depois != "" {
			consulta.Set("after", depois)
		}
		var pagina struct {
			Data   []modeloMeta `json:"data"`
			Paging struct {
				Cursors struct {
					After string `json:"after"`
				} `json:"cursors"`
				Next string `json:"next"`
			} `json:"paging"`
		}
		if err := e.graph(ctx, tenantID, c, http.MethodGet, "/message_templates", consulta, nil, &pagina); err != nil {
			return nil, err
		}
		todos = append(todos, pagina.Data...)
		if pagina.Paging.Next == "" || pagina.Paging.Cursors.After == "" {
			return todos, nil
		}
		depois = pagina.Paging.Cursors.After
	}
	return nil, fmt.Errorf("lista de templates passou de %d páginas", paginasMax)
}
