package analise

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Spec 057: o agente de Análise chama os dois painéis com a identidade de quem perguntou e devolve o JSON deles.
func TestResponderEquipe_LeOsPaineis(t *testing.T) {
	pool := testebanco.Pool(t)
	quem := sessao.Identidade{Papel: sessao.Admin}
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id)
		INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		SELECT id, uuidv7()::text || '@teste.local', 'Ana', 'admin', 'x' FROM t RETURNING tenant_id, id`).Scan(&quem.TenantID, &quem.UsuarioID)
	if err != nil {
		t.Fatal(err)
	}
	f := iateste.Novo(iateste.Chamadas(
		ia.Chamada{ID: "e", Nome: VerPainelEmpresarial.Nome, Entrada: json.RawMessage(`{"periodo":"semanal"}`)},
		ia.Chamada{ID: "j", Nome: VerPainelJuridico.Nome, Entrada: json.RawMessage(`{}`)},
		ia.Chamada{ID: "s", Nome: VerPainelSemana.Nome, Entrada: json.RawMessage(`{}`)},
	), iateste.Texto("Nada entrou nesta semana."))
	r, err := New(pool, usuario.New(pool).Nomes, nil, nil, f).ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "como estamos?"}}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Texto != "Nada entrou nesta semana." || len(r.Ferramentas) != 3 {
		t.Errorf("resposta = %+v", r)
	}
	ps := f.Pedidos()
	if len(ps[0].Ferramentas) != len(Ferramentas) { // ler_bom_dia entrou com a spec 093 (de0876f)
		t.Errorf("ferramentas = %d", len(ps[0].Ferramentas))
	}
	ms := ps[1].Mensagens
	for _, res := range ms[len(ms)-1].Resultados {
		var v map[string]any
		if res.Erro || json.Unmarshal([]byte(iateste.Dentro(res.Conteudo)), &v) != nil || len(v) == 0 {
			t.Errorf("resultado %s = %+v", res.ChamadaID, res)
		}
	}
}
