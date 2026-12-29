package agente

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 110: só as consultas que esperam a equipe e os retornos vivos até a hora dada, do próprio escritório.
func TestEsperas_ConsultasERetornosDoTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	id := func(sql string, args ...any) (v pgtype.UUID) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), sql, args...).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	agora := time.Now().Truncate(time.Second)
	montar := func(nome string) (tenant, esperada, vencido pgtype.UUID) {
		tenant = id(`INSERT INTO tenants (nome) VALUES ($1) RETURNING id`, nome)
		conv := func(contato string) pgtype.UUID {
			return id(`WITH c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, $2) RETURNING id)
				INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) SELECT $1, id, 'whatsapp', now() FROM c RETURNING id`, tenant, contato)
		}
		consulta := func(conversa pgtype.UUID, status string) {
			id(`INSERT INTO consultas (tenant_id, conversa_id, status, tipo, titulo, situacao, falta, origem, aguardando_desde)
				VALUES ($1, $2, $3, 'duvida', 't', 's', 'f', 'agente', $4) RETURNING id`, tenant, conversa, status, agora)
		}
		retorno := func(conversa pgtype.UUID, em time.Time, disparado any) {
			id(`INSERT INTO retornos (tenant_id, conversa_id, motivo, prometido, para_quando, disparado_em) VALUES ($1, $2, 'm', 'p', $3, $4) RETURNING id`,
				tenant, conversa, em, disparado)
		}
		esperada, vencido = conv(nome+" espera"), conv(nome+" retorno")
		consulta(esperada, "aguardando_equipe")
		consulta(vencido, "aguardando_cliente")
		retorno(vencido, agora.Add(-time.Hour), nil)
		retorno(esperada, agora.Add(time.Hour), nil)
		retorno(conv(nome+" feito"), agora.Add(-time.Hour), agora)
		return tenant, esperada, vencido
	}
	a, esperada, vencido := montar("A")
	montar("B")
	cs, err := ConsultasAguardandoEquipe(t.Context(), pool, a)
	if err != nil || len(cs) != 1 || cs[0].ConversaID != esperada || cs[0].Contato != "A espera" || !cs[0].Quando.Equal(agora) {
		t.Errorf("consultas = %+v, %v", cs, err)
	}
	rs, err := RetornosVivosAte(t.Context(), pool, a, agora)
	if err != nil || len(rs) != 1 || rs[0].ConversaID != vencido || rs[0].Responsavel.Valid {
		t.Errorf("retornos = %+v, %v", rs, err)
	}
}
