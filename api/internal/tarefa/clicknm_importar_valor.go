package tarefa

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
)

// Valor de campo do ClickUp para o JSON do valor no NM (tabela "Tipos e valor" da 055-C). O resultado ainda passa
// pela conferência da 055-C (valorConferido) antes de gravar.

// idsImportados resolve os ids do ClickUp que o valor cita: opções, pessoas (pelo e-mail), tarefas e anexos.
type idsImportados struct {
	opcoes  map[string]string
	equipe  map[string]pgtype.UUID
	tarefas map[string]pgtype.UUID
	anexos  map[string]pgtype.UUID
}

type converterValor func(c clickup.Campo, ids idsImportados) (any, bool)

var conversoresClickUp = map[string]converterValor{
	"short_text": textoImportado, "text": textoImportado, "email": textoImportado, "url": textoImportado,
	"phone": telefoneDoValor, "number": numeroImportado, "currency": moedaDoValor, "date": dataImportada,
	"drop_down": opcaoDoValor, "labels": etiquetasDoValor, "checkbox": caixaDoValor, "users": pessoasDoValor,
	"attachment": anexosDoValor, "emoji": avaliacaoDoValor, "manual_progress": progressoDoValor,
	"location": localDoValor, "tasks": tarefasDoValor, "formula": textoImportado,
}

// valorDoClickUp devolve o JSON a conferir; nil com ok = nada a gravar (vazio, ou referências que não vieram).
func valorDoClickUp(c clickup.Campo, ids idsImportados) ([]byte, bool) {
	if ehNulo(c.Valor) {
		return nil, true
	}
	conv, ok := conversoresClickUp[c.Tipo]
	if !ok {
		return nil, false
	}
	v, ok := conv(c, ids)
	if !ok || v == nil {
		return nil, ok
	}
	b, err := json.Marshal(v)
	return b, err == nil
}

// numeroDe lê número ou texto numérico.
func numeroDe(bruto []byte) (float64, bool) {
	var n clickup.Numero
	if json.Unmarshal(bruto, &n) != nil {
		return 0, false
	}
	return float64(n), true
}

// textoImportado aceita texto ou número (a fórmula que virou texto guarda o último valor).
func textoImportado(c clickup.Campo, _ idsImportados) (any, bool) {
	var s string
	if json.Unmarshal(c.Valor, &s) == nil {
		return strings.TrimSpace(s), true
	}
	f, ok := numeroDe(c.Valor)
	return strconv.FormatFloat(f, 'f', -1, 64), ok
}

// limiteDoValor é o máximo de caracteres do campo de texto (o mesmo de conferidores): o maior entra cortado, e não recusado.
var limiteDoValor = map[string]int{TipoCampoTexto: 2000, TipoCampoTextoLongo: 100000}

// valorCabido corta o JSON de texto no limite; sem limite, devolve o que recebeu.
func valorCabido(valor []byte, limite int) []byte {
	var s string
	if limite == 0 || json.Unmarshal(valor, &s) != nil {
		return valor
	}
	s, _ = CortarRunas(s, limite)
	b, _ := json.Marshal(s) // texto sempre vira JSON
	return b
}

// telefoneDoValor tira espaço, traço e parêntese do "+55 11 9...".
func telefoneDoValor(c clickup.Campo, _ idsImportados) (any, bool) {
	var s string
	if json.Unmarshal(c.Valor, &s) != nil {
		return nil, false
	}
	return strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "").Replace(s), true
}

func numeroImportado(c clickup.Campo, _ idsImportados) (any, bool) {
	return numeroDe(c.Valor)
}

// moedaDoValor: o ClickUp guarda em unidades ("15000.5"); o NM, em centavos.
func moedaDoValor(c clickup.Campo, _ idsImportados) (any, bool) {
	f, ok := numeroDe(c.Valor)
	return int64(math.Round(f * 100)), ok
}

