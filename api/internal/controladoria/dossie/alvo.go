package dossie

// AlvoDaConsulta diz ao registro do Caco de qual cliente é o histórico, também o do travado (spec 116, item 13). Os homônimos não são de
// um só.
func (h Historico) AlvoDaConsulta() (tipo, id string) { return "cliente", h.cliente.String() }
