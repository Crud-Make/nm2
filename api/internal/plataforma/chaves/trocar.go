package chaves

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Trocar testa a chave no provedor e só grava se ele aceitar (cenários 2 a 4); vale na hora neste processo e em até
// 60 s nos outros (cenário 5). A chamada ao provedor termina antes da gravação: nenhuma transação fica aberta.
func (m *Modulo) Trocar(ctx context.Context, quem sessao.Identidade, p Provedor, chave string) (Estado, error) {
	if err := m.testador.Testar(ctx, p, chave); err != nil {
		return Estado{}, err
	}
	cifrada, err := m.fonte.cifra.Cifrar([]byte(chave), associado(p))
	if err != nil {
		return Estado{}, fmt.Errorf("cifrar chave: %w", err)
	}
	err = m.fonte.banco.GravarChave(ctx, db.GravarChaveParams{
		Provedor: string(p), Cifrada: cifrada, Final: final(chave), TrocadaPor: quem.Email,
	})
	if err != nil {
		return Estado{}, fmt.Errorf("gravar chave: %w", err)
	}
	m.fonte.invalidar(p)
	registrar(ctx, quem, p, Tela)
	return m.estadoDe(ctx, p), nil
}

// registrar é o evento chave.trocada.v1 (cenário 10): provedor, origem que passou a valer e quem; nunca a chave.
// Quem vai pelo id do usuário, porque e-mail não entra em log (rules/seguranca.md).
func registrar(ctx context.Context, quem sessao.Identidade, p Provedor, origem Origem) {
	slog.InfoContext(ctx, "chave.trocada.v1", "provedor", p, "origem", origem, "usuario_id", quem.UsuarioID.String())
}
