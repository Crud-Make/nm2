package whatsapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/back/internal/whatsapp/internal/db"
)

// Erros que o handler traduz: 400 do pedido incompleto, 422 da recusa da Meta, 503 da Meta fora.
var (
	ErrPedidoInvalido            = errors.New("pedido de template inválido")
	ErrMetaIndisponivelNaCriacao = errors.New("meta indisponível")
)

// RecusaDaMeta leva o motivo que a Meta deu; vira 422 com o detail.
type RecusaDaMeta struct{ Motivo string }

func (e *RecusaDaMeta) Error() string { return "meta recusou o template" }

// NovoTemplate é o pedido do admin.
type NovoTemplate struct {
	Nome      string
	Idioma    string
	Categoria string // utilidade, marketing ou autenticacao
	Texto     string
	Exemplos  map[string]string
}

var (
	nomeValido     = regexp.MustCompile(`^[a-z0-9_]{1,512}$`)
	idiomaValido   = regexp.MustCompile(`^[a-z]{2,3}(_[A-Za-z]{2,4})?$`)
	soDigitos      = regexp.MustCompile(`^\d+$`)
	categoriasMeta = map[string]string{"utilidade": "UTILITY", "marketing": "MARKETING"}
)

// ErroDoPedido diz o que faltou, em português, para a tela mostrar.
type ErroDoPedido struct{ Motivo string }

func (e *ErroDoPedido) Error() string { return "pedido de template inválido: " + e.Motivo }

// Criar manda o template para análise da Meta e espelha com a situação que ela devolver (em_analise).
func (t *Templates) Criar(ctx context.Context, tenantID pgtype.UUID, n NovoTemplate) (TemplateJSON, error) {
	corpo, err := montarCriacao(n)
	if err != nil {
		return TemplateJSON{}, err
	}
	conta, err := t.envio.conta(ctx, tenantID)
	if err != nil {
		return TemplateJSON{}, err
	}
	var resp struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := t.envio.graph(ctx, tenantID, conta, "POST", "/message_templates", nil, corpo, &resp); err != nil {
		return TemplateJSON{}, traduzirRecusa(err)
	}
	if resp.ID == "" {
		return TemplateJSON{}, fmt.Errorf("meta criou o template sem devolver o id")
	}
	componentes, _ := json.Marshal(corpo["components"]) // montado por nós: sempre codifica
	m := modeloMeta{
		ID: resp.ID, Name: n.Nome, Language: n.Idioma, Status: resp.Status, Category: categoriasMeta[n.Categoria],
		ParameterFormat: formatoDe(n.Texto), Components: componentes,
	}
	var linha db.GravarTemplateRow
	err = pgx.BeginFunc(ctx, t.pool, func(tx pgx.Tx) (e error) {
		linha, e = gravarModelo(ctx, db.New(tx), tenantID, conta.wabaID, m, pgtype.Timestamptz{Time: t.agora(), Valid: true})
		if e != nil {
			return e
		}
		recusados, demais := separarRecusas([]db.GravarTemplateRow{linha})
		return avisarRecusas(ctx, tx, tenantID, recusados, demais)
	})
	if err != nil {
		return TemplateJSON{}, err
	}
	return linhaTemplate(linha).json()
}

// formatoDe: qualquer nome fora de dígitos faz o template nomeado (parameter_format da Meta).
func formatoDe(texto string) string {
	for _, m := range placeholder.FindAllStringSubmatch(texto, -1) {
		if !soDigitos.MatchString(m[1]) {
			return "NAMED"
		}
	}
	return ""
}

// montarCriacao monta o corpo de POST /{waba}/message_templates; a Meta exige um exemplo por variável.
func montarCriacao(n NovoTemplate) (map[string]any, error) {
	if !nomeValido.MatchString(n.Nome) || !idiomaValido.MatchString(n.Idioma) {
		return nil, &ErroDoPedido{Motivo: "nome (a-z, 0-9, _) ou idioma inválido"}
	}
	categoria, ok := categoriasMeta[n.Categoria]
	if !ok {
		return nil, &ErroDoPedido{Motivo: "só utilidade e marketing são criados aqui; autenticação tem formato próprio da Meta"}
	}
	corpo := map[string]any{"type": "BODY", "text": n.Texto}
	formato := formatoDe(n.Texto)
	var nomes []string
	for _, m := range placeholder.FindAllStringSubmatch(n.Texto, -1) {
		nomes = append(nomes, m[1])
	}
	if len(nomes) > 0 {
		ex, err := exemploDe(nomes, n.Exemplos, formato == "NAMED")
		if err != nil {
			return nil, err
		}
		corpo["example"] = ex
	}
	saida := map[string]any{"name": n.Nome, "language": n.Idioma, "category": categoria, "components": []any{corpo}}
	if formato != "" {
		saida["parameter_format"] = formato
	}
	return saida, nil
}

func exemploDe(nomes []string, exemplos map[string]string, nomeado bool) (map[string]any, error) {
	var posicional []string
	var nomeados []map[string]string
	vistos := map[string]bool{}
	for _, nome := range nomes {
		if vistos[nome] {
			continue
		}
		vistos[nome] = true
		v := exemplos[nome]
		if v == "" {
			return nil, &ErroDoPedido{Motivo: "informe um exemplo para a variável {{" + nome + "}}; a Meta exige"}
		}
		posicional = append(posicional, v)
		nomeados = append(nomeados, map[string]string{"param_name": nome, "example": v})
	}
	if nomeado {
		return map[string]any{"body_text_named_params": nomeados}, nil
	}
	return map[string]any{"body_text": [][]string{posicional}}, nil
}

// traduzirRecusa: 4xx da Meta (menos token vencido) é recusa com motivo; o resto é a Meta fora do ar.
func traduzirRecusa(err error) error {
	if r, ok := errors.AsType[*meta.ErroEnvio](err); ok && r.Status < http.StatusInternalServerError &&
		r.Status != http.StatusTooManyRequests && !meta.AcessoVencido(err) {
		motivo := r.Detalhe
		if motivo == "" {
			motivo = "código " + strconv.Itoa(int(r.Codigo))
		}
		return &RecusaDaMeta{Motivo: motivo}
	}
	return errors.Join(ErrMetaIndisponivelNaCriacao, err)
}
