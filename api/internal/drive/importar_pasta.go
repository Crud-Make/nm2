package drive

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/drive/internal/db"
	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

var (
	// ErrSemAcesso avisa que a conta conectada não vê a pasta (não compartilhada com ela) ou que o id não é de pasta.
	ErrSemAcesso = errors.New("drive: a conta conectada não tem acesso a esta pasta")
	// ErrOcupado avisa que a importação periódica está rodando; tentar de novo em alguns minutos.
	ErrOcupado = errors.New("drive: importação do drive em andamento, tente de novo em alguns minutos")
	// ErrDesconectado avisa que o escritório não conectou o Drive ou o servidor não tem o app do Google.
	ErrDesconectado = errors.New("drive: drive não conectado")
)

const (
	pastaTempo  = 20 * time.Minute
	pastaMaximo = 2000 // importados ou pulados por pedido; o já tratado (JaTinha) não conta, e o resto entra no pedido seguinte
)

// ResultadoPasta resume a importação de uma pasta.
type ResultadoPasta struct {
	Nome                                      string
	Encontrados, Importados, JaTinha, Pulados int
	NaoVieram                                 int            // o Google não entregou agora; entram no pedido seguinte
	Resta                                     bool           // parou em pastaMaximo com arquivo por importar
	Subpastas                                 []string       // nomes das subpastas percorridas (atalhos incluídos)
	PorTipo                                   map[string]int // arquivos por mimeType
	Vistos                                    []string       // ids dos arquivos, o do alvo no atalho (apagados.go)
}

// ImportarPasta importa a pasta pastaID e as subpastas, ignorando o cursor: entra também o que é antigo ou só
// compartilhado com a conta. Arquivo por arquivo, pela mesma rotina do importador periódico.
func (m *Modulo) ImportarPasta(ctx context.Context, tenantID pgtype.UUID, pastaID string) (ResultadoPasta, error) {
	r := ResultadoPasta{PorTipo: map[string]int{}}
	if m.google == nil {
		return r, ErrDesconectado
	}
	if !rodando.TryLock() {
		return r, ErrOcupado
	}
	defer rodando.Unlock()
	ctx, cancel := context.WithTimeout(ctx, pastaTempo)
	defer cancel()

	q := db.New(m.pool)
	conta, err := q.LerConta(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrDesconectado
	}
	if err != nil {
		return r, fmt.Errorf("ler conta do drive: %w", err)
	}
	admin, err := q.AdminMaisAntigo(ctx, tenantID)
	if err != nil {
		return r, fmt.Errorf("drive: sem admin para assinar a fonte: %w", err)
	}
	token, err := m.cifra.Decifrar(conta.TokenCifrado, tenantID.Bytes[:])
	if err != nil {
		return r, fmt.Errorf("decifrar token do drive: %w", err)
	}
	p, err := m.google.Pasta(ctx, token)
	if err != nil {
		return r, err
	}
	r.Nome, err = p.NomeDaPasta(ctx, pastaID)
	if errors.Is(err, gdrive.ErrNaoEncontrado) || errors.Is(err, gdrive.ErrNaoEPasta) {
		return r, ErrSemAcesso
	}
	if err != nil {
		return r, fmt.Errorf("ler pasta do drive: %w", err)
	}
	if err := m.conferirPermitida(ctx, tenantID, p.Pai, pastaID); err != nil {
		return r, err
	}
	return r, m.percorrer(ctx, sessao.Identidade{TenantID: tenantID, UsuarioID: admin}, p, pastaID, &r)
}

