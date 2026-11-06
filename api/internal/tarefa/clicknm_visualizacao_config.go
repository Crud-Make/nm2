package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Config da visualização do ClickNM (spec 055-D, item 29): os tipos do contrato e a conferência que dá 422 com o
// caminho do erro no detail. O TipoCampo (fora do JSON) é o tipo do campo personalizado citado, para a consulta.

// DonoVisualizacao é onde a visualização fica (escritorio, espaco, pasta ou lista).
type DonoVisualizacao struct {
	Tipo string `json:"tipo"`
	ID   string `json:"id,omitempty"`
}

// AgrupamentoVisualizacao é o agrupar por.
type AgrupamentoVisualizacao struct {
	Tipo      string `json:"tipo"`
	CampoID   string `json:"campoId,omitempty"`
	TipoCampo string `json:"-"`
}

// OrdenacaoVisualizacao é um item do ordenar por.
type OrdenacaoVisualizacao struct {
	Campo     string `json:"campo"`
	CampoID   string `json:"campoId,omitempty"`
	Direcao   string `json:"direcao"`
	TipoCampo string `json:"-"`
}

// CondicaoFiltro é uma condição do filtro; os valores saem conferidos pelo campo e pelo operador.
type CondicaoFiltro struct {
	Campo     string            `json:"campo"`
	CampoID   string            `json:"campoId,omitempty"`
	Operador  string            `json:"operador"`
	Valores   []json.RawMessage `json:"valores,omitempty"`
	TipoCampo string            `json:"-"`
}

// FiltrosVisualizacao são as condições ligadas por E ou por OU.
type FiltrosVisualizacao struct {
	Ligacao   string           `json:"ligacao"`
	Condicoes []CondicaoFiltro `json:"condicoes"`
}

// ColunaVisualizacao é uma coluna da Lista ou um campo do cartão do Quadro.
type ColunaVisualizacao struct {
	Campo     string `json:"campo"`
	CampoID   string `json:"campoId,omitempty"`
	Fixa      bool   `json:"fixa,omitempty"`
	Largura   *int   `json:"largura,omitempty"`
	TipoCampo string `json:"-"`
}

// CartaoVisualizacao é o cartão do Quadro.
type CartaoVisualizacao struct {
	Tamanho        string               `json:"tamanho,omitempty"`
	Campos         []ColunaVisualizacao `json:"campos,omitempty"`
	RecolherVazias bool                 `json:"recolherVazias,omitempty"`
}

// ConfigVisualizacao é a configuração salva (contrato ConfigVisualizacao).
type ConfigVisualizacao struct {
	AgruparPor        *AgrupamentoVisualizacao `json:"agruparPor,omitempty"`
	OrdenarPor        []OrdenacaoVisualizacao  `json:"ordenarPor,omitempty"`
	Filtros           *FiltrosVisualizacao     `json:"filtros,omitempty"`
	IncluirFechadas   bool                     `json:"incluirFechadas,omitempty"`
	IncluirSubtarefas bool                     `json:"incluirSubtarefas,omitempty"`
	Subtarefas        string                   `json:"subtarefas,omitempty"`
	Colunas           []ColunaVisualizacao     `json:"colunas,omitempty"`
	Cartao            *CartaoVisualizacao      `json:"cartao,omitempty"`
}

const tituloConfigInvalida = "Configuração da visualização inválida"

