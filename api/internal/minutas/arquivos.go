// Package minutas é o MinutoNM: gera a minuta da peça a partir do caso do cliente, edita e exporta (spec 019).
package minutas

import (
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Tipos e estados de arquivos_minuta (spec 019, "Dados").
const (
	tipoModelo    = "modelo"
	tipoProcesso  = "processo"
	tipoTimbrado  = "timbrado"
	arqExtraindo  = "extraindo"
	arqPronto     = "pronto"
	arqIlegivel   = "ilegivel"
	arqGrande     = "grande_demais"
	paginasMaximo = 2000
)

// Arquivos é a parte do MinutoNM que guarda modelo, PDF do processo e timbrado e extrai o texto deles.
type Arquivos struct {
	pool  *pgxpool.Pool
	disco *discoMinutas
}

// NovoArquivos falha na subida se MIDIA_DIR faltar ou não for gravável (decisão 008).
func NovoArquivos(pool *pgxpool.Pool, midiaDir string) (*Arquivos, error) {
	if midiaDir == "" {
		return nil, errors.New("minutas: MIDIA_DIR vazia")
	}
	if err := os.MkdirAll(midiaDir, 0o700); err != nil {
		return nil, fmt.Errorf("minutas: criar MIDIA_DIR: %w", err)
	}
	raiz, err := os.OpenRoot(midiaDir)
	if err != nil {
		return nil, fmt.Errorf("minutas: abrir MIDIA_DIR: %w", err)
	}
	return &Arquivos{pool: pool, disco: &discoMinutas{raiz: raiz}}, nil
}

// AbrirArquivo devolve o arquivo guardado (ex.: a imagem do timbrado para o .docx); quem chama fecha.
func (a *Arquivos) AbrirArquivo(tenant, id string) (*os.File, error) {
	return a.disco.abrir(tenant, id)
}
