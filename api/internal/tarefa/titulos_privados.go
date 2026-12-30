package tarefa

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

const (
	// minTitulo é a partir de quantas letras um título de duas ou mais palavras identifica a tarefa sozinho; menor que
	// isso, ou de uma palavra só ("Contrato", "Ligar"), é palavra comum do escritório: só conta em texto que fala de tarefa.
	minTitulo = 8
	// minCurto deixa fora o título que é só uma letra ou sigla de duas ("X", "RH").
	minCurto = 3
	// minCortado é o mínimo do pedaço de título antes de "…" (o Caco corta a pergunta e a resposta ao guardar).
	minCortado = 12
	// maxChave é até onde o título longo é comparado: citar o começo dele já é citar a tarefa.
	maxChave = 60
)

// TitulosPrivados são os títulos de tarefas de espaço privado procurados em texto guardado fora da tarefa (a memória
// do Caco). O valor nulo não acha nada.
type TitulosPrivados struct {
	frases, curtos map[string]struct{}
	ordenados      []string
	// TemEspaco e TemTarefa dizem o que há de privado, também o título curto demais para o índice.
	TemEspaco, TemTarefa bool
}

// TitulosOcultosDe lê os títulos das tarefas de espaço privado que quem lê não vê (055-A1): nenhum para admin e gestor.
func TitulosOcultosDe(ctx context.Context, b Banco, quem sessao.Identidade) (*TitulosPrivados, error) {
	if PodeVerPrivado(quem.Papel) {
		return &TitulosPrivados{}, nil
	}
	ts, err := db.New(b).TitulosDeEspacoPrivado(ctx, db.TitulosDeEspacoPrivadoParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("títulos de espaço privado: %w", err)
	}
	return indexarTitulos(ts), nil
}

// TitulosPrivadosDo lê os títulos de todas as tarefas de espaço privado do escritório: o que não pode ir para um texto
// que todos leem, seja quem for que escreve.
func TitulosPrivadosDo(ctx context.Context, b Banco, tenant pgtype.UUID) (*TitulosPrivados, error) {
	return TitulosOcultosDe(ctx, b, sessao.Identidade{TenantID: tenant})
}

func indexarTitulos(ts []string) *TitulosPrivados {
	t := &TitulosPrivados{frases: make(map[string]struct{}, len(ts)), curtos: map[string]struct{}{}, TemEspaco: len(ts) > 0}
	for _, titulo := range ts {
		t.TemTarefa = t.TemTarefa || titulo != ""
		ps := Palavras(titulo)
		chave := chaveDe(ps)
		switch n := utf8.RuneCountInString(chave); {
		case len(ps) > 1 && n >= minTitulo:
			t.frases[chave] = struct{}{}
		case n >= minCurto:
			t.curtos[chave] = struct{}{}
		}
	}
	t.ordenados = make([]string, 0, len(t.frases))
	for f := range t.frases {
		t.ordenados = append(t.ordenados, f)
	}
	slices.Sort(t.ordenados)
	return t
}

// Citado diz se algum dos textos cita um dos títulos, por palavra inteira, sem ligar para maiúscula, acento,
// pontuação e espaço.
func (t *TitulosPrivados) Citado(textos ...string) bool {
	if t == nil || len(t.frases)+len(t.curtos) == 0 {
		return false
	}
	return slices.ContainsFunc(textos, t.citadoEm)
}

func (t *TitulosPrivados) citadoEm(texto string) bool {
	ps := Palavras(texto)
	falaDeTarefa := slices.ContainsFunc(ps, func(p string) bool {
		return p == "tarefa" || p == "tarefas" || p == "subtarefa" || p == "subtarefas"
	})
	inteiro, inicio := strings.Join(ps, " "), 0
	for i := range ps {
		fim := inicio - 1
		for j := i; j < len(ps); j++ { // o trecho da palavra i à j, sem copiar o texto
			fim += len(ps[j]) + 1
			trecho := inteiro[inicio:fim]
			if j > i && len(trecho) > maxChave {
				break
			}
			if _, ok := t.frases[trecho]; ok {
				return true
			}
			if _, ok := t.curtos[trecho]; ok && falaDeTarefa {
				return true
			}
		}
		inicio += len(ps[i]) + 1
	}
	return t.cortadoEm(texto)
}

// cortadoEm acha o título que o texto guardou pela metade: o pedaço logo antes de "…" que é começo de título.
func (t *TitulosPrivados) cortadoEm(texto string) bool {
	partes := strings.Split(strings.ReplaceAll(texto, "...", "…"), "…")
	for _, parte := range partes[:len(partes)-1] {
		ps := Palavras(parte)
		for i := len(ps) - 2; i >= 0; i-- { // duas palavras ou mais, como na frase inteira
			fim := strings.Join(ps[i:], " ")
			if len(fim) > maxChave {
				break
			}
			if utf8.RuneCountInString(fim) < minCortado {
				continue
			}
			if k, _ := slices.BinarySearch(t.ordenados, fim); k < len(t.ordenados) && strings.HasPrefix(t.ordenados[k], fim) {
				return true
			}
		}
	}
	return false
}

// chaveDe junta as palavras até maxChave, sem partir palavra.
func chaveDe(ps []string) string {
	n := 0
	for i, p := range ps {
		if n += len(p) + 1; i > 0 && n-1 > maxChave {
			return strings.Join(ps[:i], " ")
		}
	}
	return strings.Join(ps, " ")
}

var semAcento = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o", "ú", "u", "ù", "u", "û", "u",
	"ü", "u", "ç", "c", "ñ", "n")

// Palavras normaliza o texto: minúsculas, sem acento (junto ou separado da letra) e só letras e números.
func Palavras(s string) []string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			return r
		case unicode.In(r, unicode.Mn, unicode.Cf): // acento solto e caractere invisível somem sem partir a palavra
			return -1
		}
		return ' '
	}, strings.ToLower(s))
	return strings.Fields(semAcento.Replace(s))
}
