package clickupteste

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// troca é uma mudança de texto no corpo de uma fixture.
type troca struct{ de, para string }

// Trocar muda o que o ClickUp falso devolve daqui para a frente: na fixture (ex.: tasks_9102_0.json, spaces_9001.json),
// a primeira ocorrência de de vira para. Vale também para a rota sem arquivo, sobre o corpo vazio dela.
func (s *Servidor) Trocar(fixture, de, para string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.trocas == nil {
		s.trocas = map[string][]troca{}
	}
	s.trocas[fixture] = append(s.trocas[fixture], troca{de, para})
}

// trocar aplica as mudanças da fixture; a que não casa derruba o teste, em vez de não mudar nada em silêncio.
func (s *Servidor) trocar(nome string, corpo []byte) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	texto := string(corpo)
	for _, t := range s.trocas[nome] {
		if !strings.Contains(texto, t.de) {
			panic("clickupteste: " + nome + " não tem " + t.de)
		}
		texto = strings.Replace(texto, t.de, t.para, 1)
	}
	return []byte(texto)
}

// soMudadas anota o date_updated_gt e, com ele, só deixa as tarefas atualizadas depois, como o ClickUp.
func (s *Servidor) soMudadas(corpo []byte, desde string) []byte {
	s.mu.Lock()
	s.mudadasDesde = append(s.mudadasDesde, desde)
	s.mu.Unlock()
	if desde == "" {
		return corpo
	}
	limite, _ := strconv.ParseInt(desde, 10, 64)
	var pagina struct {
		Tasks    []json.RawMessage `json:"tasks"`
		LastPage bool              `json:"last_page"`
	}
	if err := json.Unmarshal(corpo, &pagina); err != nil {
		panic(err)
	}
	pagina.Tasks = slices.DeleteFunc(pagina.Tasks, func(b json.RawMessage) bool {
		var t struct {
			Atualizada string `json:"date_updated"`
		}
		_ = json.Unmarshal(b, &t)
		ms, _ := strconv.ParseInt(t.Atualizada, 10, 64)
		return ms <= limite
	})
	saida, _ := json.Marshal(pagina)
	return saida
}

// semAnexos tira os anexos da listagem: o ClickUp só os devolve em GET /task/{id} (docs/referencia/clickup/tarefas.md).
func semAnexos(corpo []byte) []byte {
	var pagina struct {
		Tasks    []map[string]json.RawMessage `json:"tasks"`
		LastPage bool                         `json:"last_page"`
	}
	if err := json.Unmarshal(corpo, &pagina); err != nil {
		panic(err)
	}
	for _, t := range pagina.Tasks {
		delete(t, "attachments")
	}
	saida, _ := json.Marshal(pagina)
	return saida
}

// soDeOrigem tira as tarefas que têm outra lista de origem: sem include_timl o ClickUp não as devolve.
func soDeOrigem(corpo []byte, lista string) []byte {
	var pagina struct {
		Tasks    []map[string]any `json:"tasks"`
		LastPage bool             `json:"last_page"`
	}
	if err := json.Unmarshal(corpo, &pagina); err != nil {
		panic(err)
	}
	pagina.Tasks = slices.DeleteFunc(pagina.Tasks, func(t map[string]any) bool { return !deOrigem(t, lista) })
	saida, _ := json.Marshal(pagina)
	return saida
}

// deOrigem diz se a lista é a de origem da tarefa; a que não diz a lista é.
func deOrigem(t map[string]any, lista string) bool {
	l, ok := t["list"].(map[string]any)
	return !ok || l["id"] == lista
}

// MudadasDesde devolve e esquece o date_updated_gt ("" = sem filtro) de cada pedido a /list/{id}/task, na ordem.
func (s *Servidor) MudadasDesde() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.mudadasDesde
	s.mudadasDesde = nil
	return r
}
