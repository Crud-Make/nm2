package servidor

// Mala direta (spec 056, item 27): os downloads de lote do B dão 404 antes de abrir o modelo; o {numero} recebe o id da
// fábrica e o lote é conferido antes dele.
func init() {
	fabricas["/v1/lotes/{id}/documentos"] = loteDoB
	fabricas["/v1/lotes/{id}/linhas/{numero}/docx"] = loteDoB
}
