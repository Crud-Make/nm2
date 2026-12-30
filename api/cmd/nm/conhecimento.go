package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/transcricao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// montarConhecimento liga a base de conhecimento ao provedor de embedding (decisão 012), com a chave da Central
// (spec 025). Sem chave o servidor sobe: as fontes ficam sem_credencial com aviso na Central, e a busca responde 503 (spec 022, cenário 9).
func montarConhecimento(cfg config.Config, pool *pgxpool.Pool, f *chaves.Fonte, modelo ia.Modelo) (*conhecimento.Servico, error) {
	// Sem Client.Timeout: o prazo de 60 s é por chamada, pelo contexto (embedding.PrazoChamada).
	s, err := conhecimento.New(pool, embedding.NovoOpenAI(f.De(chaves.OpenAI), &http.Client{}), cfg.MidiaDir)
	if err != nil {
		return nil, fmt.Errorf("montar conhecimento: %w", err)
	}
	// Sem Client.Timeout: o prazo é por chamada, pelo contexto (transcricao.PrazoChamada).
	s.LigarMidia(leitorDeMidia{modelo: modelo, transcritor: transcricao.NovoOpenAI(f.De(chaves.OpenAI), &http.Client{}),
		estourado: func(ctx context.Context, t pgtype.UUID) bool {
			return agente.TetoEstourado(ctx, pool, t, cfg.IATetoMensalDolares)
		},
		somar: func(ctx context.Context, t pgtype.UUID, c float64) {
			agente.SomarGastoIA(ctx, pool, t, cfg.IATetoMensalDolares, "leitura_arquivo", c)
		}})
	s.LigarGasto(func(ctx context.Context, t pgtype.UUID, c float64) {
		agente.SomarGastoIA(ctx, pool, t, cfg.IATetoMensalDolares, "embedding", c)
	})
	s.LigarNomes(usuario.New(pool).Nomes)
	s.LigarMemoria(orquestrador.EsquecerCorrecoesDoEscritorio)
	return s, nil
}

// leitorDeMidia tira o texto da foto e do PDF escaneado pelo modelo com visão e o do áudio pelo Whisper, para a
// base indexar; foto e PDF entram no gasto de IA do mês e param no teto.
type leitorDeMidia struct {
	modelo      ia.Modelo
	transcritor *transcricao.OpenAI
	estourado   func(context.Context, pgtype.UUID) bool
	somar       func(context.Context, pgtype.UUID, float64)
}

const instrucaoFoto = "Transcreva todo o texto visível desta imagem, fiel, e depois descreva em poucas linhas o que ela mostra. " +
	"Responda só com isso, em português, sem comentários."

const instrucaoPDF = "Transcreva o texto deste documento digitalizado, fiel, sem resumir, na ordem das páginas. " +
	"Tabela: uma linha de texto por linha da tabela, com o nome do item e todos os valores dele juntos, células separadas por \" | \"; " +
	"a primeira linha é o cabeçalho das colunas. Copie cada número exatamente como está. Não adivinhe nem complete: " +
	"palavra, número ou célula que não dá para ler sai como [ilegível]. " +
	"Responda só com o texto transcrito, sem comentários."

func (l leitorDeMidia) LerImagem(ctx context.Context, tenant pgtype.UUID, mime string, dados []byte) (string, error) {
	if !ia.ImagemAceita(mime, len(dados)) {
		return "", nil
	}
	return l.ler(ctx, tenant, instrucaoFoto, 4096, ia.Imagem{Tipo: mime, Dados: dados}, "Imagem do material.")
}

// LerPDF manda a parte do PDF como bloco document (ia.TipoPDF); 32000 tokens de saída cabem ~20 páginas cheias.
func (l leitorDeMidia) LerPDF(ctx context.Context, tenant pgtype.UUID, dados []byte) (string, error) {
	return l.ler(ctx, tenant, instrucaoPDF, 32000, ia.Imagem{Tipo: ia.TipoPDF, Dados: dados}, "Documento do material.")
}

func (l leitorDeMidia) ler(ctx context.Context, tenant pgtype.UUID, instrucao string, maximo int, anexo ia.Imagem, texto string) (string, error) {
	if l.estourado != nil && l.estourado(ctx, tenant) {
		return "", conhecimento.ErrTetoIA
	}
	r, err := l.modelo.Conversar(ctx, ia.Pedido{
		Modelo: ia.ModeloRapido, Estavel: instrucao, MaxTokens: maximo,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Imagens: []ia.Imagem{anexo}, Texto: texto}},
	})
	if l.somar != nil {
		l.somar(ctx, tenant, r.Uso.CustoCentavos)
	}
	if errors.Is(err, ia.ErrPedidoInvalido) {
		return "", conhecimento.SemTexto("A IA recusou o arquivo (" + anexo.Tipo + "): não dá para ler. Envie em outro formato ou menor.")
	}
	if err != nil {
		return "", fmt.Errorf("ler %s: %w", anexo.Tipo, err)
	}
	return r.Texto, nil
}

func (l leitorDeMidia) Transcrever(ctx context.Context, tenant pgtype.UUID, nome string, dados []byte) (string, error) {
	r, err := l.transcritor.Transcrever(ctx, nome, dados)
	if l.somar != nil {
		l.somar(ctx, tenant, r.CustoCentavos)
	}
	if err != nil {
		return "", fmt.Errorf("transcrever áudio: %w", err)
	}
	return r.Texto, nil
}

// baseDoAgente entrega a busca ao turno do agente no formato dele (agente.Conhecimento).
type baseDoAgente struct{ s *conhecimento.Servico }

func (b baseDoAgente) TemFontes(ctx context.Context, tenant pgtype.UUID, papel string) (bool, error) {
	return b.s.TemFontes(ctx, tenant, papel)
}

func (b baseDoAgente) Buscar(ctx context.Context, tenant pgtype.UUID, papel, pergunta string, limite int, ensaio bool) ([]agente.Trecho, error) {
	r, err := b.s.Buscar(ctx, tenant, papel, pergunta, limite, ensaio)
	if err != nil {
		return nil, err
	}
	return r.Itens, nil
}
