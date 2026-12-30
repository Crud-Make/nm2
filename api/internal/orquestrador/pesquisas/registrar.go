package pesquisas

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Resultados da pesquisa que saiu para a internet, os do CacoPesquisa do contrato.
const (
	OK        = "ok"
	SemFonte  = "sem_fonte"
	Falhou    = "falhou"
	Demorou   = "demorou"
	Desligada = "desligada"
)

// Limites do CacoPesquisa do contrato e da tabela.
const (
	maxTermos = 10
	maxTermo  = 200
	maxFontes = 20
)

// prazoDoRegistro limita a gravação: ela não pode segurar a resposta.
const prazoDoRegistro = 2 * time.Second

type registrador struct {
	modelo ia.Modelo
	pool   *pgxpool.Pool
}

// Registrar põe em volta do modelo o registro das pesquisas na internet (spec 115, item 12b), com a origem que quem chama
// disse no ia.ComOrigemWeb. A do chat passa direto: ela tem o registro dela, gravado antes de o tema sair.
func Registrar(m ia.Modelo, pool *pgxpool.Pool) ia.Modelo { return registrador{modelo: m, pool: pool} }

// Conversar chama o modelo e grava a pesquisa depois da resposta, também a que falhou.
func (g registrador) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	origem := ia.OrigemWebDe(ctx)
	if !p.PesquisaWeb || origem.Origem == ia.OrigemChat {
		return g.modelo.Conversar(ctx, p)
	}
	inicio := time.Now()
	r, err := g.modelo.Conversar(ctx, p)
	fontes := ia.Fontes(r.Citacoes, maxFontes)
	g.gravar(ctx, origem, r, fontes, ResultadoDe(ctx, r, fontes, err), time.Since(inicio))
	return r, err
}

// gravar não derruba a pesquisa: a falha, também a de quem chamou sem dizer a origem, vai para o log sem o texto.
func (g registrador) gravar(ctx context.Context, o ia.OrigemWeb, r ia.Resposta, fontes []ia.Citacao, resultado string, durou time.Duration) {
	enderecos := make([]string, len(fontes))
	for i, f := range fontes {
		enderecos[i] = f.URL
	}
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoDoRegistro)
	defer cancelar()
	err := db.New(g.pool).GravarPesquisaWebDocumento(ctx, db.GravarPesquisaWebDocumentoParams{
		TenantID: o.TenantID, UsuarioID: o.UsuarioID, Origem: o.Origem, Onde: o.Onde, Termos: tarjados(r.TermosWeb), Resultado: resultado,
		Buscas: int64(r.Uso.BuscasWeb), Enderecos: enderecos, DurMs: durou.Milliseconds(), CustoCentavos: r.Uso.CustoCentavos,
	})
	if err != nil {
		slog.ErrorContext(ctx, "pesquisa na internet sem registro", "tenant_id", o.TenantID.String(), "origem", o.Origem, "onde", o.Onde, "erro", err)
	}
}

// tarjados são os termos que o provedor buscou, sem repetir. A tarja vem antes do corte, e o marcador fica: ele mostra à
// direção que um dado tinha saído.
func tarjados(termos []string) []string {
	tarja, saida := minutas.NovaTarja(), []string{}
	for _, t := range termos {
		t = strings.TrimSpace(tarja.Tarjar(strings.ReplaceAll(t, "\x00", ""))) // o Postgres recusa o NUL em texto
		if r := []rune(t); len(r) > maxTermo {
			t = string(r[:maxTermo])
		}
		if t != "" && len(saida) < maxTermos && !slices.Contains(saida, t) {
			saida = append(saida, t)
		}
	}
	return saida
}

// ResultadoDe diz como terminou a pesquisa que saiu; fontes são as citações que podem virar link.
func ResultadoDe(ctx context.Context, r ia.Resposta, fontes []ia.Citacao, err error) string {
	switch {
	case errors.Is(err, ia.ErrPesquisaWebDesligada):
		return Desligada
	case err != nil && errors.Is(errors.Join(err, ctx.Err()), context.DeadlineExceeded): // o provedor embrulha o prazo como indisponível
		return Demorou
	case err != nil:
		return Falhou
	case len(fontes) == 0 && r.BuscaFalhou:
		return Falhou
	case len(fontes) == 0 || strings.TrimSpace(r.Texto) == "":
		return SemFonte
	}
	return OK
}
