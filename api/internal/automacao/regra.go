package automacao

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/automacao/acao"
	"github.com/Crud-Make/nm2/api/internal/automacao/internal/db"
)

// ConfigGatilho espelha ConfigGatilhoAutomacao do contrato.
type ConfigGatilho struct {
	FonteID pgtype.UUID `json:"fonteId,omitzero"`
	Horas   int         `json:"horas,omitempty"`
	Direcao string      `json:"direcao,omitempty"`
}

// Condicao espelha CondicaoAutomacao: todas as condições da regra valem juntas ("E").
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
	Condicoes     []Condicao     `json:"condicoes"`
	Acoes         []acao.Config  `json:"acoes"`
}

// Regra é a regra como a tela vê.
type Regra struct {
	ID            pgtype.UUID
	Nome          string
	Gatilho       string
	ConfigGatilho ConfigGatilho
	Condicoes     []Condicao
	Acoes         []acao.Config
	Ativa         bool
	AlteradaPorID pgtype.UUID
	AlteradaPor   string // nome, resolvido pelo módulo usuario
	AlteradaEm    time.Time
}

// regraDe decodifica a linha; ListarRegrasRow e RegraRow têm as mesmas colunas.
func regraDe(r db.RegraRow) (Regra, error) {
	g := Regra{ID: r.ID, Nome: r.Nome, Gatilho: r.Gatilho, Ativa: r.Ativa, AlteradaPorID: r.AlteradaPor, AlteradaEm: r.AlteradaEm.Time}
	if err := decodificar(r.ConfigGatilho, r.Condicoes, r.Acoes, &g.ConfigGatilho, &g.Condicoes, &g.Acoes); err != nil {
		return Regra{}, fmt.Errorf("regra %s: %w", r.ID, err)
	}
	return g, nil
}

func decodificar(cfg, condicoes, acoes []byte, c *ConfigGatilho, cs *[]Condicao, as *[]acao.Config) error {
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
type codificada struct{ cfg, condicoes, acoes []byte }

func codificar(e Entrada, cfg ConfigGatilho) (codificada, error) {
	var c codificada
	var err error
	if c.cfg, err = json.Marshal(cfg); err != nil {
		return c, fmt.Errorf("gravar config do gatilho: %w", err)
	}
	if e.Condicoes == nil {
		e.Condicoes = []Condicao{}
	}
	if c.condicoes, err = json.Marshal(e.Condicoes); err != nil {
		return c, fmt.Errorf("gravar condições: %w", err)
	}
	if c.acoes, err = json.Marshal(e.Acoes); err != nil {
		return c, fmt.Errorf("gravar ações: %w", err)
	}
	return c, nil
}
