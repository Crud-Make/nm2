package clickupteste

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
)

// Entrada é a tarefa entrando num status, com a data em ms, no tempo em status do ClickUp falso.
type Entrada struct {
	Status string
	Ms     int64
}

// historicoDeStatus é o "Total time in Status" do ClickUp falso, embutido no Servidor.
type historicoDeStatus struct {
	trava     sync.Mutex
	passagens map[string][]Entrada
	recusa    int
}

// PassouPor troca o status_history da tarefa, na ordem dada; sem entrada nenhuma, ela vem sem histórico. Sem chamar, a
// tarefa está no status dela desde a criação.
func (h *historicoDeStatus) PassouPor(tarefa string, entradas ...Entrada) {
	h.trava.Lock()
	defer h.trava.Unlock()
	if h.passagens == nil {
		h.passagens = map[string][]Entrada{}
	}
	h.passagens[tarefa] = entradas
}

// SemHistorico desliga o recurso: as duas rotas respondem com status, ou com um objeto vazio se for 200; 0 liga de novo. A
// documentação não diz qual é a resposta de verdade, então o teste passa por várias.
func (h *historicoDeStatus) SemHistorico(status int) {
	h.trava.Lock()
	defer h.trava.Unlock()
	h.recusa = status
}

func (h *historicoDeStatus) da(tarefa string) (entradas []Entrada, trocada bool, recusa int) {
	h.trava.Lock()
	defer h.trava.Unlock()
	entradas, trocada = h.passagens[tarefa]
	return entradas, trocada, h.recusa
}

// tempoEmStatus responde as duas rotas, no formato de developer.clickup.com/reference/getbulktaskstimeinstatus: a de uma
// tarefa traz o objeto dela, a do lote um por id. O lote de uma só ou de mais de 100 derruba o teste, como a documentação
// não deixa.
func tempoEmStatus(s *Servidor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.recusou(w, r) {
			return
		}
		_, _, recusa := s.da("")
		if recusa != 0 && recusa != http.StatusOK {
			escreverFalha(w, falha{status: recusa})
			return
		}
		saida := map[string]any{}
		switch ids := r.URL.Query()["task_ids"]; {
		case recusa != 0:
		case r.PathValue("id") != "":
			saida = statusDaTarefa(s, r.PathValue("id"))
		case len(ids) < 2 || len(ids) > 100:
			panic("clickupteste: bulk_time_in_status com " + strconv.Itoa(len(ids)) + " tarefas")
		default:
			for _, id := range ids {
				saida[id] = statusDaTarefa(s, id)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(saida)
	}
}

// statusDaTarefa monta o current_status e o status_history. O atual sai 1 ms depois do mesmo no histórico, como no exemplo
// da documentação.
func statusDaTarefa(s *Servidor, id string) map[string]any {
	entradas, trocada, _ := s.da(id)
	if t, _ := acharTarefa(s, id); !trocada && t != nil {
		texto, _ := t["date_created"].(string) // o teste pode tirá-la
		criada, _ := strconv.ParseInt(texto, 10, 64)
		entradas = []Entrada{{Status: t["status"].(map[string]any)["status"].(string), Ms: criada}}
	}
	if len(entradas) == 0 {
		return map[string]any{"current_status": nil, "status_history": []any{}}
	}
	item := func(e Entrada, i int) map[string]any {
		return map[string]any{"status": e.Status, "color": "#d3d3d3", "type": "custom", "orderindex": i,
			"total_time": map[string]any{"by_minute": 60, "since": strconv.FormatInt(e.Ms, 10)}}
	}
	historico, atual := []any{}, entradas[0]
	for i, e := range entradas {
		historico = append(historico, item(e, i))
		if e.Ms > atual.Ms {
			atual = e
		}
	}
	return map[string]any{"current_status": item(Entrada{atual.Status, atual.Ms + 1}, 0), "status_history": historico}
}
