package servidor

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgtype"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/errosfront"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Rotas de api/cmd/nm que pedem o agente interno, o Drive, o Gmail, a voz ou as minutas: sem Google, modelo nem
// OpenAI (nil); o gate só confere sessão, papel e limite antes de chegar a eles.
func init() {
	registrar(func(t *testing.T, b baseDoGate) []rota.Rota {
		v := b.usuarios.Validador()
		pessoas := orquestrador.Pessoas{Identidade: b.usuarios.Identidade, Donos: tarefa.Donos{Nomes: b.usuarios.Nomes}}
		n := orquestrador.NovoInterno(b.pool, nil, orquestrador.Teto{}, orquestrador.Agentes{}, pessoas)
		arquivos, err := minutas.NovoArquivos(b.pool, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		mi := minutas.New(b.pool, nil, arquivos)
		chave := []byte("chave-do-gate")
		var todas []rota.Rota
		todas = append(todas, orquestrador.NovasMemorias(b.pool, nil, orquestrador.Teto{}, pessoas).RotasMemoria(v)...)
		todas = append(todas, n.RotasAvaliacao(v)...)
		todas = append(todas, orquestrador.NovasMemorias(b.pool, nil, orquestrador.Teto{}, pessoas).RotaVozEncerrada(v)...)
		todas = append(todas, caco.VozAoVivo{Estourado: tetoEstourado}.Rotas(v)...)
		todas = append(todas, chat.RotasFalasAoVivo(v, b.pool, b.usuarios.Nomes, nil)...)
		todas = append(todas, chat.RotasVozCaco(v, b.pool, b.midias, nil)...)
		todas = append(todas, processo.New(b.pool, b.cifra, nil).RotasGmail(v)...)
		dr := drive.New(b.pool, b.cifra, nil, chave, nil)
		todas = append(todas, dr.Rotas(v)...)
		todas = append(todas, dr.RotasAuditoria(v)...)
		todas = append(todas, conhecimento.RotasValidacao(v, semRaioX, semValidacao)...)
		todas = append(todas, errosfront.Rotas(v)...)
		todas = append(todas, minutas.NovoDrive(mi, arquivos, nil, b.cifra, chave).Rotas(v, nil)...)
		return append(todas, mi.RotasJurisprudencia(v, minutas.Gasto{Estourado: tetoEstourado})...)
	})
}

// semRaioX e semValidacao ficam no lugar do cruzamento com as tarefas do NM, que mora em api/cmd/nm.
func semRaioX(context.Context, pgtype.UUID, string) (conhecimento.RaioXDaRota, error) {
	return nil, errors.New("sem acervo no gate")
}

func semValidacao(context.Context, pgtype.UUID, string) (conhecimento.Validacao, error) {
	return conhecimento.Validacao{}, nil
}

// tetoEstourado faz a voz ao vivo e a jurisprudência pararem no teto de IA, antes de chamar o modelo ou a OpenAI.
func tetoEstourado(context.Context, pgtype.UUID) bool { return true }
