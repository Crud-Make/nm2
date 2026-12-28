package midia

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgtype"
)

// Preparar grava o arquivo no disco aos pedaços, descobre o tipo pelos bytes, converte a voz e valida contra o canal
// (spec 005, cenários 5 e 7). Recusou, não sobra arquivo; aceitou, quem chama fecha o Pronta.Arquivo.
func (m *Modulo) Preparar(ctx context.Context, tenant pgtype.UUID, canal string, arquivo io.Reader, nome string, voz bool) (Pronta, error) {
	recebido, err := m.GravarParcial(tenant, arquivo, MaximoUpload)
	if errors.Is(err, ErrArquivoGrande) {
		return Pronta{}, &RecusadaError{Motivo: fmt.Sprintf("arquivo acima de %d MB", MaximoUpload/mb)}
	}
	if err != nil {
		return Pronta{}, fmt.Errorf("ler arquivo: %w", err)
	}
	p := Pronta{Arquivo: recebido, Mime: recebido.Mime(nome)}
	p.Tipo = tipoDe(p.Mime)
	if voz && slices.Contains(entradasVoz, p.Mime) {
		p.Tipo = TipoAudio
		p.Arquivo, p.Mime, err = m.converterVoz(ctx, tenant, canal, recebido)
		recebido.Fechar()
		if err != nil {
			return Pronta{}, err
		}
	} else if voz {
		err = &RecusadaError{Motivo: "gravação de voz em formato desconhecido"}
	}
	if p.Arquivo.Tamanho == 0 {
		err = &RecusadaError{Motivo: "arquivo vazio"}
	}
	if err == nil {
		err = Validar(canal, p.Tipo, p.Mime, p.Arquivo.Tamanho)
	}
	if err != nil {
		p.Arquivo.Fechar()
		return Pronta{}, err
	}
	if p.Tipo == TipoDocumento {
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
