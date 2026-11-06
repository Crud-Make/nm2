package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// ExportarDocx devolve o .docx da versão atual com o timbrado; fora de pronta dá ErrEstado.
func (m *Modulo) ExportarDocx(ctx context.Context, q Quem, id pgtype.UUID) ([]byte, error) {
	tenant := q.TenantID
	mi, err := m.Ver(ctx, q, id)
	if err != nil {
		return nil, err
	}
	if mi.Modo == ModoChat {
		return nil, ErrSemDocumento
	}
	if mi.Estado != EstadoPronta {
		return nil, ErrEstado
	}
	var doc No
	if err := json.Unmarshal(mi.Conteudo, &doc); err != nil {
		return nil, fmt.Errorf("ler conteúdo: %w", err)
	}
	t, err := m.timbrado(ctx, tenant)
	if err != nil {
		return nil, err
	}
	arquivo, err := gerarDocx(doc, t)
	if err != nil {
		return nil, err
	}
	// A chave é a versão: baixar de novo a mesma versão não conta outra exportação.
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		return publicar(ctx, tx, tenant, EventoExportada, fmt.Sprintf("%s:v%d", id, mi.VersaoAtual), daMinuta(id, contatoDe(mi)))
	})
	if err != nil {
		return nil, err
	}
	slog.InfoContext(ctx, string(EventoExportada), "tenant_id", tenant.String(), "minuta_id", id.String(),
		"versao", mi.VersaoAtual, "com_timbrado", t != nil)
	return arquivo, nil
}

// timbrado lê a imagem do disco (decisão 008); sem timbrado cadastrado, nil.
func (m *Modulo) timbrado(ctx context.Context, tenant pgtype.UUID) (*Timbrado, error) {
	a, err := db.New(m.pool).AcharTimbrado(ctx, tenant)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("achar timbrado: %w", err)
	}
	f, err := m.arquivos.AbrirArquivo(tenant.String(), a.ID.String())
	if err != nil {
		return nil, fmt.Errorf("abrir timbrado: %w", err)
	}
	defer f.Close() //nolint:errcheck // só leitura
	b, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("ler timbrado: %w", err)
	}
	return &Timbrado{Bytes: b, Mime: a.Mime}, nil
}

func (m *Modulo) exportarDocxHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	arquivo, err := m.ExportarDocx(r.Context(), quemDe(r), id)
	if err != nil {
		responderErro(w, r, "exportar docx", err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
	w.Header().Set("Content-Disposition", `attachment; filename="minuta-`+id.String()+`.docx"`)
	if _, err := w.Write(arquivo); err != nil {
		slog.WarnContext(r.Context(), "minutas: escrever docx", "erro", err)
	}
}
