package main

import (
	"context"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Teto da explicação do documento anexado na conversa com o agente (Thiago, 16/12/2026: "a IA lê mas não explica nada").
const (
	prazoExplicar  = 90 * time.Second
	tokensExplicar = 8000
	textoMaximo    = 200_000
)

const instrucoesExplicar = `Uma pessoa da equipe anexou este documento na conversa. Leia inteiro e explique em português
do Brasil, para quem vai trabalhar com ele: o que é o documento; quem são as partes ou pessoas citadas; os pontos
principais (pedidos, fatos, argumentos, decisões, valores); datas e prazos que aparecem; e o que parece pedir de
providência. Use só o que está no documento e diga quando algo não aparece; não invente. Análise jurídica é apoio:
lembre da revisão do advogado responsável quando opinar.`

// explicar manda o documento ao modelo (PDF e imagem inteiros; texto como texto) e devolve a explicação; vazio quando
// o tipo não dá para ler, o teto do mês estourou ou o modelo falhou: a pessoa ainda vê que o arquivo foi guardado.
func (o ouvidoComMemoria) explicar(ctx context.Context, quem sessao.Identidade, nome string, dados []byte) string {
	if o.modelo == nil || o.teto.Estourado(ctx, quem.TenantID) {
		return ""
	}
	msg := ia.Mensagem{Papel: ia.PapelUsuario, Texto: "Arquivo: " + nome}
	switch tipo := midia.MimeDe(dados, nome); {
	case tipo == ia.TipoPDF, ia.ImagemAceita(tipo, len(dados)):
		msg.Imagens = []ia.Imagem{{Tipo: tipo, Dados: dados}}
	case utf8.Valid(dados):
		texto := string(dados)
		if r := []rune(texto); len(r) > textoMaximo {
			texto = string(r[:textoMaximo])
		}
		msg.Texto += "\n\n" + texto
	default:
		return ""
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoExplicar)
	defer cancelar()
	r, err := o.modelo.Conversar(ctx, ia.Pedido{Modelo: ia.ModeloConversa, Estavel: equipe.ContextoInterno + instrucoesExplicar,
		Mensagens: []ia.Mensagem{msg}, MaxTokens: tokensExplicar})
	o.teto.Somar(ctx, quem.TenantID, r.Uso.CustoCentavos)
	if err != nil {
		slog.WarnContext(ctx, "agente_interno.explicar_documento", "tenant_id", quem.TenantID.String(), "erro", err)
		return ""
	}
	return strings.TrimSpace(r.Texto)
}
