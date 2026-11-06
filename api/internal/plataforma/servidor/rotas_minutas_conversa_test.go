package servidor

// Chat da minuta (spec 056, item 6): ver ou mandar mensagem na conversa de minuta do B dá 404.
func init() {
	fabricas["/v1/minutas/{id}/conversa"] = minutaDoB
}