// dataImportada: ms Unix; o ClickUp não diz se tem hora no valor, então guarda o instante com hora.
func dataImportada(c clickup.Campo, _ idsImportados) (any, bool) {
	f, ok := numeroDe(c.Valor)
	if !ok || f <= 0 {
		return nil, ok
	}
	d := clickup.Numero(f).Hora().Format(time.RFC3339)
	comHora := true
	return valorData{Data: &d, ComHora: &comHora}, true
}

// opcaoDoValor: o drop_down guarda o orderindex da opção (ou o id dela).
func opcaoDoValor(c clickup.Campo, ids idsImportados) (any, bool) {
	var id string
	if json.Unmarshal(c.Valor, &id) != nil {
		ordem, ok := numeroDe(c.Valor)
		if !ok {
			return nil, false
		}
		for _, o := range c.Config.Opcoes {
			if float64(o.Ordem) == ordem {
				id = o.ID
			}
		}
	}
	nm, ok := ids.opcoes[id]
	return nm, ok
}

func etiquetasDoValor(c clickup.Campo, ids idsImportados) (any, bool) {
	var externos []string
	if json.Unmarshal(c.Valor, &externos) != nil {
		return nil, false
	}
	out := make([]string, 0, len(externos))
	for _, e := range externos {
		nm, ok := ids.opcoes[e]
		if !ok {
			return nil, false
		}
		out = append(out, nm)
	}
	return vazioComoNada(out)
}

func caixaDoValor(c clickup.Campo, _ idsImportados) (any, bool) {
	var b bool
	if json.Unmarshal(c.Valor, &b) == nil {
		return b, true
	}
	var s string
	if json.Unmarshal(c.Valor, &s) != nil {
		return nil, false
	}
	b, err := strconv.ParseBool(s)
	return b, err == nil
}

// pessoasDoValor casa pelo e-mail; quem não casa fica de fora e vai para o relatório por gravarValores.
func pessoasDoValor(c clickup.Campo, ids idsImportados) (any, bool) {
	var us []clickup.Usuario
	if json.Unmarshal(c.Valor, &us) != nil {
		return nil, false
	}
	var out []string
	for _, u := range us {
		if id, ok := ids.equipe[emailChave(u.Email)]; ok {
			out = append(out, id.String())
		}
	}
	return vazioComoNada(out)
}

func anexosDoValor(c clickup.Campo, ids idsImportados) (any, bool) {
	return idsCitados(c.Valor, ids.anexos)
}

func tarefasDoValor(c clickup.Campo, ids idsImportados) (any, bool) {
	return idsCitados(c.Valor, ids.tarefas)
}

// idsCitados lê [{id}] e troca pelo id do NM; o que ainda não foi importado fica de fora.
func idsCitados(bruto []byte, mapa map[string]pgtype.UUID) (any, bool) {
	var refs []struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(bruto, &refs) != nil {
		return nil, false
	}
	var out []string
	for _, r := range refs {
		if id, ok := mapa[r.ID]; ok {
			out = append(out, id.String())
		}
	}
	return vazioComoNada(out)
}

func avaliacaoDoValor(c clickup.Campo, _ idsImportados) (any, bool) {
	f, ok := numeroDe(c.Valor)
	return int64(math.Round(f)), ok
}

func progressoDoValor(c clickup.Campo, _ idsImportados) (any, bool) {
	var p struct {
		Percentual clickup.Numero `json:"percent_complete"`
	}
	if json.Unmarshal(c.Valor, &p) != nil {
		return nil, false
	}
	return int64(math.Round(float64(p.Percentual))), true
}

func localDoValor(c clickup.Campo, _ idsImportados) (any, bool) {
	var l struct {
		Endereco string `json:"formatted_address"`
		Local    *struct {
			Lat float64 `json:"lat"`
			Lng float64 `json:"lng"`
		} `json:"location"`
	}
	if json.Unmarshal(c.Valor, &l) != nil {
		return nil, false
	}
	v := valorLocal{Endereco: &l.Endereco}
	if l.Local != nil {
		v.Lat, v.Lng = &l.Local.Lat, &l.Local.Lng
	}
	return v, true
}

func vazioComoNada(ids []string) (any, bool) {
	if len(ids) == 0 {
		return nil, true
	}
	return ids, true
}
