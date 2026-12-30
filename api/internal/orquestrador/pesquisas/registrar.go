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
	Iniciada  = "iniciada" // saiu, e não se sabe como terminou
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
	nomes  minutas.NomesComPalavra
}

// Registrar põe em volta do modelo o registro das pesquisas na internet (spec 115, item 12b), com a origem que quem chama
// disse no ia.ComOrigemWeb; nomes são os cadastrados que o termo não pode guardar. A do chat passa direto: ela tem o registro
// dela, gravado antes de o tema sair.
func Registrar(m ia.Modelo, pool *pgxpool.Pool, nomes minutas.NomesComPalavra) ia.Modelo {
	return registrador{modelo: m, pool: pool, nomes: nomes}
}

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
		TenantID: o.TenantID, UsuarioID: o.UsuarioID, Origem: o.Origem, Onde: o.Onde, Termos: g.semDado(ctx, o, r.TermosWeb), Resultado: resultado,
		Buscas: int64(r.Uso.BuscasWeb), Enderecos: enderecos, DurMs: durou.Milliseconds(), CustoCentavos: r.Uso.CustoCentavos,
	})
	if err != nil {
		slog.ErrorContext(ctx, "pesquisa na internet sem registro", "tenant_id", o.TenantID.String(), "origem", o.Origem, "onde", o.Onde, "erro", err)
	}
}

// semDado são os termos que o provedor buscou, sem repetir, com "[nome]" onde havia o nome de alguém: ele mostra à direção que um
// dado tinha saído. Sem ler os nomes do escritório não dá para saber, e nenhum texto é guardado.
func (g registrador) semDado(ctx context.Context, o ia.OrigemWeb, termos []string) []string {
	termos = slices.DeleteFunc(slices.Clone(termos), func(t string) bool { return strings.TrimSpace(t) == "" })
	saida := []string{}
	if len(termos) == 0 {
		return saida
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoDoRegistro/2) // a outra metade é da gravação
	defer cancelar()
	nomes, err := g.nomes(ctx, o.TenantID, minutas.PalavrasDoTema(strings.Join(termos, " ")))
	if err != nil {
		slog.ErrorContext(ctx, "pesquisa na internet: termo fora do registro, nomes do escritório não lidos", "tenant_id", o.TenantID.String(), "erro", err)
	}
	for _, t := range termos {
		limpo := minutas.TermoComDado
		if err == nil {
			limpo = minutas.TermoDoRegistro(t, nomes)
		}
		limpo = noTamanho(limpo)
		if len(saida) < maxTermos && !slices.Contains(saida, limpo) {
			saida = append(saida, limpo)
		}
	}
	return saida
}

func noTamanho(s string) string {
	if r := []rune(s); len(r) > maxTermo {
		return string(r[:maxTermo])
	}
	return s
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
