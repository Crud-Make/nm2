package tarefa

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Campos personalizados do ClickNM (spec 055-C): tipos da resposta e a conversão da linha do banco.

// Tipos de campo (TipoCampo do contrato); o CHECK da 0136 bate com eles.
const (
	tipoCampoTexto         = "texto"
	tipoCampoTextoLongo    = "texto_longo"
	tipoCampoNumero        = "numero"
	tipoCampoMoeda         = "moeda"
	tipoCampoData          = "data"
	tipoCampoListaSuspensa = "lista_suspensa"
	tipoCampoEtiquetas     = "etiquetas"
	tipoCampoCaixa         = "caixa"
	tipoCampoEmail         = "email"
	tipoCampoTelefone      = "telefone"
	tipoCampoURL           = "url"
	tipoCampoPessoas       = "pessoas"
	tipoCampoArquivos      = "arquivos"
	tipoCampoAvaliacao     = "avaliacao"
	tipoCampoProgresso     = "progresso"
	tipoCampoLocal         = "local"
	tipoCampoFormula       = "formula"
	tipoCampoRelacao       = "relacao"
	tipoCampoVotacao       = "votacao"
)

// Donos do campo (DonoCampo.tipo do contrato).
const donoEscritorio = "escritorio"

// OpcaoCampo é uma opção de lista suspensa ou etiquetas.
type OpcaoCampo struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
	Cor  string `json:"cor"`
}

// ConfigCampo é a config por tipo; gravada já com os padrões do tipo (moeda BRL, máximo 5, modo manual).
type ConfigCampo struct {
	Casas     *int         `json:"casas,omitempty"`
	Moeda     string       `json:"moeda,omitempty"`
	Opcoes    []OpcaoCampo `json:"opcoes,omitempty"`
	Varias    *bool        `json:"varias,omitempty"`
	Maximo    *int         `json:"maximo,omitempty"`
	Modo      string       `json:"modo,omitempty"`
	Expressao string       `json:"expressao,omitempty"`
	ListaID   *string      `json:"listaId,omitempty"`
}

// DonoCampo diz onde o campo nasce: escritorio (sem id), espaco, pasta ou lista.
type DonoCampo struct {
	Tipo string `json:"tipo"`
	ID   string `json:"id,omitempty"`
}

// UsosCampo é onde o campo é usado (só no gerenciador central).
type UsosCampo struct {
	Listas  int64 `json:"listas"`
	Valores int64 `json:"valores"`
}

// CampoPersonalizado é o campo como o contrato devolve.
type CampoPersonalizado struct {
	ID          string      `json:"id"`
	Nome        string      `json:"nome"`
	Tipo        string      `json:"tipo"`
	Config      ConfigCampo `json:"config"`
	Descricao   *string     `json:"descricao,omitempty"`
	Obrigatorio bool        `json:"obrigatorio"`
	Dono        DonoCampo   `json:"dono"`
	ApagadoEm   *time.Time  `json:"apagadoEm,omitempty"`
	Usos        *UsosCampo  `json:"usos,omitempty"`
}

// CampoEmVigor é o campo que vale numa lista, com a origem (espaco, pasta, lista ou adicionado).
type CampoEmVigor struct {
	CampoPersonalizado
	Origem string `json:"origem"`
}

// campoDe converte a linha do banco; a config gravada já passou pela conferência do tipo.
func campoDe(c db.Campo) (CampoPersonalizado, error) {
	var cfg ConfigCampo
	if err := json.Unmarshal(c.Config, &cfg); err != nil {
		return CampoPersonalizado{}, fmt.Errorf("ler config do campo: %w", err)
	}
	saida := CampoPersonalizado{
		ID: c.ID.String(), Nome: c.Nome, Tipo: c.Tipo, Config: cfg, Obrigatorio: c.Obrigatorio,
		Dono: donoDe(c.EspacoID, c.PastaID, c.ListaID), ApagadoEm: instante(c.ApagadoEm),
	}
	if c.Descricao.Valid {
		saida.Descricao = &c.Descricao.String
	}
	return saida, nil
}

func donoDe(espaco, pasta, lista pgtype.UUID) DonoCampo {
	switch {
	case espaco.Valid:
		return DonoCampo{Tipo: noEspaco, ID: espaco.String()}
	case pasta.Valid:
		return DonoCampo{Tipo: noPasta, ID: pasta.String()}
	case lista.Valid:
		return DonoCampo{Tipo: noLista, ID: lista.String()}
	}
	return DonoCampo{Tipo: donoEscritorio}
}
