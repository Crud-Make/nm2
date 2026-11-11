package midia

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// Preparar lê o arquivo, descobre o tipo pelos bytes, converte a voz e valida contra o canal (spec 005, cenários 5 e 7).
func (m *Modulo) Preparar(ctx context.Context, canal string, arquivo io.Reader, nome string, voz bool) (Pronta, error) {
	dados, err := io.ReadAll(io.LimitReader(arquivo, MaximoUpload+1))
	if err != nil {
		return Pronta{}, fmt.Errorf("ler arquivo: %w", err)
	}
	if len(dados) > MaximoUpload {
		return Pronta{}, &RecusadaError{Motivo: fmt.Sprintf("arquivo acima de %d MB", MaximoUpload/mb)}
	}
	if len(dados) == 0 {
		return Pronta{}, &RecusadaError{Motivo: "arquivo vazio"}
	}
	mime := detectar(dados, nome)
	tipo := tipoDe(mime)
	if voz {
		if !slices.Contains(entradasVoz, mime) {
			return Pronta{}, &RecusadaError{Motivo: "gravação de voz em formato desconhecido"}
		}
		if dados, mime, err = converterVoz(ctx, canal, dados); err != nil {
			return Pronta{}, err
		}
		tipo = TipoAudio
	}
	if err := Validar(canal, tipo, mime, int64(len(dados))); err != nil {
		return Pronta{}, err
	}
	p := Pronta{Dados: dados, Mime: mime, Tamanho: int64(len(dados)), Tipo: tipo}
	if tipo == TipoDocumento {
		p.NomeArquivo = nomeSeguro(nome)
	}
	return p, nil
}

// nomeSeguro guarda só o nome do arquivo, sem pasta nem caractere de controle: ele volta no Content-Disposition.
func nomeSeguro(nome string) string {
	nome = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '"' || r == '\\' {
			return -1
		}
		return r
	}, filepath.Base(strings.ReplaceAll(nome, "\\", "/")))
	if nome == "." || nome == "/" {
		return ""
	}
	if r := []rune(nome); len(r) > 200 {
		nome = string(r[len(r)-200:])
	}
	return nome
}
