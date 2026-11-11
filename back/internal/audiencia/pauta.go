package audiencia

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// PautaMaxima é o limite do PDF (20 MB, o mesmo dos anexos de modelo e estilo); corpoMaxPauta soma a folga do multipart.
const (
	PautaMaxima   = 20 << 20
	corpoMaxPauta = PautaMaxima + 64<<10
	pastaPautas   = "pautas-audiencia"
)

// Erros da importação: ErrPautaInvalida vira 422 e ErrPautaGrande 413 (033-D, item 26).
var (
	ErrPautaInvalida = errors.New("pauta inválida")
	ErrPautaGrande   = errors.New("pauta grande demais")
)

// Pauta é a linha da lista (schema PautaAudiencia).
type Pauta struct {
	ID            string    `json:"id"`
	Sistema       string    `json:"sistema"`
	MesReferencia string    `json:"mesReferencia"`
	NomeArquivo   string    `json:"nomeArquivo"`
	Tamanho       int64     `json:"tamanho"`
	Status        string    `json:"status"`
	EnviadaPor    Pessoa    `json:"enviadaPor"`
	CriadaEm      time.Time `json:"criadaEm"`
}

// Pautas guarda o PDF da pauta cifrado em <MIDIA_DIR>/<tenant>/pautas-audiencia/<arquivo_id> (decisão 008).
type Pautas struct {
	pool  *pgxpool.Pool
	cifra *cifra.Cifra
	raiz  *os.Root
}

// NovoPautas abre o MIDIA_DIR; falha na subida se ele não existir.
func NovoPautas(pool *pgxpool.Pool, c *cifra.Cifra, midiaDir string) (*Pautas, error) {
	raiz, err := os.OpenRoot(midiaDir)
	if err != nil {
		return nil, fmt.Errorf("abrir MIDIA_DIR: %w", err)
	}
	return &Pautas{pool: pool, cifra: c, raiz: raiz}, nil
}

// Rotas entrega a lista e a importação de pautas (spec 033-D), protegidas por sessão, papel e limite.
func (p *Pautas) Rotas(v sessao.Validador) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/pautas-audiencia", Handler: proteger(120, p.listarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/pautas-audiencia", Handler: limitarCorpo(corpoMaxPauta, proteger(30, p.importarHTTP))},
	}
}

func caminhoPauta(tenant, arquivo pgtype.UUID) string {
	return path.Join(tenant.String(), pastaPautas, arquivo.String())
}

// gravar cifra com o tenant como dado associado (seguranca.md).
func (p *Pautas) gravar(tenant, arquivo pgtype.UUID, pdf []byte) error {
	cifrado, err := p.cifra.Cifrar(pdf, []byte(tenant.String()))
	if err != nil {
		return fmt.Errorf("cifrar pauta: %w", err)
	}
	if err := p.raiz.MkdirAll(path.Join(tenant.String(), pastaPautas), 0o700); err != nil {
		return fmt.Errorf("criar pasta: %w", err)
	}
	if err := p.raiz.WriteFile(caminhoPauta(tenant, arquivo), cifrado, 0o600); err != nil {
		// Arquivo parcial (disco cheio) não fica para trás; o erro de remover não muda a resposta.
		_ = p.raiz.Remove(caminhoPauta(tenant, arquivo))
		return fmt.Errorf("gravar pauta: %w", err)
	}
	return nil
}

func linhaPauta(id, enviadaPor pgtype.UUID, sistema string, mes pgtype.Date, nome string, tamanho int64, status string,
	criada pgtype.Timestamptz, quem string) Pauta {
	return Pauta{ID: id.String(), Sistema: sistema, MesReferencia: mes.Time.Format(formatoData), NomeArquivo: nome,
		Tamanho: tamanho, Status: status, EnviadaPor: Pessoa{enviadaPor.String(), quem}, CriadaEm: criada.Time}
}
