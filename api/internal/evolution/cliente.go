package evolution

import (
	"bytes"
	"context"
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

// chamar faz a requisição com a apikey no header (autenticação global da Evolution) e lê o JSON da resposta.
func (m *Modulo) chamar(ctx context.Context, metodo, caminho string, corpo, saida any) error {
	if m.base == "" || m.chave == "" {
		return ErrSemConfig
	}
	ctx, cancelar := context.WithTimeout(ctx, prazo)
	defer cancelar()
	var leitor io.Reader
	if corpo != nil {
		bruto, err := json.Marshal(corpo)
		if err != nil {
			return fmt.Errorf("evolution: montar corpo: %w", err)
		}
		leitor = bytes.NewReader(bruto)
	}
	req, err := http.NewRequestWithContext(ctx, metodo, m.base+caminho, leitor)
	if err != nil {
		return fmt.Errorf("evolution: montar requisição: %w", err)
	}
	req.Header.Set("apikey", m.chave)
	req.Header.Set("Content-Type", "application/json")
	resp, err := m.http.Do(req)
	if err != nil {
		return fmt.Errorf("evolution %s: %w", caminho, err)
	}
	defer resp.Body.Close() //nolint:errcheck // só leitura
	if resp.StatusCode == http.StatusNotFound {
		return ErrNaoEncontrada
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("evolution %s respondeu %d", caminho, resp.StatusCode)
	}
	if saida == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 200<<20)).Decode(saida); err != nil {
		return fmt.Errorf("evolution %s: resposta ilegível: %w", caminho, err)
	}
	return nil
}
