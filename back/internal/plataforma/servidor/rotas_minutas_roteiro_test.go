package servidor

// Roteiro da minuta Planejada (spec 056, item 9): ver, editar ou aprovar o roteiro de minuta do B dá 404.
func init() {
	fabricas["/v1/minutas/{id}/roteiro"] = minutaDoB
	fabricas["/v1/minutas/{id}/roteiro/aprovar"] = minutaDoB
}
