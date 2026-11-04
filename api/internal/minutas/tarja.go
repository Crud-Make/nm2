package minutas

// Tarja é a anonimização da 019 (itens 7 e 14) para outro módulo que manda texto solto à IA (IA Jurídica, 034-C).
// Usa a tarja larga, que também cobre nomes de terceiros; a tabela de volta vive só nesta instância.
type Tarja struct{ a *anonimizador }

// NovaTarja abre uma tabela vazia; uma por pergunta, para os marcadores não vazarem entre pedidos.
func NovaTarja() *Tarja { return &Tarja{a: novoAnonimizadorSigiloso()} }

// Tarjar troca o dado pessoal por marcador.
func (t *Tarja) Tarjar(texto string) string { return t.a.tarjar(texto) }

// Devolver põe o texto real no lugar dos marcadores da resposta.
func (t *Tarja) Devolver(texto string) string { return t.a.devolver(texto) }
