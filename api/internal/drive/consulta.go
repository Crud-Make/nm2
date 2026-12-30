package drive

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Situacao é o Drive conectado visto pelo Caco: conta, arquivos sincronizados e indexados, último tratado, erro.
type Situacao struct {
	Conectada     bool       `json:"conectada"`
	Endereco      string     `json:"endereco,omitempty"`
	Arquivos      int64      `json:"arquivos"`
	Indexados     int64      `json:"indexadosNaBase"` // da tela: conta também a fonte que ainda processa ou falhou
	Prontos       int64      `json:"-"`               // do Caco: só a que a busca já acha (não arquivada, com versão ativa)
	UltimoTratado *time.Time `json:"ultimoSincronizado,omitempty"`
	Erro          string     `json:"erro,omitempty"`
}

// VerSituacao lê o estado do Drive do tenant (só leitura).
func (m *Modulo) VerSituacao(ctx context.Context, tenant pgtype.UUID) (Situacao, error) {
	var s Situacao
	var erro pgtype.Text
	var cursor pgtype.Timestamptz
	err := m.pool.QueryRow(ctx, `SELECT c.endereco, c.erro, c.cursor,
		(SELECT count(*) FROM drive_arquivos a WHERE a.tenant_id = c.tenant_id AND a.motivo IS DISTINCT FROM 'apagado do Drive'),
		(SELECT count(*) FROM drive_arquivos a JOIN fontes_conhecimento f ON f.tenant_id = a.tenant_id AND f.id = a.fonte_id
			WHERE a.tenant_id = c.tenant_id AND f.estado <> 'arquivada'),
		(SELECT count(*) FROM drive_arquivos a JOIN fontes_conhecimento f ON f.tenant_id = a.tenant_id AND f.id = a.fonte_id
			WHERE a.tenant_id = c.tenant_id AND a.motivo IS DISTINCT FROM 'apagado do Drive'
				AND f.estado <> 'arquivada' AND f.versao_ativa_id IS NOT NULL)
		FROM drive_contas c WHERE c.tenant_id = $1`, tenant).Scan(&s.Endereco, &erro, &cursor, &s.Arquivos, &s.Indexados, &s.Prontos)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, nil
	}
	if err != nil {
		return s, fmt.Errorf("situação do drive: %w", err)
	}
	s.Conectada, s.Erro = true, erro.String
	if cursor.Valid && cursor.Time.Year() > 1970 {
		s.UltimoTratado = &cursor.Time
	}
	return s, nil
}

// ArquivoDrive é um arquivo do Drive já indexado na base, pelo nome da fonte (pastas/arquivo).
type ArquivoDrive struct {
	Nome       string    `json:"nome"`
	Estado     string    `json:"estado"`
	Modificado time.Time `json:"modificadoEm"`
}

// MaxArquivos é o corte de ProcurarArquivos: a lista desse tamanho pode estar incompleta.
const MaxArquivos = 30

// ProcurarArquivos busca pelo nome (pasta ou arquivo, sem acento) os arquivos do Drive do tenant que estão na base; vazio
// lista os mais recentes. Até 30, só dos que quem pede vê (marcas conhecimento.ComDirecao/ComAreas no ctx).
func (m *Modulo) ProcurarArquivos(ctx context.Context, tenant pgtype.UUID, nome string) ([]ArquivoDrive, error) {
	v, err := visaoDasMarcas(ctx, m.pool, tenant)
	if err != nil {
		return nil, err
	}
	rows, err := m.pool.Query(ctx, `SELECT f.nome, f.estado, a.modificado_em
		FROM drive_arquivos a JOIN fontes_conhecimento f ON f.tenant_id = a.tenant_id AND f.id = a.fonte_id
		WHERE a.tenant_id = $1 AND f.estado <> 'arquivada' AND strpos(nome_normalizado(f.nome), nome_normalizado($2)) > 0 AND `+sqlVisivel+`
		ORDER BY a.modificado_em DESC LIMIT $6`, tenant, nome, v.direcao, v.areas, v.travados.Clientes, MaxArquivos)
	if err != nil {
		return nil, fmt.Errorf("procurar arquivos do drive: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[ArquivoDrive])
}
