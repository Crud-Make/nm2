package financeiro

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// ModeloPadrao é o texto da cobrança do NM ONE (src/lib/cobrancaFinanceiro.ts:36-47); modelo nulo usa este.
const ModeloPadrao = `Olá, {nome}! Tudo bem?

Aqui é do *setor financeiro* do {escritorio}.

Passando para lembrar que a parcela {parcela} dos seus honorários, no valor de *{valor}*, {situacao}.

Para pagar pelo PIX:
Chave ({pix_tipo}): *{pix_chave}*
Favorecido: {favorecido}
Banco: {banco}

Assim que pagar, é só enviar o comprovante por aqui mesmo. Qualquer dúvida, estamos à disposição.`

// tiposPix são os do NM ONE (DadosDoPixDialog.tsx:101); o CHECK da 0117 bate com eles.
var tiposPix = map[string]bool{"CNPJ": true, "CPF": true, "E-mail": true, "Telefone": true, "Chave aleatória": true}

// ConfigFinanceiro é o schema ConfigFinanceiro: PIX e modelo da cobrança, um por escritório (item 22).
type ConfigFinanceiro struct {
	EscritorioNome *string    `json:"escritorioNome"`
	PixTipo        *string    `json:"pixTipo"`
	PixChave       *string    `json:"pixChave"`
	PixFavorecido  *string    `json:"pixFavorecido"`
	PixBanco       *string    `json:"pixBanco"`
	ModeloCobranca *string    `json:"modeloCobranca"`
	ModeloPadrao   string     `json:"modeloPadrao"`
	AtualizadoEm   *time.Time `json:"atualizadoEm"`
}

// VerConfig devolve o PIX e o modelo; escritório que nunca gravou recebe tudo nulo e o modelo padrão.
func VerConfig(ctx context.Context, b Banco, tenant pgtype.UUID) (ConfigFinanceiro, error) {
	l, err := db.New(b).VerConfigFinanceiro(ctx, tenant)
	if errors.Is(err, pgx.ErrNoRows) {
		return ConfigFinanceiro{ModeloPadrao: ModeloPadrao}, nil
	}
	if err != nil {
		return ConfigFinanceiro{}, fmt.Errorf("ver config financeiro: %w", err)
	}
	return ConfigFinanceiro{EscritorioNome: textoDe(l.EscritorioNome), PixTipo: textoDe(l.PixTipo), PixChave: textoDe(l.PixChave),
		PixFavorecido: textoDe(l.PixFavorecido), PixBanco: textoDe(l.PixBanco), ModeloCobranca: textoDe(l.ModeloCobranca),
		ModeloPadrao: ModeloPadrao, AtualizadoEm: instante(l.AtualizadoEm)}, nil
}

// SalvarConfig grava o PIX e o modelo; texto igual ao padrão grava nulo, "se o padrão melhorar, o escritório ganha
// junto" (DadosDoPixDialog.tsx:59).
func SalvarConfig(ctx context.Context, b Banco, quem sessao.Identidade, c ConfigFinanceiro) (ConfigFinanceiro, error) {
	if c.PixTipo != nil && *c.PixTipo != "" && !tiposPix[*c.PixTipo] {
		return ConfigFinanceiro{}, &ErrValidacao{"Tipo de chave PIX inválido"}
	}
	for _, s := range []*string{c.EscritorioNome, c.PixChave, c.PixFavorecido, c.PixBanco} {
		if s != nil && len([]rune(*s)) > 200 {
			return ConfigFinanceiro{}, &ErrValidacao{"Texto longo demais"}
		}
	}
	modelo := c.ModeloCobranca
	if modelo != nil && len([]rune(*modelo)) > 4000 {
		return ConfigFinanceiro{}, &ErrValidacao{"Modelo da cobrança longo demais"}
	}
	if modelo != nil && strings.TrimSpace(*modelo) == strings.TrimSpace(ModeloPadrao) {
		modelo = nil
	}
	_, err := db.New(b).GravarConfigFinanceiro(ctx, db.GravarConfigFinanceiroParams{TenantID: quem.TenantID,
		EscritorioNome: textoOpcional(c.EscritorioNome), PixTipo: textoOpcional(c.PixTipo), PixChave: textoOpcional(c.PixChave),
		PixFavorecido: textoOpcional(c.PixFavorecido), PixBanco: textoOpcional(c.PixBanco),
		ModeloCobranca: textoOpcional(modelo), AtualizadoPor: quem.UsuarioID})
	if err != nil {
		return ConfigFinanceiro{}, fmt.Errorf("gravar config financeiro: %w", err)
	}
	return VerConfig(ctx, b, quem.TenantID)
}

func verConfigHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		c, err := VerConfig(r.Context(), b, tenant)
		if err != nil {
			falhar(w, r, "ver config financeiro", err)
			return
		}
		responder(w, http.StatusOK, c)
	}
}

func salvarConfigHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var corpo struct {
			EscritorioNome *string `json:"escritorioNome"`
			PixTipo        *string `json:"pixTipo"`
			PixChave       *string `json:"pixChave"`
			PixFavorecido  *string `json:"pixFavorecido"`
			PixBanco       *string `json:"pixBanco"`
			ModeloCobranca *string `json:"modeloCobranca"`
		}
		if err := lerCorpo(r, &corpo); err != nil {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		c, err := SalvarConfig(r.Context(), b, quem, ConfigFinanceiro{EscritorioNome: corpo.EscritorioNome,
			PixTipo: corpo.PixTipo, PixChave: corpo.PixChave, PixFavorecido: corpo.PixFavorecido, PixBanco: corpo.PixBanco,
			ModeloCobranca: corpo.ModeloCobranca})
		if err != nil {
			falhar(w, r, "salvar config financeiro", err)
			return
		}
		responder(w, http.StatusOK, c)
	}
}
