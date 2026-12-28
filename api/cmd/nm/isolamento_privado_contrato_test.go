package main

import (
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

// parametroDoContrato é o parâmetro de caminho ou de query que a varredura preenche.
type parametroDoContrato struct {
	Ref      string `yaml:"$ref"`
	Name     string `yaml:"name"`
	In       string `yaml:"in"`
	Required bool   `yaml:"required"`
	Schema   struct {
		Ref    string `yaml:"$ref"`
		Type   any    `yaml:"type"`
		Format string `yaml:"format"`
		Enum   []any  `yaml:"enum"`
	} `yaml:"schema"`
}

// operacaoDoContrato é uma rota do inventário com os parâmetros já resolvidos.
type operacaoDoContrato struct {
	Metodo, Caminho string
	Parametros      []parametroDoContrato
	TemCorpo        bool
}

func (o operacaoDoContrato) nome() string { return o.Metodo + " " + o.Caminho }

// operacoesDoContrato lê o inventário: rota nova entra na varredura sozinha.
func operacoesDoContrato(t *testing.T) []operacaoDoContrato {
	t.Helper()
	bruto, err := os.ReadFile("../../../contrato/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths      map[string]map[string]yaml.Node `yaml:"paths"`
		Components struct {
			Parameters map[string]parametroDoContrato `yaml:"parameters"`
			Schemas    map[string]struct {
				Enum []any `yaml:"enum"`
			} `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(bruto, &doc); err != nil {
		t.Fatal(err)
	}
	resolver := func(ps []parametroDoContrato) []parametroDoContrato {
		for i, p := range ps {
			if p.Ref != "" {
				ps[i] = doc.Components.Parameters[p.Ref[strings.LastIndex(p.Ref, "/")+1:]]
			}
			if r := ps[i].Schema.Ref; r != "" {
				ps[i].Schema.Enum = doc.Components.Schemas[r[strings.LastIndex(r, "/")+1:]].Enum
			}
			if ps[i].Name == "" {
				t.Fatalf("parâmetro não resolvido: %+v", p)
			}
		}
		return ps
	}
	var ops []operacaoDoContrato
	for caminho, itens := range doc.Paths {
		var comuns []parametroDoContrato
		if no, ok := itens["parameters"]; ok {
			if err := no.Decode(&comuns); err != nil {
				t.Fatalf("%s: %v", caminho, err)
			}
		}
		for metodo, no := range itens {
			if !slices.Contains([]string{"get", "post", "put", "patch", "delete"}, metodo) {
				continue
			}
			var op struct {
				Parameters  []parametroDoContrato `yaml:"parameters"`
				RequestBody yaml.Node             `yaml:"requestBody"`
			}
			if err := no.Decode(&op); err != nil {
				t.Fatalf("%s %s: %v", metodo, caminho, err)
			}
			ops = append(ops, operacaoDoContrato{strings.ToUpper(metodo), caminho, resolver(slices.Concat(comuns, op.Parameters)), !op.RequestBody.IsZero()})
		}
	}
	slices.SortFunc(ops, func(a, b operacaoDoContrato) int { return strings.Compare(a.nome(), b.nome()) })
	return ops
}

// caminhos preenche os parâmetros do caminho; {id} recebe os ids do segmento anterior e, no segmento que o cenário não
// cria, a tarefa, a lista e o espaço privados (a rota nova que receba um deles não escapa).
func (c *cenarioIsolado) caminhos(op operacaoDoContrato, ids map[string][]string) []string {
	feitos := []string{""}
	for parte := range strings.SplitSeq(strings.TrimPrefix(op.Caminho, "/"), "/") {
		var novos []string
		for _, f := range feitos {
			anterior := f[strings.LastIndex(f, "/")+1:]
			for _, v := range c.valoresDoCaminho(op, parte, anterior, ids) {
				novos = append(novos, f+"/"+v)
			}
		}
		feitos = novos
	}
	return feitos
}

func (c *cenarioIsolado) valoresDoCaminho(op operacaoDoContrato, parte, anterior string, ids map[string][]string) []string {
	nome, ehParametro := strings.CutPrefix(parte, "{")
	if !ehParametro {
		return []string{parte}
	}
	nome = strings.TrimSuffix(nome, "}")
	for _, p := range op.Parametros {
		if p.In == "path" && p.Name == nome && len(p.Schema.Enum) > 0 {
			return textos(p.Schema.Enum)
		}
	}
	switch {
	case len(ids[anterior]) > 0:
		return ids[anterior]
	case nome == "numero":
		return []string{"1"}
	case nome == "campoId":
		return c.alvo["campos"]
	case nome == "emoji":
		return []string{url.PathEscape("👍")}
	}
	return []string{c.alvo["tarefas"][0], c.alvo["listas"][0], c.alvo["espacos"][0]}
}

// consultas devolve as queries da rota: os obrigatórios em toda combinação e, por cima, cada opcional sozinho.
func (c *cenarioIsolado) consultas(op operacaoDoContrato) []string {
	bases := []url.Values{{}}
	for _, p := range op.Parametros {
		if p.In != "query" || !p.Required {
			continue
		}
		var novas []url.Values
		for _, b := range bases {
			for _, v := range c.valoresDaQuery(p) {
				novas = append(novas, com(b, p.Name, v))
			}
		}
		bases = novas
	}
	todas := slices.Clone(bases)
	for _, p := range op.Parametros {
		if p.In != "query" || p.Required {
			continue
		}
		for _, b := range bases {
			for _, v := range c.valoresDaQuery(p) {
				todas = append(todas, com(b, p.Name, v))
			}
		}
	}
	saida := make([]string, len(todas))
	for i, v := range todas {
		saida[i] = v.Encode()
	}
	return saida
}

func com(v url.Values, nome, valor string) url.Values {
	n := url.Values{nome: {valor}}
	for k, x := range v {
		n[k] = x
	}
	return n
}

// valoresDaQuery escolhe pelo tipo e pelo nome; cursor, limite e afins opcionais ficam de fora (nenhum valor inventado serve).
func (c *cenarioIsolado) valoresDaQuery(p parametroDoContrato) []string {
	if len(p.Schema.Enum) > 0 {
		return textos(p.Schema.Enum)
	}
	nome := strings.ToLower(p.Name)
	agora := time.Now()
	switch {
	case nome == "q" || nome == "busca" || nome == "objeto":
		return []string{c.termo()}
	case nome == "donoid":
		return slices.Concat(c.alvo["espacos"], c.alvo["pastas"], c.alvo["listas"], c.ids["listas"][:1])
	case nome == "mes":
		return []string{agora.Format("2006-01")}
	case fmt.Sprint(p.Schema.Type) == "boolean":
		return []string{"true"}
	case p.Schema.Format == "date":
		// a segunda-feira vale para "semana" e "inicio"; a passada pega o lançamento de uma hora atrás na virada da semana
		segunda := agora.AddDate(0, 0, -((int(agora.Weekday()) + 6) % 7))
		return []string{segunda.Format(time.DateOnly), segunda.AddDate(0, 0, -7).Format(time.DateOnly)}
	case p.Schema.Format == "date-time":
		if strings.HasPrefix(nome, "ate") || nome == "antesde" {
			agora = agora.AddDate(0, 0, 60)
		}
		return []string{agora.AddDate(0, 0, -30).UTC().Format(time.RFC3339)}
	}
	for prefixo, segmento := range map[string]string{"cliente": "clientes", "processo": "processos", "contato": "contatos",
		"audiencia": "audiencias", "responsavel": "usuarios", "usuario": "usuarios", "advogado": "usuarios"} {
		if strings.HasPrefix(nome, prefixo) {
			return c.ids[segmento]
		}
	}
	if p.Required {
		return []string{c.termo()}
	}
	return nil
}

func textos(vs []any) []string {
	r := make([]string, len(vs))
	for i, v := range vs {
		r[i] = fmt.Sprint(v)
	}
	return r
}
