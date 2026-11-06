package servidor

// Chat do documento e citações (spec 056, itens 22 e 23): alterações e citações de minuta do B dão 404.
func init() {
	fabricas["/v1/minutas/{id}/alteracoes"] = minutaDoB
	fabricas["/v1/minutas/{id}/alteracoes/{aid}"] = minutaDoB
	fabricas["/v1/minutas/{id}/alteracoes/decidir-todas"] = minutaDoB
	fabricas["/v1/minutas/{id}/citacoes"] = minutaDoB
	fabricas["/v1/minutas/{id}/citacoes/conferir"] = minutaDoB
}