var (
	agrupamentos    = conjunto("status", "responsavel", "prioridade", "tag", "prazo", "campo", "nenhum")
	agrupaveis      = conjunto(tipoCampoListaSuspensa, tipoCampoEtiquetas, tipoCampoPessoas, tipoCampoCaixa)
	ordenacoes      = conjunto("ordem", "prazo", "inicio", "prioridade", "criadaEm", "atualizadaEm", "nome", "campo")
	ordenaveis      = conjunto(tipoCampoTexto, tipoCampoEmail, tipoCampoTelefone, tipoCampoURL, tipoCampoNumero, tipoCampoMoeda, tipoCampoData, tipoCampoAvaliacao, tipoCampoCaixa, tipoCampoProgresso)
	direcoes        = conjunto("asc", "desc")
	modosSubtarefas = conjunto("recolhidas", "expandidas", "como_linhas")
	tamanhosCartao  = conjunto("pequeno", "medio", "grande")
	camposDeColuna  = conjunto("status", "responsaveis", "prioridade", "prazo", "inicio", "tags", "tipo", "estimativa", "pontos", "subtarefas", "checklist", "lista", "criadaEm", "atualizadaEm", "campo")
)

func conjunto(itens ...string) map[string]bool {
	m := make(map[string]bool, len(itens))
	for _, i := range itens {
		m[i] = true
	}
	return m
}

// erroConfig é o 422 da config: o título diz o motivo e o detail traz o caminho (ex.: filtros.condicoes[2].operador).
func erroConfig(caminho, titulo string) error {
	return &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: titulo, Detalhe: caminho}
}

// campoDaConfig é o campo personalizado citado na config, já lido do banco.
type campoDaConfig struct {
	tipo string
	cfg  ConfigCampo
}

// conferencia guarda o pedido e os campos já lidos (o mesmo campo citado várias vezes vai uma vez ao banco).
type conferencia struct {
	ctx    context.Context
	q      *db.Queries
	quem   sessao.Identidade
	dono   DonoVisualizacao
	campos map[string]campoDaConfig
}

// validarConfig confere a config contra o contrato, os limites e os campos do tenant que a pessoa vê, e a devolve
// com os padrões (subtarefas recolhidas, cartão médio), os campoId canônicos e o TipoCampo preenchido.
func validarConfig(ctx context.Context, q *db.Queries, quem sessao.Identidade, dono DonoVisualizacao, cfg ConfigVisualizacao) (ConfigVisualizacao, error) {
	c := &conferencia{ctx: ctx, q: q, quem: quem, dono: dono, campos: map[string]campoDaConfig{}}
	if cfg.Subtarefas == "" {
		cfg.Subtarefas = "recolhidas"
	}
	if !modosSubtarefas[cfg.Subtarefas] {
		return cfg, erroConfig("subtarefas", tituloConfigInvalida)
	}
	if err := c.agrupar(cfg.AgruparPor); err != nil {
		return cfg, err
	}
	if err := c.ordenar(cfg.OrdenarPor); err != nil {
		return cfg, err
	}
	if err := c.filtrar(cfg.Filtros); err != nil {
		return cfg, err
	}
	if err := c.colunas("colunas", cfg.Colunas, 30); err != nil {
		return cfg, err
	}
	return cfg, c.cartao(cfg.Cartao)
}

// campo resolve o campoId exigido quando o item é "campo" (e recusado nos outros), devolvendo o tipo.
func (c *conferencia) campo(caminho, item string, id *string) (string, error) {
	if item != "campo" {
		if *id != "" {
			return "", erroConfig(caminho+".campoId", tituloConfigInvalida)
		}
		return "", nil
	}
	cc, err := c.lerCampo(caminho+".campoId", id)
	return cc.tipo, err
}

func (c *conferencia) lerCampo(caminho string, id *string) (campoDaConfig, error) {
	var uid pgtype.UUID
	if uid.Scan(*id) != nil {
		return campoDaConfig{}, erroConfig(caminho, "Campo não encontrado")
	}
	*id = uid.String()
	if cc, ok := c.campos[*id]; ok {
		return cc, nil
	}
	linha, err := buscarCampo(c.ctx, c.q, c.quem.TenantID, uid, false)
	if err == nil {
		err = c.donoDoCampoVisivel(linha)
	}
	if errors.Is(err, ErrNoNaoEncontrado) {
		return campoDaConfig{}, erroConfig(caminho, "Campo não encontrado")
	}
	if err != nil {
		return campoDaConfig{}, err
	}
	p, err := campoDe(linha)
	if err != nil {
		return campoDaConfig{}, err
	}
	c.campos[*id] = campoDaConfig{tipo: p.Tipo, cfg: p.Config}
	return c.campos[*id], nil
}

