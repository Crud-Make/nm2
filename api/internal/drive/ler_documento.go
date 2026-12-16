package drive

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/drive/internal/db"
	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const (
	trechosPorParte = 20 // ~25 mil caracteres por parte (trecho de até 1500)
	esperaIndexar   = 90 * time.Second
)

var (
	// ErrDocumentoNaoAchado avisa que nem a base nem o Drive têm o documento pedido.
	ErrDocumentoNaoAchado = errors.New("drive: documento não encontrado")
	// ErrPulado avisa que o arquivo do Drive não entra na base (o motivo vem no erro).
	ErrPulado = errors.New("drive: arquivo não importável")
)

// Documento é uma parte do texto completo de uma fonte da base; Candidatos vem quando o nome bate em vários.
type Documento struct {
	FonteID    string   `json:"fonteId,omitempty"`
	Nome       string   `json:"nome,omitempty"`
	Estado     string   `json:"estado,omitempty"`
	Motivo     string   `json:"motivo,omitempty"`
	Parte      int      `json:"parte,omitempty"`
	Partes     int      `json:"partes,omitempty"`
	Texto      string   `json:"texto,omitempty"`
	Candidatos []string `json:"candidatos,omitempty"`
}

// LerDocumento devolve a parte (1..M) do texto extraído de um documento: por id da fonte, por id ou link de arquivo
// do Drive (importado na hora se ainda não está na base) ou pelo nome.
func (m *Modulo) LerDocumento(ctx context.Context, tenant pgtype.UUID, ref string, parte int) (Documento, error) {
	ref = strings.TrimSpace(ref)
	var fonte pgtype.UUID
	if fonte.Scan(ref) != nil {
		var err error
		id, ok := idDeArquivo(ref)
		if ok {
			fonte, err = m.fonteDoArquivo(ctx, tenant, id)
		}
		if !ok || (id == ref && errors.Is(err, ErrDocumentoNaoAchado)) { // id solto pode ser um nome de uma palavra
			var cands []string
			fonte, cands, err = m.fontePeloNome(ctx, tenant, ref)
			if len(cands) > 0 {
				return Documento{Candidatos: cands}, nil
			}
		}
		if err != nil {
			return Documento{}, err
		}
	}
	return m.lerParte(ctx, tenant, fonte, max(parte, 1))
}

// idDeArquivo tira o id de /file/d/<id>, /document/d/<id> (e afins), open?id=<id> ou aceita o id solto.
func idDeArquivo(ref string) (string, bool) {
	if idDoDrive.MatchString(ref) {
		return ref, true
	}
	u, err := url.Parse(ref)
	if err != nil || (u.Host != "drive.google.com" && u.Host != "docs.google.com") {
		return "", false
	}
	id := u.Query().Get("id")
	partes := strings.Split(strings.Trim(u.Path, "/"), "/")
	for i := range len(partes) - 1 {
		if partes[i] == "d" {
			id = partes[i+1]
		}
	}
	return id, idDoDrive.MatchString(id)
}

// fonteDoArquivo acha a fonte do arquivo do Drive; sem ela, importa o arquivo agora e espera a indexação.
func (m *Modulo) fonteDoArquivo(ctx context.Context, tenant pgtype.UUID, id string) (pgtype.UUID, error) {
	q := db.New(m.pool)
	chave := db.LerArquivoParams{TenantID: tenant, ArquivoID: id}
	reg, err := q.LerArquivo(ctx, chave)
	if err == nil && reg.FonteID.Valid {
		return reg.FonteID, nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, fmt.Errorf("ler arquivo do drive: %w", err)
	}
	p, err := m.sessaoGoogle(ctx, tenant)
	if err != nil {
		return pgtype.UUID{}, err
	}
	a, err := p.Arquivo(ctx, id)
	if errors.Is(err, gdrive.ErrNaoEncontrado) || a.EPasta() {
		return pgtype.UUID{}, ErrDocumentoNaoAchado
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("ler arquivo do drive: %w", err)
	}
	admin, err := q.AdminMaisAntigo(ctx, tenant)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("drive: sem admin para assinar a fonte: %w", err)
	}
	c := caminhos{pasta: p, nomes: map[string]pasta{}}
	if err := m.importarUm(ctx, sessao.Identidade{TenantID: tenant, UsuarioID: admin}, a, pgtype.UUID{}, &c); err != nil {
		return pgtype.UUID{}, err
	}
	var fonte pgtype.UUID
	var motivo pgtype.Text
	err = m.pool.QueryRow(ctx, `SELECT fonte_id, motivo FROM drive_arquivos WHERE tenant_id = $1 AND arquivo_id = $2`,
		tenant, id).Scan(&fonte, &motivo)
	if err != nil || !fonte.Valid {
		return pgtype.UUID{}, fmt.Errorf("%w: %s", ErrPulado, motivo.String)
	}
	return fonte, m.esperarIndexar(ctx, tenant, fonte)
}

