package evolution

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// ErrNaoEncontrada é o 404 da Evolution: a instância não existe lá.
var ErrNaoEncontrada = errors.New("evolution: instância não encontrada")

// ErrSemConfig é o servidor sem EVOLUTION_URL ou EVOLUTION_API_KEY.
var ErrSemConfig = errors.New("evolution: EVOLUTION_URL ou EVOLUTION_API_KEY ausente")

// respostaMax cobre as respostas de controle; a mídia vem pelo abrirBase64, que não a carrega.
const respostaMax = 4 << 20

// chamar faz o pedido e lê o JSON da resposta.
func (m *Modulo) chamar(ctx context.Context, metodo, caminho string, corpo, saida any) error {
	ctx, cancelar := context.WithTimeout(ctx, prazo)
	defer cancelar()
	resp, err := m.pedir(ctx, metodo, caminho, corpo)
	if err != nil {
		return err
	}
	defer resp.Body.Close() //nolint:errcheck // só leitura
	if saida == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, respostaMax)).Decode(saida); err != nil {
		return fmt.Errorf("evolution %s: resposta ilegível: %w", caminho, err)
	}
	return nil
}

// pedir manda a requisição com a apikey no header (autenticação global da Evolution); quem chama dá o prazo e fecha o corpo.
func (m *Modulo) pedir(ctx context.Context, metodo, caminho string, corpo any) (*http.Response, error) {
	if m.base == "" || m.chave == "" {
		return nil, ErrSemConfig
	}
	var leitor io.Reader
	if corpo != nil {
		bruto, err := json.Marshal(corpo)
		if err != nil {
			return nil, fmt.Errorf("evolution: montar corpo: %w", err)
		}
		leitor = bytes.NewReader(bruto)
	}
	req, err := http.NewRequestWithContext(ctx, metodo, m.base+caminho, leitor)
	if err != nil {
		return nil, fmt.Errorf("evolution: montar requisição: %w", err)
	}
	req.Header.Set("apikey", m.chave)
	req.Header.Set("Content-Type", "application/json")
	resp, err := m.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("evolution %s: %w", caminho, err)
	}
	if resp.StatusCode < 300 {
		return resp, nil
	}
	_ = resp.Body.Close() // o status já diz o que importa
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNaoEncontrada
	}
	return nil, fmt.Errorf("evolution %s respondeu %d", caminho, resp.StatusCode)
}

// midiaAberta decodifica o base64 enquanto a resposta chega; Close solta a conexão e o prazo.
type midiaAberta struct {
	io.Reader
	corpo    io.Closer
	cancelar context.CancelFunc
}

func (m midiaAberta) Close() error {
	defer m.cancelar()
	return m.corpo.Close()
}

// abrirBase64 faz o pedido e devolve a mídia do campo base64 da resposta: nem o JSON nem o arquivo ficam na memória.
func (m *Modulo) abrirBase64(ctx context.Context, caminho string, corpo any) (io.ReadCloser, error) {
	ctx, cancelar := context.WithTimeout(ctx, prazo)
	resp, err := m.pedir(ctx, http.MethodPost, caminho, corpo)
	if err != nil {
		cancelar()
		return nil, err
	}
	conteudo, err := campoBase64(resp.Body)
	if err != nil {
		_ = resp.Body.Close() // a resposta não serve
		cancelar()
		return nil, fmt.Errorf("evolution: base64 da mídia: %w", err)
	}
	return midiaAberta{Reader: conteudo, corpo: resp.Body, cancelar: cancelar}, nil
}

// campoBase64 anda pelo objeto JSON até a chave base64 e devolve o leitor do valor dela, já decodificado.
func campoBase64(corpo io.Reader) (io.Reader, error) {
	dec := json.NewDecoder(corpo)
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, errors.Join(errors.New("resposta não é um objeto"), err)
	}
	for dec.More() {
		chave, err := dec.Token()
		if err != nil {
			return nil, err
		}
		if chave == "base64" {
			resto := bufio.NewReader(io.MultiReader(dec.Buffered(), corpo))
			for _, quero := range []byte(`:"`) { // o que separa a chave do valor, com espaço ou não
				b, err := resto.ReadByte()
				for err == nil && bytes.IndexByte([]byte(" \t\r\n"), b) >= 0 {
					b, err = resto.ReadByte()
				}
				if err != nil || b != quero {
					return nil, errors.Join(errors.New("campo base64 ilegível"), err)
				}
			}
			return base64.NewDecoder(base64.StdEncoding, &ateAspas{r: resto}), nil
		}
		var pulado json.RawMessage // legenda, nome e tamanho: pequenos
		if err := dec.Decode(&pulado); err != nil {
			return nil, err
		}
	}
	return nil, errors.New("resposta sem o campo base64")
}

// ateAspas entrega o texto até a aspa que fecha o valor; resposta cortada antes dela é erro, nunca arquivo pela metade.
type ateAspas struct {
	r   io.Reader
	fim bool
}

func (a *ateAspas) Read(p []byte) (int, error) {
	if a.fim {
		return 0, io.EOF
	}
	n, err := a.r.Read(p)
	if i := bytes.IndexByte(p[:n], '"'); i >= 0 {
		a.fim = true
		return i, io.EOF
	}
	if errors.Is(err, io.EOF) {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}
