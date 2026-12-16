package main

import (
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Capa do grupo e do canal do chat (spec 041-B, itens 8 e 9), registrada à parte (decisão 020); a imagem fica no midia.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return chat.RotasCapa(d.usuarios.Validador(), d.pool, d.usuarios.Nomes, d.e.midias)
	})
	// Arquivo e áudio na mensagem (spec 041-B, item 12): o áudio vira m4a pela mídia, antes da transação.
	registrar(func(d dependencias) []rota.Rota {
		return chat.RotasAnexo(d.usuarios.Validador(), d.pool, d.usuarios.Nomes, d.e.midias, montarOuvido(d.cfg, d.pool, d.m, d.e.midias))
	})
}
