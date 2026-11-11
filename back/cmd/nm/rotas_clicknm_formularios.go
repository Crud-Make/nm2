package main

import (
	"fmt"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Formulários do ClickNM: as rotas do gestor e a página pública /v1/publico/formulario/{token} (spec 055-F, decisão 020).
// O ip_hash dos envios usa uma chave derivada do CHAVE_CIFRA, que o config.Carregar já exige: vazio, a subida para. Os
// arquivos, as assinaturas e a capa ficam no midia; o captcha usa o TURNSTILE_SECRET_KEY (decisão 027).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		k, err := tarefa.NovaChaveIP(d.cfg.ChaveCifra)
		if err != nil {
			panic(fmt.Sprintf("chave do ip_hash dos formulários: %v", err))
		}
		pf := tarefa.PortasFormulario{Chave: k, Arquivos: d.e.midias, Captcha: tarefa.NovoTurnstile(d.cfg.TurnstileSecretKey)}
		return tarefa.RotasClickNMFormularios(d.usuarios.Validador(), d.pool, pf)
	})
}
