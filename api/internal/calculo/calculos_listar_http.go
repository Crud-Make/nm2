package calculo

import (
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// calculoResumo é o esquema CalculoResumo.
type calculoResumo struct {
	ID         pgtype.UUID `json:"id"`
	Tipo       string      `json:"tipo"`
	Titulo     string      `json:"titulo"`
	ProcessoID pgtype.UUID `json:"processoId"`
	ClienteID  pgtype.UUID `json:"clienteId"`
	Destaque   *destaque   `json:"destaque"`
	Origem     string      `json:"origem"`
	CriadoEm   time.Time   `json:"criadoEm"`
}

type destaque struct {
	Rotulo string `json:"rotulo"`
	Valor  string `json:"valor"`
	Tipo   string `json:"tipo"`
}

// listarCalculosHTTP é o listarCalculos; filtro que não é UUID ou limite fora de 1 a 100 é 400.
func listarCalculosHTTP(s *Servico) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, ok := filtroDaURL(r)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "filtro invalido")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		calculos, err := s.Listar(r.Context(), quem, f)
		if err != nil {
			responderErroDoCalculo(w, r, err)
			return
		}
		itens := make([]calculoResumo, 0, len(calculos))
		for _, c := range calculos {
			itens = append(itens, resumoDo(c))
		}
		responderCom(w, http.StatusOK, "application/json", map[string]any{"itens": itens})
	}
}

func filtroDaURL(r *http.Request) (motor.Filtro, bool) {
	q := r.URL.Query()
	var f motor.Filtro
	if v := q.Get("processoId"); v != "" && f.ProcessoID.Scan(v) != nil {
		return f, false
	}
	if v := q.Get("clienteId"); v != "" && f.ClienteID.Scan(v) != nil {
		return f, false
	}
	if v := q.Get("limite"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > limiteMaximo {
			return f, false
		}
		f.Limite = n
	}
	return f, true
}

// resumoDo tira do resultado o título e o item marcado como destaque (o valor principal).
func resumoDo(c motor.Calculo) calculoResumo {
	r := calculoResumo{ID: c.ID, Tipo: c.Tipo, Titulo: c.Resultado.Titulo, ProcessoID: c.ProcessoID, ClienteID: c.ClienteID,
		Origem: c.Origem, CriadoEm: c.CriadoEm}
	for _, item := range c.Resultado.Resumo {
		if item.Destaque {
			r.Destaque = &destaque{Rotulo: item.Rotulo, Valor: item.Valor, Tipo: item.Tipo}
			break
		}
	}
	return r
}
