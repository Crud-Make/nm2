package orquestrador

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ErrPropostaMudou é o cartão cujo conteúdo ou destino mudou depois de proposto: o aceite antigo não vale (spec 092).
var ErrPropostaMudou = fmt.Errorf("conteúdo ou destino mudou depois de proposto: %w", ErrPropostaFechada)

// errNaoExecutou é a ferramenta repetida no aceite que o dono recusou ou não conseguiu fazer.
var errNaoExecutou = errors.New("a ação do cartão não foi feita")

// portao é o portão de nível e suspensão do tenant (agente.PortaoDoCaco).
func (n *Interno) portao(ctx context.Context, tenant pgtype.UUID, dominio string) *equipe.Portao {
	return agente.PortaoDoCaco(ctx, n.pool, tenant, dominio)
}

// hashConteudo é o que o aceite confere: tipo, resumo (destino e conteúdo mostrados) e o rascunho guardado.
func hashConteudo(tipo, resumo string, rascunho []byte) string {
	h := sha256.New()
	var v any
	if json.Unmarshal(rascunho, &v) == nil {
		rascunho, _ = json.Marshal(v) // o jsonb reordena as chaves: o hash é do JSON canônico (chaves ordenadas)
	}
	for _, parte := range [][]byte{[]byte(tipo), []byte(resumo), rascunho} {
		h.Write(parte)
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// repetir executa a proposta do portão: o dono roda de novo o roteiro guardado (leituras e a ferramenta proposta)
// com as próprias validações e a identidade de quem aceitou; só a ferramenta do cartão passa do teto.
func (n Cartoes) repetir(ctx context.Context, quem sessao.Identidade, tipo, resumo string, dados []byte) (string, error) {
	dominio, nome, _ := strings.Cut(tipo, equipe.SepNivel)
	a := n.agentes.de(dominio)
	if a == nil {
		return "", fmt.Errorf("%s: %w", tipo, errSemExecutor)
	}
	var r equipe.Roteiro
	if err := json.Unmarshal(dados, &r); err != nil || len(r.Chamadas) == 0 || r.Chamadas[len(r.Chamadas)-1].Nome != nome {
		return "", fmt.Errorf("roteiro da proposta %s: %w", tipo, ErrPropostaMudou)
	}
	modelo := &repetidor{Roteirizado: equipe.Roteirizado{Chamadas: r.Chamadas, Texto: "Feito."}}
	pt := equipe.Portao{Dominio: dominio, Teto: equipe.TetoPadrao, Liberada: nome, Anexo: r.Anexo, Modelo: modelo}
	pe := equipe.Pedido{Quem: quem, Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: resumo}}, Agora: time.Now(), Leituras: n.agentes.Leituras}
	if r.Cliente != "" && pe.ClienteID.Scan(r.Cliente) != nil {
		return "", fmt.Errorf("pasta da proposta %s: %w", tipo, ErrPropostaMudou)
	}
	pt.Cliente = r.Cliente
	resp, err := a.ResponderEquipe(equipe.ComPortao(ctx, &pt), pe)
	if err != nil {
		return "", fmt.Errorf("repetir %s: %w", tipo, err)
	}
	texto, err := desfechoDoCartao(resumo, modelo.devolvido)
	if err != nil {
		return "", fmt.Errorf("%s: %w", tipo, err)
	}
	if dominio == dominioControl && resp.Aviso != "" { // o documento anexado que este cartão não guarda
		texto += "\n\n" + resp.Aviso
	}
	return texto, nil
}
