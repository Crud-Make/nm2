package financeiro

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// CobrancaParcela é o schema CobrancaParcela: o texto montado, editável na tela (item 28).
type CobrancaParcela struct {
	Texto            string `json:"texto"`
	PixCadastrado    bool   `json:"pixCadastrado"`
	ContatoBloqueado bool   `json:"contatoBloqueado"`
}

// DadosCobranca é o que entra nos marcadores (cobrancaFinanceiro.ts:79-111).
type DadosCobranca struct {
	ClienteNome   string
	Numero, Total int32
	ValorCentavos int64
	Vencimento    time.Time
	Config        ConfigFinanceiro
}

var linhasDemais = regexp.MustCompile(`\n{3,}`)

// MontarCobranca troca os marcadores; linha com marcador sem dado sai inteira e "Olá, !" vira "Olá!".
func MontarCobranca(d DadosCobranca, hoje time.Time) string {
	valores := valoresDaCobranca(d, hoje)
	modelo := ModeloPadrao
	if d.Config.ModeloCobranca != nil && strings.TrimSpace(*d.Config.ModeloCobranca) != "" {
		modelo = strings.TrimSpace(*d.Config.ModeloCobranca)
	}
	var saida []string
	for _, linha := range strings.Split(modelo, "\n") {
		if semDado(linha, valores) {
			continue
		}
		for k, v := range valores {
			linha = strings.ReplaceAll(linha, k, v)
		}
		saida = append(saida, linha)
	}
	texto := strings.ReplaceAll(strings.Join(saida, "\n"), "Olá, !", "Olá!")
	return strings.TrimSpace(linhasDemais.ReplaceAllString(texto, "\n\n"))
}

func semDado(linha string, valores map[string]string) bool {
	for k, v := range valores {
		if v == "" && strings.Contains(linha, k) {
			return true
		}
	}
	return false
}

func valoresDaCobranca(d DadosCobranca, hoje time.Time) map[string]string {
	parcela := rotuloDaParcela(d.Numero, d.Total)
	escritorio := aparado(d.Config.EscritorioNome)
	if escritorio == "" {
		escritorio = "escritório"
	}
	return map[string]string{
		"{nome}": primeiroNome(d.ClienteNome), "{parcela}": parcela, "{valor}": reais(d.ValorCentavos),
		"{vencimento}": d.Vencimento.Format("02/01/2006"), "{situacao}": situacaoDoVencimento(d.Vencimento, hoje),
		"{escritorio}": escritorio, "{pix_tipo}": aparado(d.Config.PixTipo), "{pix_chave}": aparado(d.Config.PixChave),
		"{favorecido}": aparado(d.Config.PixFavorecido), "{banco}": aparado(d.Config.PixBanco),
	}
}

func primeiroNome(nome string) string {
	partes := strings.Fields(nome)
	if len(partes) == 0 {
		return ""
	}
	r := []rune(strings.ToLower(partes[0]))
	return strings.ToUpper(string(r[0])) + string(r[1:])
}

// situacaoDoVencimento: "vence hoje", "vence amanhã (15/09)", "vence em 20/09", "venceu em 10/09 e segue em aberto".
func situacaoDoVencimento(venc, hoje time.Time) string {
	dias := int(venc.Sub(hoje).Hours() / 24)
	data := venc.Format("02/01")
	switch {
	case dias == 0:
		return "vence hoje"
	case dias == 1:
		return "vence amanhã (" + data + ")"
	case dias > 1:
		return "vence em " + data
	}
	return "venceu em " + data + " e segue em aberto"
}

func aparado(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}

// parcelaParaCobrar lê a parcela do escritório; de outro escritório é inexistente.
func parcelaParaCobrar(ctx context.Context, b Banco, tenant, id pgtype.UUID) (db.ParcelaParaCobrarRow, error) {
	l, err := db.New(b).ParcelaParaCobrar(ctx, db.ParcelaParaCobrarParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return l, ErrParcelaNaoEncontrada
	}
	if err != nil {
		return l, fmt.Errorf("ler parcela para cobrar: %w", err)
	}
	return l, nil
}

// VerCobranca monta a prévia da cobrança da parcela (item 28); nada é enviado.
func VerCobranca(ctx context.Context, b Banco, tenant, id pgtype.UUID, agora time.Time) (CobrancaParcela, error) {
	l, err := parcelaParaCobrar(ctx, b, tenant, id)
	if err != nil {
		return CobrancaParcela{}, err
	}
	cfg, err := VerConfig(ctx, b, tenant)
	if err != nil {
		return CobrancaParcela{}, err
	}
	texto := MontarCobranca(DadosCobranca{ClienteNome: l.ContatoNome, Numero: l.Numero, Total: l.TotalParcelas,
		ValorCentavos: l.ValorCentavos, Vencimento: l.Vencimento.Time, Config: cfg}, hojeSP(agora))
	return CobrancaParcela{Texto: texto, PixCadastrado: aparado(cfg.PixChave) != "", ContatoBloqueado: l.Bloqueado}, nil
}

func verCobrancaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, "Parcela não encontrada")
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		c, err := VerCobranca(r.Context(), b, tenant, id, time.Now())
		if err != nil {
			falhar(w, r, "ver cobrança", err)
			return
		}
		responder(w, http.StatusOK, c)
	}
}

// rotuloDaParcela é "2 de 5", ou "única" quando o honorário tem uma parcela só.
func rotuloDaParcela(numero, total int32) string {
	if total > 1 {
		return fmt.Sprintf("%d de %d", numero, total)
	}
	return "única"
}
