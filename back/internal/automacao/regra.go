package automacao

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/back/internal/automacao/internal/db"
)

// ConfigGatilho espelha ConfigGatilhoAutomacao do contrato.
type ConfigGatilho struct {
	FonteID pgtype.UUID `json:"fonteId,omitzero"`
	Horas   int         `json:"horas,omitempty"`
	Direcao string      `json:"direcao,omitempty"`
}

// Condicao espelha CondicaoAutomacao; na lista da regra vale com as outras ("E"), num grupo, com as do grupo ("OU").
type Condicao struct {
	Campo    string `json:"campo"`
	Operador string `json:"operador"`
	Valor    string `json:"valor"`
}

// Entrada é o que o admin manda ao criar ou alterar; ConfigGatilho nil no alterar mantém a do gatilho igual.
type Entrada struct {
	Nome          string         `json:"nome"`
	Gatilho       string         `json:"gatilho"`
	ConfigGatilho *ConfigGatilho `json:"configGatilho"`
	Escopo        *Escopo        `json:"escopo"`
	Condicoes     []ItemCondicao `json:"condicoes"`
	Acoes         []acao.Config  `json:"acoes"`
}

// Regra é a regra como a tela vê.
type Regra struct {
	ID            pgtype.UUID
	Nome          string
	Gatilho       string
	ConfigGatilho ConfigGatilho
	AlvoTipo      gatilho.Alvo
	Escopo        Escopo
	Condicoes     []ItemCondicao
	Acoes         []acao.Config
	Ativa         bool
	AlteradaPorID pgtype.UUID
	AlteradaPor   string // nome, resolvido pelo módulo usuario
	AlteradaEm    time.Time
}

// regraDe decodifica a linha; ListarRegrasRow e RegraRow têm as mesmas colunas.
func regraDe(r db.RegraRow) (Regra, error) {
	g := Regra{
		ID: r.ID, Nome: r.Nome, Gatilho: r.Gatilho, AlvoTipo: gatilho.Alvo(r.AlvoTipo), Ativa: r.Ativa,
		AlteradaPorID: r.AlteradaPor, AlteradaEm: r.AlteradaEm.Time,
	}
	if err := decodificar(r.ConfigGatilho, r.Condicoes, r.Acoes, &g.ConfigGatilho, &g.Condicoes, &g.Acoes); err != nil {
		return Regra{}, fmt.Errorf("regra %s: %w", r.ID, err)
	}
	if err := json.Unmarshal(r.Escopo, &g.Escopo); err != nil {
		return Regra{}, fmt.Errorf("regra %s: ler escopo: %w", r.ID, err)
	}
	return g, nil
}

func decodificar(cfg, condicoes, acoes []byte, c *ConfigGatilho, cs *[]ItemCondicao, as *[]acao.Config) error {
	if err := json.Unmarshal(cfg, c); err != nil {
		return fmt.Errorf("ler config do gatilho: %w", err)
	}
	if err := json.Unmarshal(condicoes, cs); err != nil {
		return fmt.Errorf("ler condições: %w", err)
	}
	if err := json.Unmarshal(acoes, as); err != nil {
		return fmt.Errorf("ler ações: %w", err)
	}
	return nil
}

// codificada é a regra pronta para o banco.
type codificada struct {
	cfg, condicoes, acoes, escopo []byte
	alvo                          pgtype.Text
}

// codificar recebe a configuração e o escopo já resolvidos e validados.
func codificar(e Entrada, cfg ConfigGatilho, escopo Escopo) (codificada, error) {
	c := codificada{alvo: pgtype.Text{String: string(gatilho.AlvoDe(gatilho.Gatilho(e.Gatilho))), Valid: true}}
	var err error
	if c.cfg, err = json.Marshal(cfg); err != nil {
		return c, fmt.Errorf("gravar config do gatilho: %w", err)
	}
	if c.escopo, err = json.Marshal(escopo); err != nil {
		return c, fmt.Errorf("gravar escopo: %w", err)
	}
	if e.Condicoes == nil {
		e.Condicoes = []ItemCondicao{}
	}
	if c.condicoes, err = json.Marshal(e.Condicoes); err != nil {
		return c, fmt.Errorf("gravar condições: %w", err)
	}
	if c.acoes, err = json.Marshal(e.Acoes); err != nil {
		return c, fmt.Errorf("gravar ações: %w", err)
	}
	return c, nil
}
