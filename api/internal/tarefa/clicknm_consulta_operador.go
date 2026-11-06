package tarefa

// Operadores do filtro da consulta (decisão 025): o trecho positivo de cada operador sobre a expressão do alvo; o
// negativo (nao_e, nao_contem) é o NOT do positivo, então a tarefa sem valor também entra nele.

// hojeSP é a data de hoje no fuso de São Paulo.
const hojeSP = "(now() AT TIME ZONE '" + fusoClickNM + "')::date"

func erroOperador(caminho string) error { return erroConfig(caminho+".operador", tituloOperador) }

func (m *montador) positiva(al alvo, op string, vs []string, caminho string) (string, error) {
	switch {
	case op == "e":
		return m.igual(al, vs, caminho)
	case op == "contem" && al.valor == sqlTexto && len(vs) == 1:
		return al.tem("strpos(lower(" + al.expr + "), lower(" + m.param(vs[0]) + "::text)) > 0"), nil
	case al.valor == sqlData:
		return m.data(al, op, vs, caminho)
	case al.valor == sqlNumero:
		return m.numero(al, op, vs, caminho)
	}
	return "", erroOperador(caminho)
}

// igual é o "e": a tarefa tem algum dos valores (nas chaves jsonb, algum dos ids da lista ou a opção).
func (m *montador) igual(al alvo, vs []string, caminho string) (string, error) {
	if len(vs) == 0 {
		return "", erroConfig(caminho+".valores", tituloConfigInvalida)
	}
	switch al.valor {
	case sqlUUID:
		return al.tem(al.expr + " = ANY(" + m.param(vs) + "::text[]::uuid[])"), nil
	case sqlTexto:
		return al.tem(al.expr + " = ANY(" + m.param(vs) + "::text[])"), nil
	case sqlChaves:
		return al.tem(al.expr + " ?| " + m.param(vs) + "::text[]"), nil
	case sqlNumero:
		return al.tem(al.expr + " = ANY(" + m.param(vs) + "::text[]::numeric[])"), nil
	case sqlCaixa:
		marcada := al.tem(al.expr + " = 'true'::jsonb")
		if vs[0] == "true" {
			return marcada, nil
		}
		return "NOT " + marcada, nil
	}
	return "", erroOperador(caminho)
}

// data: antes, depois e entre pelo instante; hoje, atrasada e esta_semana pela data em São Paulo (semana de segunda
// a domingo).
func (m *montador) data(al alvo, op string, vs []string, caminho string) (string, error) {
	local := "(" + al.expr + " AT TIME ZONE '" + fusoClickNM + "')"
	switch {
	case op == "hoje" && len(vs) == 0:
		return al.tem(local + "::date = " + hojeSP), nil
	case op == "atrasada" && len(vs) == 0:
		return al.tem(local + "::date < " + hojeSP), nil
	case op == "esta_semana" && len(vs) == 0:
		return al.tem("date_trunc('week', " + local + ") = date_trunc('week', now() AT TIME ZONE '" + fusoClickNM + "')"), nil
	}
	return m.comparar(al, op, vs, "timestamptz", caminho)
}

func (m *montador) numero(al alvo, op string, vs []string, caminho string) (string, error) {
	return m.comparar(al, map[string]string{"maior": "depois", "menor": "antes", "entre": "entre"}[op], vs, "numeric", caminho)
}

// comparar é o antes (menor), o depois (maior) e o entre (nas duas pontas, em qualquer ordem).
func (m *montador) comparar(al alvo, op string, vs []string, tipo, caminho string) (string, error) {
	switch {
	case op == "antes" && len(vs) == 1:
		return al.tem(al.expr + " < " + m.param(vs[0]) + "::text::" + tipo), nil
	case op == "depois" && len(vs) == 1:
		return al.tem(al.expr + " > " + m.param(vs[0]) + "::text::" + tipo), nil
	case op == "entre" && len(vs) == 2:
		return al.tem(al.expr + " BETWEEN SYMMETRIC " + m.param(vs[0]) + "::text::" + tipo + " AND " +
			m.param(vs[1]) + "::text::" + tipo), nil
	}
	return "", erroOperador(caminho)
}
