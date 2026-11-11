package minutas

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// Erros do download da mala direta (409 no contrato).
var (
	errNaoMalaDireta = errors.New("minutas: o lote não é de mala direta")
	errNenhumaPronta = errors.New("minutas: nenhuma linha da mala direta ficou pronta")
)

// caracteresProibidos no nome de arquivo do Windows, que o .zip leva para o disco de quem abre.
var caracteresProibidos = strings.NewReplacer("<", "", ">", "", ":", "", "\"", "", "/", "", "\\", "", "|", "", "?", "", "*", "")

// loteMala acha o lote do tenant e as linhas gravadas; outro tipo é errNaoMalaDireta.
func (m *Modulo) loteMala(ctx context.Context, tenant, id pgtype.UUID) (db.LoteMinuta, []LinhaLote, error) {
	l, err := m.acharLote(ctx, tenant, id)
	if err != nil {
		return db.LoteMinuta{}, nil, err
	}
	if l.Tipo != TipoLoteMalaDireta {
		return db.LoteMinuta{}, nil, errNaoMalaDireta
	}
	var linhas []LinhaLote
	if err := json.Unmarshal(l.Linhas, &linhas); err != nil {
		return db.LoteMinuta{}, nil, fmt.Errorf("ler linhas da mala direta: %w", err)
	}
	return l, linhas, nil
}

// moldeDaMala abre o .docx do modelo uma vez; cada linha relê os parágrafos do mesmo document.xml.
func (m *Modulo) moldeDaMala(ctx context.Context, tenant, modelo pgtype.UUID) (func([]byte) ([]byte, error), []byte, error) {
	arquivo, err := m.docxDoModelo(ctx, tenant, modelo)
	if err != nil {
		return nil, nil, err
	}
	z, doc, _, err := abrirMolde(arquivo)
	if err != nil {
		return nil, nil, err
	}
	return func(d []byte) ([]byte, error) { return regravarDocx(z, d) }, doc, nil
}

// ExportarLinhaMala gera na hora o .docx de uma linha pronta da mala direta e devolve também o nome do arquivo.
func (m *Modulo) ExportarLinhaMala(ctx context.Context, tenant, id pgtype.UUID, numero int) ([]byte, string, error) {
	l, linhas, err := m.loteMala(ctx, tenant, id)
	if err != nil {
		return nil, "", err
	}
	if numero < 1 || numero > len(linhas) {
		return nil, "", ErrNaoEncontrada
	}
	li := linhas[numero-1]
	if li.Estado != EstadoPronta {
		return nil, "", errLinhaComErro
	}
	regravar, doc, err := m.moldeDaMala(ctx, tenant, l.ModeloID)
	if err != nil {
		return nil, "", err
	}
	b, err := docxDaLinha(doc, regravar, li.Valores)
	if err != nil {
		return nil, "", err
	}
	slog.InfoContext(ctx, "minutas: linha da mala direta baixada", "tenant_id", tenant.String(), "lote_id", id.String(), "linha", numero)
	return b, nomeDocMala(li, l.Colunas), nil
}

// PrepararDocumentosMala confere o lote e abre o modelo antes do primeiro byte; a função devolvida escreve o .zip em
// fluxo, um .docx por linha pronta (as com erro ficam de fora).
func (m *Modulo) PrepararDocumentosMala(ctx context.Context, tenant, id pgtype.UUID) (func(io.Writer) error, error) {
	l, linhas, err := m.loteMala(ctx, tenant, id)
	if err != nil {
		return nil, err
	}
	var prontas []LinhaLote
	for _, li := range linhas {
		if li.Estado == EstadoPronta {
			prontas = append(prontas, li)
		}
	}
	if len(prontas) == 0 {
		return nil, errNenhumaPronta
	}
	regravar, doc, err := m.moldeDaMala(ctx, tenant, l.ModeloID)
	if err != nil {
		return nil, err
	}
	return func(w io.Writer) error {
		zw := zip.NewWriter(w)
		for _, li := range prontas {
			if err := escreverDocMala(zw, nomeDocMala(li, l.Colunas), doc, regravar, li.Valores); err != nil {
				return err
			}
		}
		slog.InfoContext(ctx, "minutas: documentos da mala direta baixados", "tenant_id", tenant.String(), "lote_id", id.String(), "documentos", len(prontas))
		return zw.Close()
	}, nil
}

func escreverDocMala(zw *zip.Writer, nome string, doc []byte, regravar func([]byte) ([]byte, error), valores map[string]string) error {
	b, err := docxDaLinha(doc, regravar, valores)
	if err != nil {
		return err
	}
	f, err := zw.Create(nome)
	if err != nil {
		return fmt.Errorf("criar %s no zip: %w", nome, err)
	}
	if _, err := f.Write(b); err != nil {
		return fmt.Errorf("escrever %s no zip: %w", nome, err)
	}
	return nil
}

// nomeDocMala é NNN-<valor da 1ª coluna>.docx, sem caractere proibido no Windows nem de controle.
func nomeDocMala(li LinhaLote, colunas []string) string {
	nome := ""
	if len(colunas) > 0 {
		nome = strings.Map(func(r rune) rune {
			if r < 0x20 || r == 0x7f {
				return -1
			}
			return r
		}, caracteresProibidos.Replace(li.Valores[colunas[0]]))
		nome = strings.Trim(cortarRunas(nome, 80), " .")
	}
	if nome == "" {
		return fmt.Sprintf("%03d.docx", li.Numero)
	}
	return fmt.Sprintf("%03d-%s.docx", li.Numero, nome)
}
