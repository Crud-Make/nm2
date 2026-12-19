package conversa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Marcas da conversa na caixa (NM ONE, ItemConversa): por conversa, valem para toda a equipe.
type Marcas struct {
	Fixada     bool `json:"fixada"`
	Favorita   bool `json:"favorita"`
	Silenciada bool `json:"silenciada"` // a tela não toca nem notifica mensagem nova dessa conversa
	// SilenciadaAte é o fim do silêncio; nil = sempre (ou não silenciada).
	SilenciadaAte *time.Time `json:"silenciadaAte"`
	Arquivada     bool       `json:"arquivada"` // fora da lista padrão; mensagem nova do cliente desarquiva
	NaoLida       bool       `json:"naoLida"`   // marcada à mão; o POST /lida limpa
}

// Marca é uma das marcas que PUT e DELETE /v1/conversas/{id}/<marca> ligam e desligam.
type Marca string

// As marcas da rota; MarcaNaoLida é o DELETE /lida (ligar) e o POST /lida (desligar).
const (
	MarcaFixada     Marca = "fixada"
	MarcaFavorita   Marca = "favorita"
	MarcaSilenciada Marca = "silenciada"
	MarcaArquivada  Marca = "arquivada"
	MarcaNaoLida    Marca = "naoLida"
)

// Marcar liga ou desliga uma marca; idempotente. Conversa de outro tenant dá ErrNaoEncontrada.
func Marcar(ctx context.Context, b Banco, tenantID, conversaID pgtype.UUID, marca Marca, ligada bool) error {
	p := db.MarcarConversaParams{TenantID: tenantID, ID: conversaID}
	v := pgtype.Bool{Bool: ligada, Valid: true}
	switch marca {
	case MarcaFixada:
		p.Fixada = v
	case MarcaFavorita:
		p.Favorita = v
	case MarcaSilenciada:
		p.Silenciada = v
	case MarcaArquivada:
		p.Arquivada = v
	case MarcaNaoLida:
		p.MarcadaNaoLida = v
	default:
		return fmt.Errorf("marca desconhecida %q", marca)
	}
	n, err := db.New(b).MarcarConversa(ctx, p)
	if err != nil {
		return fmt.Errorf("marcar conversa %s: %w", marca, err)
	}
	if n == 0 {
		return ErrNaoEncontrada
	}
	return nil
}

// marcar é o handler de PUT/DELETE /v1/conversas/{id}/<marca>: 204, ou 404 fora do tenant.
func (m *Modulo) marcar(marca Marca, ligada bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := conversaDaRota(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		err := Marcar(r.Context(), m.pool, tenant, id, marca, ligada)
		if errors.Is(err, ErrNaoEncontrada) {
			sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
			return
		}
		if err != nil {
			falhar(w, r, "marcar conversa", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// rotasDasMarcas são os PUT e DELETE das marcas e o DELETE /lida, já protegidas.
func (m *Modulo) rotasDasMarcas(proteger func(int, http.HandlerFunc) http.HandlerFunc) []rota.Rota {
	rs := []rota.Rota{{Metodo: http.MethodDelete, Caminho: "/v1/conversas/{id}/lida", Handler: proteger(120, m.marcar(MarcaNaoLida, true))}}
	for _, mc := range []Marca{MarcaFixada, MarcaFavorita, MarcaSilenciada, MarcaArquivada} {
		c := "/v1/conversas/{id}/" + string(mc)
		ligar := proteger(120, m.marcar(mc, true))
		if mc == MarcaSilenciada { // aceita a duração (8h, 1semana, sempre); 413 antes da sessão
			ligar = limitarCorpo(corpoMaxSilenciar, proteger(120, m.silenciar))
		}
		rs = append(rs, rota.Rota{Metodo: http.MethodPut, Caminho: c, Handler: ligar},
			rota.Rota{Metodo: http.MethodDelete, Caminho: c, Handler: proteger(120, m.marcar(mc, false))})
	}
	return rs
}
