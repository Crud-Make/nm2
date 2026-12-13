package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/transcricao"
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
	s.LigarMidia(leitorDeMidia{modelo: modelo, transcritor: transcricao.NovoOpenAI(f.De(chaves.OpenAI), &http.Client{})})
	return s, nil
}

// leitorDeMidia tira o texto da foto pelo modelo com visão e o do áudio pelo Whisper, para a base indexar.
// shortcut: o custo da foto e do áudio não soma no teto mensal de IA; somar se a base virar gasto relevante.
type leitorDeMidia struct {
	modelo      ia.Modelo
	transcritor *transcricao.OpenAI
}

const instrucaoFoto = "Transcreva todo o texto visível desta imagem, fiel, e depois descreva em poucas linhas o que ela mostra. " +
	"Responda só com isso, em português, sem comentários."

func (l leitorDeMidia) LerImagem(ctx context.Context, mime string, dados []byte) (string, error) {
	if !ia.ImagemAceita(mime, len(dados)) {
		return "", nil
	}
	r, err := l.modelo.Conversar(ctx, ia.Pedido{
		Modelo: ia.ModeloRapido, Estavel: instrucaoFoto, MaxTokens: 4096,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Imagens: []ia.Imagem{{Tipo: mime, Dados: dados}}, Texto: "Imagem do material."}},
	})
	if err != nil {
		return "", fmt.Errorf("ler foto: %w", err)
	}
	return r.Texto, nil
}

func (l leitorDeMidia) Transcrever(ctx context.Context, nome string, dados []byte) (string, error) {
	r, err := l.transcritor.Transcrever(ctx, nome, dados)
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
