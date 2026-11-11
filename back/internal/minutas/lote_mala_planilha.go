package minutas

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path"
	"time"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// envioPlanilha: até 2 MB, qualquer tipo na entrada; a leitura decide se é CSV ou XLSX (decisão 024).
var envioPlanilha = envioArquivo{maximo: maxBytesPlanilha}

// maxAmostraPlanilha são as linhas que a tela mostra para conferir antes de gerar.
const maxAmostraPlanilha = 3

// Mimes da planilha, decididos pelo conteúdo.
const (
	mimeCSV  = "text/csv"
	mimeXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
)

// PlanilhaLote é o schema PlanilhaLote do contrato.
type PlanilhaLote struct {
	ID          string              `json:"id"`
	NomeArquivo string              `json:"nomeArquivo"`
	Colunas     []string            `json:"colunas"`
	Linhas      int                 `json:"linhas"`
	Amostra     []map[string]string `json:"amostra"`
	CriadoEm    time.Time           `json:"criadoEm"`
}

// planilhaJSON monta a resposta a partir do que ficou guardado.
func planilhaJSON(arq db.AcharPlanilhaRow, pl planilhaLida) PlanilhaLote {
	p := PlanilhaLote{ID: arq.ID.String(), NomeArquivo: arq.NomeArquivo, Colunas: pl.Colunas, Linhas: len(pl.Linhas),
		Amostra: []map[string]string{}, CriadoEm: arq.CriadoEm.Time}
	for _, l := range pl.Linhas[:min(len(pl.Linhas), maxAmostraPlanilha)] {
		v := make(map[string]string, len(pl.Colunas))
		for i, c := range pl.Colunas {
			v[c] = l[i]
		}
		p.Amostra = append(p.Amostra, v)
	}
	return p
}

func (m *Modulo) enviarPlanilhaHTTP(w http.ResponseWriter, r *http.Request) {
	quem := identidade(r)
	rec, ok := m.arquivos.receberArquivo(w, r, quem.TenantID.String(), envioPlanilha)
	if !ok {
		return
	}
	arq, pl, err := m.arquivos.guardarPlanilha(r.Context(), quem, rec)
	var inv planilhaInvalida
	switch {
	case errors.As(err, &inv):
		recusarArquivo(w, "Planilha não serve", string(inv))
	case err != nil:
		erroInternoArquivo(w, r, "guardar planilha", err)
	default:
		slog.InfoContext(r.Context(), "minutas: planilha da mala direta lida", "tenant_id", quem.TenantID.String(),
			"arquivo_id", arq.ID.String(), "linhas", len(pl.Linhas), "colunas", len(pl.Colunas))
		escreverJSONArquivos(w, http.StatusCreated, planilhaJSON(arq, pl))
	}
}

// guardarPlanilha lê o temporário e grava a linha com o resultado lido; o que fica é a leitura, então o arquivo cru
// não vai para o disco. Mesmo sha256 do mesmo usuário devolve a planilha que já existe.
func (a *Arquivos) guardarPlanilha(ctx context.Context, quem sessao.Identidade, rec recebido) (db.AcharPlanilhaRow, planilhaLida, error) {
	defer a.disco.descartar(rec.temp)
	pl, mime, err := a.lerTemporarioPlanilha(rec.temp)
	if err != nil {
		return db.AcharPlanilhaRow{}, planilhaLida{}, err
	}
	lida, err := json.Marshal(pl)
	if err != nil {
		return db.AcharPlanilhaRow{}, planilhaLida{}, fmt.Errorf("codificar planilha: %w", err)
	}
	arq, err := db.New(a.pool).GuardarPlanilha(ctx, db.GuardarPlanilhaParams{
		TenantID: quem.TenantID, NomeArquivo: rec.nome, Mime: mime, Tamanho: rec.temp.tamanho,
		Sha256: rec.temp.soma, CriadoPor: quem.UsuarioID, Planilha: lida,
	})
	if err != nil {
		return db.AcharPlanilhaRow{}, planilhaLida{}, fmt.Errorf("gravar planilha: %w", err)
	}
	return db.AcharPlanilhaRow(arq), pl, nil
}

// lerTemporarioPlanilha lê o arquivo recebido (até 2 MB, cabe na memória), a planilha dele e o mime pelo conteúdo.
func (a *Arquivos) lerTemporarioPlanilha(t temporario) (planilhaLida, string, error) {
	f, err := a.disco.raiz.Open(path.Join(t.pasta, t.nome))
	if err != nil {
		return planilhaLida{}, "", fmt.Errorf("abrir planilha recebida: %w", err)
	}
	defer f.Close() //nolint:errcheck // só leitura
	b, err := io.ReadAll(io.LimitReader(f, maxBytesPlanilha+1))
	if err != nil {
		return planilhaLida{}, "", fmt.Errorf("ler planilha recebida: %w", err)
	}
	pl, err := lerPlanilha(b)
	if bytes.HasPrefix(b, []byte("PK\x03\x04")) {
		return pl, mimeXLSX, err
	}
	return pl, mimeCSV, err
}
