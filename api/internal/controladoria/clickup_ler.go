package controladoria

import (
	"regexp"
	"strings"
	"time"
)

// RegistroClickUp é uma tarefa lida do Markdown exportado do ClickUp (spec 077, item 3).
type RegistroClickUp struct {
	ID          string
	Titulo      string
	Status      string // pendente, em_andamento ou concluida (045)
	Prioridade  string
	Prazo       *time.Time
	Descricao   string
	Comentarios []string
}

var (
	reRegistro = regexp.MustCompile(`<!--\s*registro-clickup:([A-Za-z0-9_-]+)\s*-->`)
	reCampo    = regexp.MustCompile(`^\*\*([^*]+):\*\*\s*(.*)$`)
	// reCNJ acha o número único do processo (NNNNNNN-DD.AAAA.J.TR.OOOO), com ou sem pontuação.
	reCNJ = regexp.MustCompile(`\b\d{7}-?\d{2}\.?\d{4}\.?\d\.?\d{2}\.?\d{4}\b`)
)

// LerClickUp separa o Markdown nos registros; texto sem marcador devolve nada.
func LerClickUp(md string) []RegistroClickUp {
	locs := reRegistro.FindAllStringSubmatchIndex(md, -1)
	regs := make([]RegistroClickUp, 0, len(locs))
	for i, l := range locs {
		fim := len(md)
		if i+1 < len(locs) {
			fim = locs[i+1][0]
		}
		regs = append(regs, lerRegistro(md[l[2]:l[3]], md[l[1]:fim]))
	}
	return regs
}

func lerRegistro(id, bloco string) RegistroClickUp {
	r := RegistroClickUp{ID: id, Status: "pendente", Prioridade: "media"}
	linhas := strings.Split(bloco, "\n")
	for i := 0; i < len(linhas); i++ {
		l := strings.TrimSpace(linhas[i])
		switch {
		case r.Titulo == "" && strings.HasPrefix(l, "#"):
			r.Titulo = strings.TrimSpace(strings.TrimLeft(l, "#"))
		case l == "**Descrição original**":
			r.Descricao, i = blocoDeCodigo(linhas, i+1)
		case strings.HasPrefix(l, "Comentário ·"):
			var c string
			if c, i = blocoDeCodigo(linhas, i+1); c != "" {
				r.Comentarios = append(r.Comentarios, c)
			}
		default:
			if m := reCampo.FindStringSubmatch(l); m != nil {
				r.campo(m[1], strings.TrimSpace(m[2]))
			}
		}
	}
	if r.Titulo == "" {
		r.Titulo = "Tarefa do ClickUp " + id
	}
	return r
}

func (r *RegistroClickUp) campo(nome, valor string) {
	switch nome {
	case "Status":
		r.Status = statusClickUp(strings.ToLower(valor))
	case "Prioridade":
		r.Prioridade = map[string]string{"urgent": "urgente", "high": "alta", "low": "baixa"}[strings.ToLower(valor)]
		if r.Prioridade == "" {
			r.Prioridade = "media"
		}
	case "Prazo":
		for _, f := range []string{time.RFC3339, "2006-01-02 15:04", "2006-01-02", "02/01/2006"} {
			if t, err := time.Parse(f, valor); err == nil {
				r.Prazo = &t
				return
			}
		}
	}
}

func statusClickUp(s string) string {
	switch {
	case s == "complete" || s == "closed" || s == "done" || strings.Contains(s, "conclu"):
		return "concluida"
	case strings.Contains(s, "progress") || strings.Contains(s, "andamento"):
		return "em_andamento"
	}
	return "pendente"
}

// blocoDeCodigo lê o primeiro bloco ``` a partir de i; devolve o texto e a linha do fecho. HTML vazio vira "".
func blocoDeCodigo(linhas []string, i int) (string, int) {
	for ; i < len(linhas) && !strings.HasPrefix(strings.TrimSpace(linhas[i]), "```"); i++ {
		if strings.TrimSpace(linhas[i]) != "" {
			return "", i - 1
		}
	}
	var b []string
	for i++; i < len(linhas) && !strings.HasPrefix(strings.TrimSpace(linhas[i]), "```"); i++ {
		b = append(b, linhas[i])
	}
	t := strings.TrimSpace(strings.Join(b, "\n"))
	if t == "<p><br/></p>" {
		t = ""
	}
	return t, i
}

// CNJsDoTexto devolve os números de processo do texto, só dígitos, sem repetir.
func CNJsDoTexto(texto string) []string {
	visto := map[string]bool{}
	var out []string
	for _, c := range reCNJ.FindAllString(texto, -1) {
		d := strings.NewReplacer("-", "", ".", "").Replace(c)
		if !visto[d] {
			visto[d] = true
			out = append(out, d)
		}
	}
	return out
}