// donoDoCampoVisivel: o campo de espaço privado sem acesso é como o inexistente.
func (c *conferencia) donoDoCampoVisivel(l db.Campo) error {
	tipo, id := noEspaco, l.EspacoID
	switch {
	case l.PastaID.Valid:
		tipo, id = noPasta, l.PastaID
	case l.ListaID.Valid:
		tipo, id = noLista, l.ListaID
	case !l.EspacoID.Valid:
		return nil
	}
	if _, err := carregarNo(c.ctx, c.q, c.quem, tipo, id); err != nil {
		return fmt.Errorf("dono do campo: %w", err)
	}
	return nil
}

func (c *conferencia) agrupar(a *AgrupamentoVisualizacao) error {
	if a == nil {
		return nil
	}
	if !agrupamentos[a.Tipo] {
		return erroConfig("agruparPor.tipo", tituloConfigInvalida)
	}
	tipo, err := c.campo("agruparPor", a.Tipo, &a.CampoID)
	if err == nil && a.Tipo == "campo" && !agrupaveis[tipo] {
		return erroConfig("agruparPor.campoId", "Agrupar só por lista suspensa, etiquetas, pessoas ou caixa")
	}
	a.TipoCampo = tipo
	return err
}

func (c *conferencia) ordenar(os []OrdenacaoVisualizacao) error {
	if len(os) > 3 {
		return erroConfig("ordenarPor", "Até 3 ordenações")
	}
	for i := range os {
		o, caminho := &os[i], fmt.Sprintf("ordenarPor[%d]", i)
		if !ordenacoes[o.Campo] {
			return erroConfig(caminho+".campo", tituloConfigInvalida)
		}
		if !direcoes[o.Direcao] {
			return erroConfig(caminho+".direcao", tituloConfigInvalida)
		}
		tipo, err := c.campo(caminho, o.Campo, &o.CampoID)
		if err != nil {
			return err
		}
		if o.Campo == "campo" && (!ordenaveis[tipo] || !c.armazenado(o.CampoID)) {
			return erroConfig(caminho+".campoId", "Este campo não ordena")
		}
		o.TipoCampo = tipo
	}
	return nil
}

// armazenado: o progresso fora do manual é calculado e não está no banco para ordenar nem filtrar.
func (c *conferencia) armazenado(id string) bool {
	cc := c.campos[id]
	return cc.tipo != tipoCampoProgresso || cc.cfg.Modo == "" || cc.cfg.Modo == "manual"
}

func (c *conferencia) colunas(caminho string, cs []ColunaVisualizacao, maximo int) error {
	if len(cs) > maximo {
		return erroConfig(caminho, fmt.Sprintf("Até %d itens", maximo))
	}
	for i := range cs {
		k, p := &cs[i], fmt.Sprintf("%s[%d]", caminho, i)
		if !camposDeColuna[k.Campo] {
			return erroConfig(p+".campo", tituloConfigInvalida)
		}
		if k.Largura != nil && (*k.Largura < 60 || *k.Largura > 800) {
			return erroConfig(p+".largura", tituloConfigInvalida)
		}
		tipo, err := c.campo(p, k.Campo, &k.CampoID)
		if err != nil {
			return err
		}
		k.TipoCampo = tipo
	}
	return nil
}

func (c *conferencia) cartao(k *CartaoVisualizacao) error {
	if k == nil {
		return nil
	}
	if k.Tamanho == "" {
		k.Tamanho = "medio"
	}
	if !tamanhosCartao[k.Tamanho] {
		return erroConfig("cartao.tamanho", tituloConfigInvalida)
	}
	return c.colunas("cartao.campos", k.Campos, 8)
}
