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

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// ExportarDocx devolve o .docx da versão atual com o timbrado; fora de pronta dá ErrEstado.
func (m *Modulo) ExportarDocx(ctx context.Context, q Quem, id pgtype.UUID) ([]byte, error) {
	mi, arquivo, comTimbrado, err := m.docxDaVersao(ctx, q, id)
	if err != nil {
		return nil, err
	}
	if err := m.registrarExportacao(ctx, q.TenantID, id, mi, formatoDocx, comTimbrado); err != nil {
		return nil, err
	}
	return arquivo, nil
}

// Formatos do evento minuta.exportada.v1.
const (
	formatoDocx = "docx"
	formatoPDF  = "pdf"
)

// docxDaVersao monta o .docx da versão atual, o mesmo do download e do PDF; modo chat ou fora de pronta é erro.
func (m *Modulo) docxDaVersao(ctx context.Context, q Quem, id pgtype.UUID) (Minuta, []byte, bool, error) {
	mi, err := m.Ver(ctx, q, id)
	if err != nil {
		return Minuta{}, nil, false, err
	}
	if mi.Modo == ModoChat {
		return Minuta{}, nil, false, ErrSemDocumento
	}
	if mi.Estado != EstadoPronta {
		return Minuta{}, nil, false, ErrEstado
	}
	arquivo, comTimbrado, err := m.arquivoDocx(ctx, q.TenantID, mi)
	return mi, arquivo, comTimbrado, err
}

// registrarExportacao publica minuta.exportada.v1 e grava a primeira exportação (.docx ou PDF) na mesma transação; a
// chave é a versão e o formato e exportada_em só muda quando nula, para baixar de novo não contar outra.
func (m *Modulo) registrarExportacao(ctx context.Context, tenant, id pgtype.UUID, mi Minuta, formato string, comTimbrado bool) error {
	chave := fmt.Sprintf("%s:v%d", id, mi.VersaoAtual)
	if formato != formatoDocx {
		chave += ":" + formato
	}
	dados := daMinuta(id, contatoDe(mi))
	dados["formato"] = formato
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		if err := publicar(ctx, tx, tenant, EventoExportada, chave, dados); err != nil {
			return err
		}
		if _, err := db.New(tx).MarcarExportada(ctx, db.MarcarExportadaParams{TenantID: tenant, ID: id}); err != nil {
			return fmt.Errorf("marcar exportada: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, string(EventoExportada), "tenant_id", tenant.String(), "minuta_id", id.String(),
		"versao", mi.VersaoAtual, "formato", formato, "com_timbrado", comTimbrado, "aderencia", mi.Aderencia)
	return nil
}

// arquivoDocx: o Molde ainda na versão 1 sai do .docx do modelo com as trocas reaplicadas (formatação intacta, sem
// timbrado); depois do editor, e nas outras aderências, sai do documento do TipTap com o timbrado.
func (m *Modulo) arquivoDocx(ctx context.Context, tenant pgtype.UUID, mi Minuta) ([]byte, bool, error) {
	if mi.Aderencia == AderenciaMolde && mi.VersaoAtual == 1 {
		var modeloID pgtype.UUID
		if mi.ModeloID == "" || modeloID.Scan(mi.ModeloID) != nil {
			return nil, false, ErrModeloSumiu
		}
		arquivo, err := m.docxDoMolde(ctx, tenant, modeloID, mi.AlteracoesMolde)
		return arquivo, false, err
	}
	var doc No
	if err := json.Unmarshal(mi.Conteudo, &doc); err != nil {
		return nil, false, fmt.Errorf("ler conteúdo: %w", err)
	}
	t, err := m.timbrado(ctx, tenant)
	if err != nil {
		return nil, false, err
	}
	arquivo, err := gerarDocx(doc, t)
	return arquivo, t != nil, err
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
		responderExportacao(w, r, "exportar docx", err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
	w.Header().Set("Content-Disposition", `attachment; filename="minuta-`+id.String()+`.docx"`)
	if _, err := w.Write(arquivo); err != nil {
		slog.WarnContext(r.Context(), "minutas: escrever docx", "erro", err)
	}
}

// responderExportacao traduz o Molde sem .docx em 409; o resto segue o responderErro.
func responderExportacao(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, ErrModeloSumiu):
		sessao.Problema(w, http.StatusConflict, "o modelo .docx do Molde nao existe mais")
	case errors.Is(err, errDocxNaoAbre):
		sessao.Problema(w, http.StatusConflict, "o modelo .docx do Molde nao abre")
	default:
		responderErro(w, r, onde, err)
	}
}