// esperarIndexar aguarda o job da base tirar a fonte de "indexando"; no prazo, lê o que houver.
func (m *Modulo) esperarIndexar(ctx context.Context, tenant, fonte pgtype.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, esperaIndexar)
	defer cancel()
	for {
		var estado string
		err := m.pool.QueryRow(ctx, `SELECT estado FROM fontes_conhecimento WHERE tenant_id = $1 AND id = $2`, tenant, fonte).Scan(&estado)
		if err != nil || estado != "indexando" {
			return nil // erro ou prazo: lerParte diz o estado
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(2 * time.Second):
		}
	}
}

// fontePeloNome acha a fonte pelo nome (exato primeiro); várias parecidas viram candidatos.
func (m *Modulo) fontePeloNome(ctx context.Context, tenant pgtype.UUID, nome string) (pgtype.UUID, []string, error) {
	rows, err := m.pool.Query(ctx, `SELECT id, nome FROM fontes_conhecimento
		WHERE tenant_id = $1 AND estado <> 'arquivada' AND nome ILIKE '%' || $2 || '%'
		ORDER BY lower(nome) = lower($2) DESC, atualizada_em DESC LIMIT 20`, tenant, nome)
	if err != nil {
		return pgtype.UUID{}, nil, fmt.Errorf("procurar documento: %w", err)
	}
	type achado struct {
		ID   pgtype.UUID
		Nome string
	}
	as, err := pgx.CollectRows(rows, pgx.RowToStructByPos[achado])
	if err != nil {
		return pgtype.UUID{}, nil, fmt.Errorf("procurar documento: %w", err)
	}
	switch {
	case len(as) == 0:
		return pgtype.UUID{}, nil, ErrDocumentoNaoAchado
	case len(as) == 1 || strings.EqualFold(as[0].Nome, nome):
		return as[0].ID, nil, nil
	}
	cands := make([]string, len(as))
	for i, a := range as {
		cands[i] = a.Nome + " (fonteId " + a.ID.String() + ")"
	}
	return pgtype.UUID{}, cands, nil
}

// lerParte junta, em ordem, os trechos da versão ativa da parte pedida, tirando a sobreposição entre eles.
func (m *Modulo) lerParte(ctx context.Context, tenant, fonte pgtype.UUID, parte int) (Documento, error) {
	d := Documento{FonteID: fonte.String(), Parte: parte}
	var total int
	err := m.pool.QueryRow(ctx, `SELECT f.nome, f.estado, f.motivo, coalesce(v.trechos, 0)
		FROM fontes_conhecimento f LEFT JOIN versoes_conhecimento v ON v.tenant_id = f.tenant_id AND v.id = f.versao_ativa_id
		WHERE f.tenant_id = $1 AND f.id = $2`, tenant, fonte).Scan(&d.Nome, &d.Estado, &d.Motivo, &total)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, ErrDocumentoNaoAchado
	}
	if err != nil {
		return d, fmt.Errorf("ler documento: %w", err)
	}
	d.Partes = (total + trechosPorParte - 1) / trechosPorParte
	if parte > d.Partes {
		return d, nil
	}
	ini := (parte - 1) * trechosPorParte
	rows, err := m.pool.Query(ctx, `SELECT t.conteudo FROM trechos_conhecimento t
		JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.versao_ativa_id = t.versao_id
		WHERE f.tenant_id = $1 AND f.id = $2 AND t.posicao >= $3 AND t.posicao < $4 ORDER BY t.posicao`,
		tenant, fonte, max(ini-1, 0), ini+trechosPorParte)
	if err != nil {
		return d, fmt.Errorf("ler trechos do documento: %w", err)
	}
	ts, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return d, fmt.Errorf("ler trechos do documento: %w", err)
	}
	d.Texto = colar(ts, ini > 0)
	return d, nil
}

// semSobreposicao tira do começo de t a cauda do trecho anterior (até 200 caracteres) que a base repete.
func semSobreposicao(anterior, t string) string {
	for n := min(len(t), len(anterior), 1024); n > 0; n-- {
		if strings.HasSuffix(anterior, t[:n]) {
			return strings.TrimPrefix(t[n:], "\n")
		}
	}
	return t
}

// colar junta os trechos sem a sobreposição; com anterior, o primeiro só serve para tirar a do segundo.
func colar(ts []string, anterior bool) string {
	var b strings.Builder
	for i, t := range ts {
		if i > 0 {
			t = semSobreposicao(ts[i-1], t)
		}
		if i == 0 && anterior {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(t)
	}
	return b.String()
}
