package conversa

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/midia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 011, item 8: a primeira mensagem do lead sai sem atendente, com as conferências do envio humano.
func TestEnviarTemplateDoSistema(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.receber(t, "whatsapp", "Lead", "5511988887777", time.Now())
	var conversa pgtype.UUID
	if err := e.pool.QueryRow(t.Context(), `SELECT id FROM conversas WHERE tenant_id = $1`, e.tenant).Scan(&conversa); err != nil {
		t.Fatal(err)
	}
	modelos := modelosFalsos{}
	aprovado, emAnalise := e.novoModelo(t, modelos, "aprovado"), e.novoModelo(t, modelos, "em_analise")
	midias, err := midia.New(e.pool, midia.Config{Dir: t.TempDir(), ChaveURL: []byte("chave-de-teste-com-32-bytes-ok!!"), URLPublica: "https://teste.invalid"})
	if err != nil {
		t.Fatal(err)
	}
	f := &metaFalsa{}
	m := New(e.pool, midias)
	m.enviadores, m.modelos = map[string]Enviador{"whatsapp": f}, modelos
	cheias := map[string]string{"1": "Maria", "2": "123"}
	motivo := func(err error) string {
		if p, ok := errors.AsType[*ErrPrimeiraMensagem](err); ok {
			return p.Motivo
		}
		return ""
	}

	if err := m.EnviarTemplateDoSistema(t.Context(), e.tenant, conversa, emAnalise, novaChave(t, e), cheias); motivo(err) == "" {
		t.Errorf("template em análise = %v, quero motivo em português", err)
	}
	if err := m.EnviarTemplateDoSistema(t.Context(), e.tenant, conversa, aprovado, novaChave(t, e), map[string]string{"1": "Maria"}); motivo(err) == "" {
		t.Errorf("variável faltando = %v, quero motivo em português", err)
	}
	chave := novaChave(t, e)
	for range 2 {
		if err := m.EnviarTemplateDoSistema(t.Context(), e.tenant, conversa, aprovado, chave, cheias); err != nil {
			t.Fatal(err)
		}
	}
	if f.quantos() != 1 {
		t.Errorf("a mesma chave enviou %d vezes, quero 1", f.quantos())
	}
	var autor string
	if err := e.pool.QueryRow(t.Context(), `SELECT autor FROM mensagens WHERE tenant_id = $1 AND direcao = 'saida'`, e.tenant).Scan(&autor); err != nil || autor != "ia" {
		t.Errorf("autor da mensagem = %q, %v", autor, err)
	}
	if _, err := e.pool.Exec(t.Context(), `UPDATE contatos SET bloqueado_em = now(), bloqueio_motivo = 'pediu_para_parar' WHERE tenant_id = $1`, e.tenant); err != nil {
		t.Fatal(err)
	}
	if err := m.EnviarTemplateDoSistema(t.Context(), e.tenant, conversa, aprovado, novaChave(t, e), cheias); motivo(err) == "" || f.quantos() != 1 {
		t.Errorf("bloqueado = %v (envios %d), quero motivo e nenhum envio novo", err, f.quantos())
	}
}
