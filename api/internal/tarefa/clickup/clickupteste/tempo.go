package clickupteste

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

// DonoDoToken é o usuário do token falso: sem assignee, /time_entries só devolve os lançamentos dele, como o ClickUp.
const DonoDoToken = "101"

// lancamentoFixture é o mínimo de uma time entry da fixture para filtrar como o ClickUp.
type lancamentoFixture struct {
	Inicio  json.Number `json:"start"`
	Usuario struct {
		ID json.Number `json:"id"`
	} `json:"user"`
}

// rotaTempo diz se o caminho é /team/{id}/time_entries.
func rotaTempo(caminho string) bool {
	partes := strings.Split(strings.Trim(caminho, "/"), "/")
	return len(partes) == 3 && partes[0] == "team" && partes[2] == "time_entries"
}

// tempo responde /team/{id}/time_entries com os lançamentos de time_entries_{id}.json que começam entre start_date e
// end_date (ms, inclusive) e são das pessoas de assignee (sem ele, só do DonoDoToken).
func (s *Servidor) tempo(w http.ResponseWriter, r *http.Request) {
	id := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v2"), "/"), "/")[1]
	var arquivo struct {
		Data []json.RawMessage `json:"data"`
	}
	nome := "time_entries_" + id + ".json"
	if corpo, err := fs.ReadFile(fixtures, "fixtures/"+nome); err == nil {
		if err := json.Unmarshal(s.trocar(nome, corpo), &arquivo); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	consulta := r.URL.Query()
	de, _ := strconv.ParseInt(consulta.Get("start_date"), 10, 64)
	ate, _ := strconv.ParseInt(consulta.Get("end_date"), 10, 64)
	pessoas := []string{DonoDoToken}
	if a := consulta.Get("assignee"); a != "" {
		pessoas = strings.Split(a, ",")
	}
	s.mu.Lock()
	s.assignees = append(s.assignees, consulta.Get("assignee"))
	s.mu.Unlock()
	saida := []json.RawMessage{}
	for _, bruto := range arquivo.Data {
		var l lancamentoFixture
		if json.Unmarshal(bruto, &l) != nil {
			continue
		}
		inicio, _ := l.Inicio.Int64()
		if inicio >= de && inicio <= ate && slices.Contains(pessoas, l.Usuario.ID.String()) {
			saida = append(saida, bruto)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"data": saida})
}

// Assignees devolve o parâmetro assignee de cada pedido a /time_entries, na ordem.
func (s *Servidor) Assignees() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.assignees)
}
