package servidor

// Texto colado, link e mídia no contato do B (spec 056-C1 e C2): 404 antes de ler o corpo ou baixar o link.
func init() {
	fabricas["/v1/contatos/{id}/documentos-minuta/texto"] = contatoDoB
	fabricas["/v1/contatos/{id}/documentos-minuta/link"] = contatoDoB
	fabricas["/v1/contatos/{id}/documentos-minuta/midia"] = contatoDoB
}
