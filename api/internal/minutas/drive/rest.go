package drive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"

	"golang.org/x/oauth2"
)

// Sessao é o Drive de uma pessoa já autorizada.
type Sessao struct {
	http   *http.Client
	api    string
	upload string
}

// Arquivo é o que a busca e o envio devolvem.
type Arquivo struct {
	ID         string `json:"id"`
	Nome       string `json:"name"`
	Mime       string `json:"mimeType"`
	Modificado string `json:"modifiedTime"`
	Link       string `json:"webViewLink"`
	Tamanho    string `json:"size"` // o Drive manda int64 como string; vazio nos Google Docs
}

const camposArquivo = "id,name,mimeType,modifiedTime,webViewLink,size"

// Listar busca pelo nome (vazio: os mais recentes) só entre Google Docs, PDF e texto fora da lixeira.
// Sintaxe do q: https://developers.google.com/workspace/drive/api/guides/search-files
func (s *Sessao) Listar(ctx context.Context, busca string) ([]Arquivo, error) {
	q := fmt.Sprintf("trashed = false and (mimeType = '%s' or mimeType = '%s' or mimeType = '%s')", MimeGoogleDocs, MimePDF, MimeTexto)
	if busca = strings.TrimSpace(busca); busca != "" {
		q += " and name contains '" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(busca) + "'"
	}
	v := url.Values{"q": {q}, "pageSize": {"50"}, "orderBy": {"modifiedTime desc"}, "fields": {"files(" + camposArquivo + ")"}}
	var r struct {
		Files []Arquivo `json:"files"`
	}
	if err := s.json(ctx, http.MethodGet, s.api+"/files?"+v.Encode(), nil, "", &r); err != nil {
		return nil, err
	}
	return r.Files, nil
}

// Baixar devolve o arquivo e o conteúdo: Google Docs sai exportado como texto (files.export, teto de 10 MB do Google),
// PDF e texto saem como estão (alt=media). https://developers.google.com/workspace/drive/api/guides/manage-downloads
func (s *Sessao) Baixar(ctx context.Context, id string, maximo int64) (Arquivo, []byte, error) {
	var a Arquivo
	base := s.api + "/files/" + url.PathEscape(id)
	if err := s.json(ctx, http.MethodGet, base+"?fields="+camposArquivo, nil, "", &a); err != nil {
		return Arquivo{}, nil, err
	}
	destino := base + "?alt=media"
	switch a.Mime {
	case MimeGoogleDocs:
		destino = base + "/export?mimeType=" + url.QueryEscape(MimeTexto)
		a.Mime = MimeTexto
	case MimePDF, MimeTexto:
	default:
		return Arquivo{}, nil, ErrTipo
	}
	resp, err := s.pedir(ctx, http.MethodGet, destino, nil, "")
	if err != nil {
		return Arquivo{}, nil, err
	}
	defer resp.Body.Close() //nolint:errcheck // só leitura
	corpo, err := io.ReadAll(io.LimitReader(resp.Body, maximo+1))
	if err != nil {
		return Arquivo{}, nil, fmt.Errorf("ler arquivo do drive: %w", errors.Join(ErrIndisponivel, err))
	}
	if int64(len(corpo)) > maximo {
		return Arquivo{}, nil, ErrGrande
	}
	return a, corpo, nil
}

// Enviar cria o .docx no Drive por upload multipart (até 5 MB).
// https://developers.google.com/workspace/drive/api/guides/manage-uploads
func (s *Sessao) Enviar(ctx context.Context, nome string, docx []byte) (Arquivo, error) {
	var corpo bytes.Buffer
	mw := multipart.NewWriter(&corpo)
	meta, _ := json.Marshal(map[string]string{"name": nome, "mimeType": mimeDocx}) //nolint:errchkjson // map de string
	for _, p := range []struct {
		tipo  string
		dados []byte
	}{{"application/json; charset=UTF-8", meta}, {mimeDocx, docx}} {
		w, err := mw.CreatePart(textproto.MIMEHeader{"Content-Type": {p.tipo}})
		if err != nil {
			return Arquivo{}, fmt.Errorf("montar envio ao drive: %w", err)
		}
		if _, err := w.Write(p.dados); err != nil {
			return Arquivo{}, fmt.Errorf("montar envio ao drive: %w", err)
		}
	}
	if err := mw.Close(); err != nil {
		return Arquivo{}, fmt.Errorf("montar envio ao drive: %w", err)
	}
	var a Arquivo
	destino := s.upload + "/files?uploadType=multipart&fields=" + camposArquivo
	err := s.json(ctx, http.MethodPost, destino, &corpo, "multipart/related; boundary="+mw.Boundary(), &a)
	return a, err
}

func (s *Sessao) json(ctx context.Context, metodo, destino string, corpo io.Reader, tipo string, saida any) error {
	resp, err := s.pedir(ctx, metodo, destino, corpo, tipo)
	if err != nil {
		return err
	}
	defer resp.Body.Close() //nolint:errcheck // só leitura
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(saida); err != nil {
		return fmt.Errorf("ler resposta do drive: %w", err)
	}
	return nil
}

// pedir traduz o status do Google nos erros do pacote; o chamador fecha o corpo do 2xx.
func (s *Sessao) pedir(ctx context.Context, metodo, destino string, corpo io.Reader, tipo string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, metodo, destino, corpo)
	if err != nil {
		return nil, fmt.Errorf("montar pedido ao drive: %w", err)
	}
	if tipo != "" {
		req.Header.Set("Content-Type", tipo)
	}
	resp, err := s.http.Do(req)
	if err != nil {
		var re *oauth2.RetrieveError
		if errors.As(err, &re) && re.ErrorCode == "invalid_grant" {
			return nil, ErrRevogado
		}
		return nil, fmt.Errorf("pedir ao drive: %w", errors.Join(ErrIndisponivel, err))
	}
	if resp.StatusCode < 300 {
		return resp, nil
	}
	resp.Body.Close() //nolint:errcheck,gosec // corpo do erro descartado
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return nil, ErrRevogado
	case http.StatusNotFound:
		return nil, ErrNaoEncontrado
	default:
		return nil, fmt.Errorf("drive respondeu %d: %w", resp.StatusCode, ErrIndisponivel)
	}
}
