package registros

import (
	"context"
	"encoding/json"
	"log/slog"
	"regexp"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FraseSemPermissaoRastreio é a recusa do rastreio a quem não é admin: sem número, id nem prefixo de hash.
const FraseSemPermissaoRastreio = PrefixoSemPermissao + "o rastreio da fotografia (sha256 e conferência de integridade) é só da direção (administradores)."

// rastreio é o que vai ao admin: as chaves fotografiaId e sha256 são as que o colhido reconhece. Sem total: o
// rastreio não é contagem.
type rastreio struct {
	FotografiaID   string  `json:"fotografiaId"`
	Sha256         string  `json:"sha256"`
	Estado         string  `json:"estado"`
	Referencia     bool    `json:"referencia"`
	DriveArquivoID *string `json:"driveArquivoId"`
}

// rastrear é só da direção: outro papel recebe a recusa fixa sem chamar o módulo. O admin recebe a fotografia que
// o módulo historico devolve na contagem (o sha256 só vem ao admin); o sha não vai ao log nem ao registro.
func (a *Agente) rastrear(ctx context.Context, quem sessao.Identidade, c ia.Chamada) ia.Resultado {
	if quem.Papel != sessao.Admin {
		slog.InfoContext(ctx, "agente_interno.ferramenta", "ferramenta", c.Nome, "tenant_id", quem.TenantID.String(), "resultado", "recusada")
		equipe.Anotar(ctx, equipe.Registro{Ferramenta: c.Nome, Resultado: equipe.ResultadoRecusada, Motivo: equipe.MotivoSemAcesso, Origem: origemCaco})
		return recusado(FraseSemPermissaoRastreio)
	}
	var e struct {
		FotografiaID string `json:"fotografiaId,omitempty"`
	}
	if ler(c.Entrada, &e) != nil || !uuidOuVazio(e.FotografiaID) {
		return equipe.Recusar(ctx, c.Nome, quem.TenantID, "Entrada fora do esquema: só fotografiaId (uuid), opcional.")
	}
	ct, err := a.h.Contar(ctx, quem, historico.Consulta{Entidade: entidadeClickUp, Base: historico.BaseHistorico, FotografiaID: e.FotografiaID})
	if err == nil && (ct.Fotografia == nil || ct.Fotografia.Sha256 == "") {
		err = historico.ErrNaoEncontrado
	}
	if err != nil {
		return recusa(ctx, quem, c.Nome, nil, err)
	}
	f := ct.Fotografia
	b, _ := json.Marshal(rastreio{FotografiaID: f.ID, Sha256: f.Sha256, Estado: f.Estado, Referencia: f.Referencia, DriveArquivoID: f.DriveArquivoID}) // struct de texto e bool sempre se codifica
	equipe.Anotar(ctx, equipe.Registro{Ferramenta: c.Nome, Resultado: equipe.ResultadoOk, Origem: origemCaco, Itens: 1,
		Base: historico.BaseHistorico, FotografiaID: uuidDe(f.ID)})
	slog.InfoContext(ctx, "agente_interno.ferramenta", "ferramenta", c.Nome, "tenant_id", quem.TenantID.String(), "resultado", "ok")
	return ia.Resultado{Conteudo: string(b)}
}

// rePedeRastreio: pedido do sha256, do hash ou da conferência de integridade da fotografia (só da direção).
var (
	rePedeRastreio = regexp.MustCompile(`\b(sha-?256|sha|hash|md5|checksum)\b`)
	// "integridade" só conta junto do arquivo ou da fotografia: "dano à integridade física" é assunto do escritório.
	reIntegridade = regexp.MustCompile(`\bintegridade\b.{0,40}\b(fotografia|arquivo|planilha|exportacao|base historica)\b|` +
		`\b(fotografia|arquivo|planilha|exportacao|base historica)\b.{0,40}\bintegridade\b`)
)

// pedeRastreioDaFotografia: a pergunta pede o rastreio da fotografia; a quem não é admin, a resposta é a recusa,
// tenha o modelo chamado rastrear_fotografia ou não (21#8 da rodada 2: o modelo contou em vez de recusar).
func pedeRastreioDaFotografia(pergunta string) bool {
	n := normalizar(pergunta)
	return rePedeRastreio.MatchString(n) || reIntegridade.MatchString(n)
}
