package servidor

// Planilha da análise em lote (spec 056, item 26): exportar a planilha de lote do B dá 404.
func init() {
	fabricas["/v1/lotes/{id}/planilha"] = loteDoB
}
