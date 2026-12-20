package servidor

import (
	"context"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Consulta estruturada do Caco (spec 094): fotografias, registros, permissões, reconciliação e a chave liga/desliga.
// Fontes vazias: o gate só confere sessão, papel e limite antes de qualquer leitura.
func init() {
	registrar(func(t *testing.T, b baseDoGate) []rota.Rota {
		v := b.usuarios.Validador()
		chave := agente.NovaConsultaEstruturada(b.pool, nil)
		h := historico.New(b.pool, b.cifra, t.TempDir(), historico.Fontes{}, chave.Ligada, func(context.Context, sessao.Identidade, historico.Auditoria) {})
		todas := chave.Rotas(v)
		todas = append(todas, h.RotasFotografias(v)...)
		todas = append(todas, h.RotasRegistros(v)...)
		return append(todas, h.RotasPermissoes(v)...)
	})
}
