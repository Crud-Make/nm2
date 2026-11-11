package minutas

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// Limites do perfil de escrita (spec 056, item 11), como no contrato.
const (
	maxNomePerfil  = 80
	maxTom         = 300
	maxEstrutura   = 2000
	maxExpressoes  = 30
	maxExpressao   = 120
	maxPecasPerfil = 10
)

var (
	// ErrPerfilInvalido é o nome, os campos ou a lista de peças fora do contrato: vira 422.
	ErrPerfilInvalido = errors.New("minutas: perfil inválido")
	// ErrNomeRepetido é outro perfil do mesmo advogado com o mesmo nome: vira 409.
	ErrNomeRepetido = errors.New("minutas: perfil com esse nome já existe")
	// ErrPerfilNaoEncontrado é o perfil de outra pessoa, de outro tenant ou apagado: vira 404.
	ErrPerfilNaoEncontrado = errors.New("minutas: perfil não encontrado")
)

// PecaInvalida é a peça escolhida que não é de estilo do advogado, foi apagada no meio (sem ID) ou, no assistente,
// não está pronta: vira 422.
type PecaInvalida struct {
	ID     pgtype.UUID
	Motivo string
}

func (e PecaInvalida) Error() string {
	if !e.ID.Valid {
		return "uma peça escolhida " + e.Motivo
	}
	return "peça " + e.ID.String() + " " + e.Motivo
}

// CamposPerfil é como o advogado escreve.
type CamposPerfil struct {
	Tom         string   `json:"tom"`
	Formalidade string   `json:"formalidade"`
	Extensao    string   `json:"extensao"`
	Estrutura   string   `json:"estrutura,omitempty"`
	Usar        []string `json:"usar,omitempty"`
	Evitar      []string `json:"evitar,omitempty"`
}

// PerfilEscrita é o perfil como sai na API.
type PerfilEscrita struct {
	ID           string       `json:"id"`
	Nome         string       `json:"nome"`
	Campos       CamposPerfil `json:"campos"`
	PecaIDs      []string     `json:"pecaIds"`
	CriadoEm     time.Time    `json:"criadoEm"`
	AtualizadoEm time.Time    `json:"atualizadoEm"`
}

// EntradaPerfil é o que o advogado grava: nome, campos e peças de exemplo, na ordem.
type EntradaPerfil struct {
	Nome    string
	Campos  CamposPerfil
	PecaIDs []pgtype.UUID
}

// lerCampos decodifica os campos com o esquema do contrato: campo desconhecido ou fora do limite é ErrPerfilInvalido.
func lerCampos(bruto []byte) (CamposPerfil, error) {
	var c CamposPerfil
	d := json.NewDecoder(bytes.NewReader(bruto))
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil || d.More() || !c.validos() {
		return CamposPerfil{}, ErrPerfilInvalido
	}
	return c, nil
}

// lerProposta é o lerCampos da resposta da IA: ignora campo a mais, descarta expressão vazia e corta a longa (e a
// lista longa); o resto do esquema continua valendo.
func lerProposta(bruto []byte) (CamposPerfil, error) {
	var c CamposPerfil
	if err := json.Unmarshal(bruto, &c); err != nil {
		return CamposPerfil{}, ErrPerfilInvalido
	}
	c.Usar, c.Evitar = apararExpressoes(c.Usar), apararExpressoes(c.Evitar)
	if !c.validos() {
		return CamposPerfil{}, ErrPerfilInvalido
	}
	return c, nil
}

func apararExpressoes(lista []string) []string {
	var out []string
	for _, s := range lista {
		if r := []rune(strings.TrimSpace(s)); len(r) > 0 && len(out) < maxExpressoes {
			out = append(out, strings.TrimSpace(string(r[:min(len(r), maxExpressao)])))
		}
	}
	return out
}

func (c CamposPerfil) validos() bool {
	if strings.TrimSpace(c.Tom) == "" || !textoLimpo(c.Tom, maxTom) || !textoLimpo(c.Estrutura, maxEstrutura) {
		return false
	}
	if !slices.Contains([]string{"formal", "equilibrada", "simples"}, c.Formalidade) ||
		!slices.Contains([]string{"concisa", "media", "detalhada"}, c.Extensao) {
		return false
	}
	return expressoesValidas(c.Usar) && expressoesValidas(c.Evitar)
}

func expressoesValidas(lista []string) bool {
	if len(lista) > maxExpressoes {
		return false
	}
	for _, s := range lista {
		if strings.TrimSpace(s) == "" || !textoLimpo(s, maxExpressao) {
			return false
		}
	}
	return true
}

// textoLimpo barra o UTF-8 inválido e o byte NUL, que o Postgres recusa (seria 500), e o texto acima do limite.
func textoLimpo(s string, maximo int) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= maximo
}

// valida confere nome (já sem espaço nas pontas), campos e peças (sem repetir, até 10).
func (e EntradaPerfil) valida() bool {
	if e.Nome == "" || !textoLimpo(e.Nome, maxNomePerfil) || len(e.PecaIDs) > maxPecasPerfil || !e.Campos.validos() {
		return false
	}
	return semRepetir(e.PecaIDs)
}

func semRepetir(ids []pgtype.UUID) bool {
	vistos := make(map[pgtype.UUID]bool, len(ids))
	for _, id := range ids {
		if vistos[id] {
			return false
		}
		vistos[id] = true
	}
	return true
}

// perfilDeDB monta a saída com as peças já na ordem guardada.
func perfilDeDB(r db.PerfisEscritum, pecas []pgtype.UUID) (PerfilEscrita, error) {
	var c CamposPerfil
	if err := json.Unmarshal(r.Campos, &c); err != nil {
		return PerfilEscrita{}, fmt.Errorf("ler campos do perfil: %w", err)
	}
	p := PerfilEscrita{ID: r.ID.String(), Nome: r.Nome, Campos: c, PecaIDs: make([]string, 0, len(pecas)),
		CriadoEm: r.CriadoEm.Time, AtualizadoEm: r.AtualizadoEm.Time}
	for _, id := range pecas {
		p.PecaIDs = append(p.PecaIDs, id.String())
	}
	return p, nil
}

// textoPerfil é a seção "Perfil de escrita" da redação; o tamanho pedido vale sobre a extensão (item 8).
func textoPerfil(c CamposPerfil) string {
	var b strings.Builder
	fmt.Fprintf(&b, "- Tom: %s\n- Formalidade: %s\n", c.Tom, c.Formalidade)
	fmt.Fprintf(&b, "- Extensão preferida: %s (a regra de extensão do pedido vale sobre esta)\n", c.Extensao)
	if c.Estrutura != "" {
		fmt.Fprintf(&b, "- Estrutura preferida: %s\n", c.Estrutura)
	}
	if len(c.Usar) > 0 {
		fmt.Fprintf(&b, "- Expressões a usar: %s\n", strings.Join(c.Usar, "; "))
	}
	if len(c.Evitar) > 0 {
		fmt.Fprintf(&b, "- Expressões a evitar: %s\n", strings.Join(c.Evitar, "; "))
	}
	return b.String()
}
