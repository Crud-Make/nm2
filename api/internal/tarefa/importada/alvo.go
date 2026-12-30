package importada

// AlvoDaConsulta diz ao registro do Caco qual tarefa foi lida (spec 116, item 13): a do NM ou, sem ela, a do ClickUp.
func (r PorID) AlvoDaConsulta() (tipo, id string) {
	if len(r.NoNM) > 0 {
		return "tarefa", r.NoNM[0].id.String()
	}
	return "tarefa", r.ID
}
