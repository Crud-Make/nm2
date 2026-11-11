package automacao

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

var resultadosListaveis = []string{"sucesso", resultadoParcial, "falhou", resultadoAguardando, "pulada"}

type acaoExecutadaJSON struct {
	Tipo   string `json:"tipo"`
	Status string `json:"status"`
	Motivo string `json:"motivo,omitempty"`
	Frase  string `json:"frase"`
}

type execucaoJSON struct {
	ID          string              `json:"id"`
	RegraID     string              `json:"regraId"`
	RegraNome   string              `json:"regraNome"`
	ConversaID  string              `json:"conversaId,omitempty"`
	AlvoTipo    string              `json:"alvoTipo"`
	TarefaID    string              `json:"tarefaId,omitempty"`
	Resultado   string              `json:"resultado"`
	CriadaEm    time.Time           `json:"criadaEm"`
	AguardarAte *time.Time          `json:"aguardarAte,omitempty"`
	Acoes       []acaoExecutadaJSON `json:"acoes"`
}

func execucaoParaJSON(e Execucao) execucaoJSON {
	j := execucaoJSON{
		ID: e.ID.String(), RegraID: e.RegraID.String(), RegraNome: e.RegraNome, AlvoTipo: string(e.AlvoTipo),
		Resultado: e.Resultado, CriadaEm: e.CriadaEm, Acoes: make([]acaoExecutadaJSON, len(e.Acoes)),
	}
	if e.ConversaID.Valid {
		j.ConversaID = e.ConversaID.String()
	}
	if e.TarefaID.Valid {
		j.TarefaID = e.TarefaID.String()
	}
	if !e.AguardarAte.IsZero() {
		j.AguardarAte = &e.AguardarAte
	}
	for i, a := range e.Acoes {
		j.Acoes[i] = acaoExecutadaJSON{Tipo: a.Tipo, Status: a.Status, Motivo: a.Motivo, Frase: frase(a.Status, a.Motivo)}
	}
	return j
}

// lerFiltro confere os parâmetros; o cursor é "<unix nano>_<id>" da última linha da página anterior.
func lerFiltro(r *http.Request) (FiltroExecucoes, bool) {
	q := r.URL.Query()
	f := FiltroExecucoes{Resultado: q.Get("resultado")}
	if s := q.Get("regraId"); s != "" && f.RegraID.Scan(s) != nil {
		return f, false
	}
	if f.Resultado != "" && !slices.Contains(resultadosListaveis, f.Resultado) {
		return f, false
	}
	if c := q.Get("cursor"); c != "" {
		nano, id, ok := strings.Cut(c, "_")
		n, err := strconv.ParseInt(nano, 10, 64)
		if !ok || err != nil || f.CursorID.Scan(id) != nil {
			return f, false
		}
		f.CursorEm = time.Unix(0, n)
	}
	return f, true
}

func cursorDe(e Execucao) string {
	return strconv.FormatInt(e.CriadaEm.UnixNano(), 10) + "_" + e.ID.String()
}

func (m *Modulo) execucoesHTTP(w http.ResponseWriter, r *http.Request) {
	f, ok := lerFiltro(r)
	if !ok {
		sessao.Problema(w, http.StatusBadRequest, "filtro invalido")
		return
	}
	tenant, _ := quem(r)
	itens, mais, err := m.ListarExecucoes(r.Context(), tenant, f)
	if err != nil {
		falhar(w, r, "execuções", err)
		return
	}
	saida := make([]execucaoJSON, len(itens))
	for i, e := range itens {
		saida[i] = execucaoParaJSON(e)
	}
	corpo := map[string]any{"itens": saida}
	if mais {
		corpo["proximoCursor"] = cursorDe(itens[len(itens)-1])
	}
	responder(w, http.StatusOK, corpo)
}
