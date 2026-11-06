package servidor

// Texto colado e link no contato do B (spec 056-C1): 404 antes de ler o corpo ou baixar o link.
func init() {
	fabricas["/v1/contatos/{id}/documentos-minuta/texto"] = contatoDoB
	fabricas["/v1/contatos/{id}/documentos-minuta/link"] = contatoDoB
}