// percorrer anda pela pasta e subpastas em largura, uma página por vez (nada guardado além dos ids das pastas).
func (m *Modulo) percorrer(ctx context.Context, quem sessao.Identidade, p *gdrive.Pasta, pastaID string, r *ResultadoPasta) error {
	c := caminhos{pasta: p, nomes: map[string]pasta{}}
	fila, vistas := []string{pastaID}, map[string]bool{pastaID: true}
	for len(fila) > 0 {
		id := fila[0]
		fila = fila[1:]
		for pagina := ""; ; {
			itens, prox, err := p.Filhos(ctx, id, pagina)
			if err != nil {
				return fmt.Errorf("listar pasta do drive: %w", err)
			}
			for _, a := range itens {
				if a.EAtalho() {
					a, err = seguirAtalho(ctx, p, a)
					if err != nil {
						continue // alvo apagado ou sem acesso
					}
				}
				if a.EPasta() {
					if !vistas[a.ID] { // atalho circular não volta
						vistas[a.ID] = true
						fila = append(fila, a.ID)
						r.Subpastas = append(r.Subpastas, a.Nome)
					}
					continue
				}
				r.PorTipo[a.Mime]++
				r.Vistos = append(r.Vistos, a.ID)
				r.Encontrados++
				if err := m.tratarDaPasta(ctx, quem, a, &c, r); err != nil || r.Resta {
					return err
				}
			}
			if prox == "" {
				break
			}
			pagina = prox
		}
	}
	return nil
}

// seguirAtalho troca o atalho pelo item que ele aponta (pasta ou arquivo), mantendo o nome do atalho.
func seguirAtalho(ctx context.Context, p arvore, a gdrive.Arquivo) (gdrive.Arquivo, error) {
	if a.Atalho.AlvoMime == "application/vnd.google-apps.folder" {
		return gdrive.Arquivo{ID: a.Atalho.Alvo, Nome: a.Nome, Mime: a.Atalho.AlvoMime}, nil
	}
	alvo, err := p.Arquivo(ctx, a.Atalho.Alvo)
	if err != nil {
		return a, fmt.Errorf("seguir atalho do drive: %w", err)
	}
	return alvo, nil
}

// tratarDaPasta conta o arquivo como já tinha (mesma versão já tratada), importado ou pulado.
func (m *Modulo) tratarDaPasta(ctx context.Context, quem sessao.Identidade, a gdrive.Arquivo, c *caminhos, r *ResultadoPasta) error {
	q := db.New(m.pool)
	chave := db.LerArquivoParams{TenantID: quem.TenantID, ArquivoID: a.ID}
	reg, err := q.LerArquivo(ctx, chave)
	achou := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("ler arquivo do drive: %w", err)
	}
	if !precisa(achou, reg.ModificadoEm.Time, a) {
		r.JaTinha++
		c.falhas = 0 // só conta em sequência: arquivos ruins espalhados não podem barrar o que vem depois deles
		return nil
	}
	if r.Importados+r.Pulados >= pastaMaximo {
		r.Resta = true
		return nil
	}
	err = m.importarUm(ctx, quem, a, reg.FonteID, c)
	if errors.Is(err, errNaoVeio) {
		r.NaoVieram++
		return nil
	}
	if err != nil {
		return err
	}
	if depois, err := q.LerArquivo(ctx, chave); err == nil && depois.FonteID.Valid {
		r.Importados++
	} else {
		r.Pulados++ // pulado com motivo gravado, ou apagado entre a listagem e o download
	}
	return nil
}

var idDoDrive = regexp.MustCompile(`^[A-Za-z0-9_-]{10,}$`)

// ExtrairIDPasta tira o id de drive.google.com/drive/folders/<id>, /drive/u/N/folders/<id> e open?id=<id>.
func ExtrairIDPasta(link string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil || u.Host != "drive.google.com" {
		return "", false
	}
	id := u.Query().Get("id")
	if partes := strings.Split(strings.Trim(u.Path, "/"), "/"); len(partes) >= 2 && partes[len(partes)-2] == "folders" {
		id = partes[len(partes)-1]
	}
	return id, idDoDrive.MatchString(id)
}

// Contas lista os escritórios com Drive conectado (o comando de linha importa a pasta em cada um).
func (m *Modulo) Contas(ctx context.Context) ([]pgtype.UUID, error) {
	t, err := db.New(m.pool).ListarContas(ctx)
	if err != nil {
		return nil, fmt.Errorf("listar contas do drive: %w", err)
	}
	return t, nil
}
