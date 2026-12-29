package tempo

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// bomUTF8 faz o Excel em pt-BR abrir o CSV como UTF-8 (decisão 024).
const bomUTF8 = "\ufeff"

// folhaCSV escreve a folha em CSV UTF-8 com BOM e ';': uma linha por tarefa, os dias em horas (h:mm), o total, e no
// fim os totais por dia e o faturável. Cada célula vai protegida contra fórmula (decisão 024).
func folhaCSV(f FolhaDeHoras) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(bomUTF8)
	w := csv.NewWriter(&b)
	w.Comma, w.UseCRLF = ';', true
	registros := [][]string{append(append([]string{"Tarefa"}, diasDoCabecalho(f.Dias)...), "Total")}
	for _, l := range f.Linhas {
		registros = append(registros, linhaCSV(l.Tarefa.Descricao, l.SegundosPorDia, l.TotalSeg))
	}
	registros = append(registros, linhaCSV("Total", f.TotaisPorDia, f.TotalSeg))
	faturavel := make([]string, len(f.Dias)+2)
	faturavel[0], faturavel[len(faturavel)-1] = "Faturável", horas(f.TotalFaturavelSeg)
	registros = append(registros, faturavel)
	for _, r := range registros {
		if err := w.Write(protegerCelulas(r)); err != nil {
			return nil, fmt.Errorf("escrever folha: %w", err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("fechar folha: %w", err)
	}
	return b.Bytes(), nil
}

func diasDoCabecalho(dias []string) []string {
	out := make([]string, 0, len(dias))
	for _, d := range dias {
		if t, err := time.Parse(time.DateOnly, d); err == nil {
			d = t.Format("02/01/2006")
		}
		out = append(out, d)
	}
	return out
}

func linhaCSV(nome string, porDia []int64, total int64) []string {
	r := []string{nome}
	for _, s := range porDia {
		r = append(r, horas(s))
	}
	return append(r, horas(total))
}

// horas escreve os segundos como h:mm (o minuto incompleto não conta).
func horas(seg int64) string {
	return fmt.Sprintf("%d:%02d", seg/3600, seg%3600/60)
}

// protegerCelulas põe ' na frente da célula que começa com =, +, -, @, tab ou CR (injeção de fórmula, decisão 024).
func protegerCelulas(celulas []string) []string {
	for i, c := range celulas {
		if c != "" && strings.ContainsRune("=+-@\t\r", rune(c[0])) {
			celulas[i] = "'" + c
		}
	}
	return celulas
}

func exportarFolhaHTTP(b tarefa.Banco, d tarefa.Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, dia, ok := pedidoDaFolha(r)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Pessoa ou semana inválida")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		f, err := VerFolha(r.Context(), b, d, quem, u, dia)
		var arquivo []byte
		if err == nil {
			arquivo, err = folhaCSV(f)
		}
		if err != nil {
			falharTempo(w, r, "exportar folha", err)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="folha-de-horas-`+f.Semana+`.csv"`)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(arquivo) // o cliente que caiu no meio não tem a quem avisar
	}
}
