package clickup

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// ID é um identificador do ClickUp, que a API devolve ora como número, ora como texto.
type ID string

// UnmarshalJSON aceita número ou texto.
func (i *ID) UnmarshalJSON(b []byte) error {
	if bytes.Equal(b, []byte("null")) {
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*i = ID(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return fmt.Errorf("clickup: id inválido: %w", err)
	}
	*i = ID(n.String())
	return nil
}

// Numero é um número que a API devolve ora como número, ora como texto (datas em ms, estimativa, pontos).
type Numero float64

// UnmarshalJSON aceita número ou texto numérico; texto vazio vira zero.
func (n *Numero) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		if s == "" {
			*n = 0
			return nil
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return fmt.Errorf("clickup: número inválido: %w", err)
		}
		*n = Numero(v)
		return nil
	}
	var v float64
	if err := json.Unmarshal(b, &v); err != nil {
		return fmt.Errorf("clickup: número inválido: %w", err)
	}
	*n = Numero(v)
	return nil
}

// Hora lê o número como Unix em milissegundos.
func (n Numero) Hora() time.Time {
	return time.UnixMilli(int64(n)).UTC()
}

// PapelConvidado é o role de quem só vê o que foi compartilhado com ele (developer.clickup.com/docs/faq).
const PapelConvidado = 4

// Usuario é uma pessoa do ClickUp; o importador casa pelo e-mail. Papel só vem nos membros do workspace (0 = não veio).
type Usuario struct {
	ID    ID     `json:"id"`
	Nome  string `json:"username"`
	Email string `json:"email"`
	Papel Numero `json:"role"`
}

// Membro embrulha o usuário nas listas de membros de workspace e espaço.
type Membro struct {
	Usuario Usuario `json:"user"`
}

// Workspace é um team do ClickUp.
type Workspace struct {
	ID      ID       `json:"id"`
	Nome    string   `json:"name"`
	Membros []Membro `json:"members"`
}

// Status é um status de espaço, pasta, lista ou tarefa; Tipo é open, custom, closed ou done.
type Status struct {
	ID    string `json:"id"`
	Nome  string `json:"status"`
	Tipo  string `json:"type"`
	Cor   string `json:"color"`
	Ordem Numero `json:"orderindex"`
}

// Espaco é um space do ClickUp.
type Espaco struct {
	ID        ID       `json:"id"`
	Nome      string   `json:"name"`
	Privado   bool     `json:"private"`
	Cor       string   `json:"color"`
	Arquivado bool     `json:"archived"`
	Membros   []Membro `json:"members"`
	Status    []Status `json:"statuses"`
}

// Pasta é um folder do ClickUp; PastaPai vem preenchida em subpastas.
type Pasta struct {
	ID                ID       `json:"id"`
	Nome              string   `json:"name"`
	Ordem             Numero   `json:"orderindex"`
	SobrescreveStatus bool     `json:"override_statuses"`
	Oculta            bool     `json:"hidden"`
	Status            []Status `json:"statuses"`
	PastaPai          ID       `json:"parent_folder"`
	Arquivada         bool     `json:"archived"`
}

// Lista é uma list do ClickUp, com ou sem pasta.
type Lista struct {
	ID                ID       `json:"id"`
	Nome              string   `json:"name"`
	Ordem             Numero   `json:"orderindex"`
	Conteudo          string   `json:"content"`
	SobrescreveStatus bool     `json:"override_statuses"`
	Status            []Status `json:"statuses"`
	Arquivada         bool     `json:"archived"`
	Tarefas           Numero   `json:"task_count"`
}

// Tag é uma tag de espaço.
type Tag struct {
	Nome   string `json:"name"`
	Frente string `json:"tag_fg"`
	Fundo  string `json:"tag_bg"`
}

// OpcaoCampo é uma opção de drop_down ou labels.
type OpcaoCampo struct {
	ID     string `json:"id"`
	Nome   string `json:"name"`
	Rotulo string `json:"label"`
	Cor    string `json:"color"`
	Ordem  Numero `json:"orderindex"`
}

// ConfigCampo traz as opções do type_config; o resto (fórmula, precisão, moeda, emoji) fica em Campo.ConfigBruta.
type ConfigCampo struct {
	Opcoes []OpcaoCampo `json:"options"`
}

// Campo é um campo personalizado; em tarefa, Valor vem preenchido e o formato depende de Tipo.
type Campo struct {
	ID          string          `json:"id"`
	Nome        string          `json:"name"`
	Tipo        string          `json:"type"`
	Config      ConfigCampo     `json:"-"`
	ConfigBruta json.RawMessage `json:"type_config"`
	Obrigatorio bool            `json:"required"`
	Valor       json.RawMessage `json:"value,omitempty"`
}

// UnmarshalJSON decodifica o campo e as opções do type_config.
func (c *Campo) UnmarshalJSON(b []byte) error {
	type campo Campo
	if err := json.Unmarshal(b, (*campo)(c)); err != nil {
		return fmt.Errorf("clickup: campo: %w", err)
	}
	if len(c.ConfigBruta) == 0 || bytes.Equal(c.ConfigBruta, []byte("null")) {
		return nil
	}
	if err := json.Unmarshal(c.ConfigBruta, &c.Config); err != nil {
		return fmt.Errorf("clickup: type_config de %s: %w", c.ID, err)
	}
	return nil
}
