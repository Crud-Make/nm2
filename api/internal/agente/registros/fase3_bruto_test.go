package registros

import (
	"bytes"
	"crypto/md5" //nolint:gosec // o md5 é o da conferência do arquivo, não uso criptográfico
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"
)

// Leitor independente da Fase 3: só encoding/json e crypto, sem o pacote historico. Lê o JSONL bruto e guarda o
// mínimo para contar (nunca título, link nem metadados).

const (
	f3Campos   = 15
	f3SufFuso  = " (America/Sao_Paulo)"
	f3Layout   = "01/02/2006 03:04 PM"
	f3SemValor = "não retornado pela origem."
)

// f3Linha é uma linha lida: os rótulos das dimensões e a situação do responsável e do prazo.
type f3Linha struct {
	id                           string
	espaco, pasta, lista, status *string
	responsaveis                 []string // rótulos das pessoas, sem repetição
	respNulo                     bool
	prazoTexto                   *string
	prazo                        *time.Time // nil: sem data lida
}

// f3Bruto é o resultado do bloco 1.
type f3Bruto struct {
	bytes                       int
	md5, sha256                 string
	linhas, ilegiveis, foraDe15 int
	ids                         map[string]int
	regs                        []f3Linha
}

func (b f3Bruto) duplicados() int {
	d := 0
	for _, n := range b.ids {
		d += n - 1
	}
	return d
}

func f3LerBruto(dados []byte) f3Bruto {
	m, s := md5.Sum(dados), sha256.Sum256(dados) //nolint:gosec // ver o import
	b := f3Bruto{bytes: len(dados), md5: hex.EncodeToString(m[:]), sha256: hex.EncodeToString(s[:]), ids: map[string]int{}}
	linhas := bytes.Split(dados, []byte("\n"))
	if n := len(linhas); n > 0 && len(bytes.TrimSpace(linhas[n-1])) == 0 {
		linhas = linhas[:n-1] // a quebra final não é linha
	}
	for _, l := range linhas {
		b.linhas++
		r, campos, ok := f3LerLinha(bytes.TrimSuffix(l, []byte("\r")))
		if !ok {
			b.ilegiveis++
			continue
		}
		if campos != f3Campos {
			b.foraDe15++
		}
		b.ids[r.id]++
		b.regs = append(b.regs, r)
	}
	f3IdentificarPessoas(b.regs) // responsável por pessoa, não por grafia (fase3_pessoas_test.go)
	return b
}

func f3LerLinha(l []byte) (f3Linha, int, bool) {
	var obj map[string]json.RawMessage
	if json.Unmarshal(l, &obj) != nil || obj == nil {
		return f3Linha{}, 0, false
	}
	var r f3Linha
	if json.Unmarshal(obj["clickup_id"], &r.id) != nil || r.id == "" {
		return f3Linha{}, len(obj), false
	}
	textos := map[string]**string{"espaco": &r.espaco, "pasta": &r.pasta, "lista": &r.lista,
		"status_historico": &r.status, "prazo_historico": &r.prazoTexto}
	for k, dst := range textos {
		if v, ok := obj[k]; ok && json.Unmarshal(v, dst) != nil {
			return f3Linha{}, len(obj), false
		}
	}
	var resp []string
	if v, ok := obj["responsaveis_historicos"]; ok && json.Unmarshal(v, &resp) != nil {
		return f3Linha{}, len(obj), false
	}
	r.respNulo = resp == nil
	vistos := map[string]bool{}
	for _, n := range resp {
		if !vistos[n] {
			vistos[n] = true
			r.responsaveis = append(r.responsaveis, n)
		}
	}
	r.prazo = f3Data(r.prazoTexto)
	return r, len(obj), true
}

var f3Fuso = func() *time.Location {
	l, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.FixedZone("America/Sao_Paulo", -3*60*60)
	}
	return l
}()

// f3Data lê "MM/DD/AAAA hh:mm AM/PM (America/Sao_Paulo)"; qualquer outra coisa não é data.
func f3Data(t *string) *time.Time {
	if t == nil || *t == f3SemValor {
		return nil
	}
	resto, ok := strings.CutSuffix(*t, f3SufFuso)
	if !ok {
		return nil
	}
	d, err := time.ParseInLocation(f3Layout, resto, f3Fuso)
	if err != nil {
		return nil
	}
	return &d
}

// Chaves dos grupos sem valor: o rótulo técnico prefixado, que nunca coincide com um valor do arquivo.
const (
	f3Nulo   = "\x00(nulo)"
	f3Vazia  = "\x00(lista vazia)"
	f3NaoDat = "\x00(sem data válida)"
)

// f3Agrupar conta IDs distintos por grupo da dimensão (nomes do agruparPor do contrato).
func f3Agrupar(regs []f3Linha, por string) map[string]int {
	out := map[string]int{}
	vistos := map[string]bool{}
	for _, r := range regs {
		if vistos[r.id] {
			continue
		}
		vistos[r.id] = true
		for _, k := range f3Chaves(r, por) {
			out[k]++
		}
	}
	return out
}

func f3Chaves(r f3Linha, por string) []string {
	txt := map[string]*string{"espaco": r.espaco, "pasta": r.pasta, "lista": r.lista, "status": r.status}
	if v, ok := txt[por]; ok {
		if v == nil {
			return []string{f3Nulo}
		}
		return []string{*v}
	}
	switch por {
	case "responsavel":
		if r.respNulo {
			return []string{f3Nulo}
		}
		if len(r.responsaveis) == 0 {
			return []string{f3Vazia}
		}
		return r.responsaveis
	case "mes_prazo":
		switch {
		case r.prazo != nil:
			return []string{r.prazo.In(f3Fuso).Format("2006-01")}
		case r.prazoTexto == nil:
			return []string{f3Nulo}
		}
		return []string{f3NaoDat}
	case "situacao_prazo":
		switch {
		case r.prazo != nil:
			return []string{"valido"}
		case r.prazoTexto == nil:
			return []string{"nulo"}
		}
		return []string{"texto_nao_data"}
	}
	return nil
}
