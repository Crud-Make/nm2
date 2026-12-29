package drive

import (
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Pronto é só o que a busca já acha (fonte com versão ativa, mesmo reindexando); a conta da tela não muda. O nome casa
// sem o acento e % é texto.
func TestSituacaoEProcura(t *testing.T) {
	pool := testebanco.Pool(t)
	m := New(pool, nil, nil, nil, nil)
	tenant, admin := novoEscritorioDrive(t, pool)
	for id, estado := range map[string]string{"Procuração João": "pronta", "reindexa": "indexando", "nova": "indexando",
		"quebrou": "falhou", "velha": "arquivada", "pulada": ""} {
		arquivoNaBase(t, pool, tenant, admin, id, estado, "", "", time.Now())
	}
	if _, err := pool.Exec(t.Context(), `WITH v AS (INSERT INTO versoes_conhecimento (tenant_id, fonte_id, numero, modelo_embedding, hash_conteudo)
			SELECT a.tenant_id, a.fonte_id, 1, 'm', 'h' FROM drive_arquivos a
			WHERE a.tenant_id = $1 AND a.arquivo_id IN ('Procuração João', 'reindexa', 'velha') RETURNING id, fonte_id)
		UPDATE fontes_conhecimento f SET versao_ativa_id = v.id FROM v WHERE f.tenant_id = $1 AND f.id = v.fonte_id`, tenant); err != nil {
		t.Fatal(err)
	}
	if s, err := m.VerSituacao(t.Context(), tenant); err != nil || s.Arquivos != 6 || s.Indexados != 4 || s.Prontos != 2 {
		t.Errorf("situação = %+v, %v; quer 6 arquivos, 4 na conta da tela e 2 prontos", s, err)
	}
	for nome, quer := range map[string]int{"": 4, "procuracao joao": 1, "%": 0} {
		if as, err := m.ProcurarArquivos(t.Context(), tenant, nome); err != nil || len(as) != quer {
			t.Errorf("procurar %q = %+v, %v; quer %d", nome, as, err, quer)
		}
	}
}
