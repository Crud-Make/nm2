package main

import (
	"bytes"
	"encoding/base64"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.yaml.in/yaml/v3"

	"github.com/Crud-Make/nm2/back/internal/plataforma/config"
	"github.com/Crud-Make/nm2/back/internal/usuario"
)

// configDeTeste sobe sem rede: o pool do pgx é preguiçoso e nenhum montador fala com a Meta, o Google ou a IA.
func configDeTeste(t *testing.T) config.Config {
	t.Helper()
	chave := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("k"), 32))
	env := map[string]string{
		"DATABASE_URL": "postgres://teste.invalid/nm", "META_APP_SECRET": "s", "INSTAGRAM_VERIFY_TOKEN": "v",
		"INSTAGRAM_APP_SECRET": "s", "CHAVE_CIFRA": chave, "MIDIA_DIR": t.TempDir(), "MIDIA_CHAVE_URL": chave,
		"API_URL_PUBLICA": "https://teste.invalid", "CPF_CHAVE": chave,
	}
	cfg, err := config.Carregar(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// rotasDeProducao monta as rotas pelo mesmo caminho do servir, sem subir a fila nem o hub.
func rotasDeProducao(t *testing.T) map[string]bool {
	t.Helper()
	cfg := configDeTeste(t)
	pool, err := pgxpool.New(t.Context(), cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e, err := montarEnvio(cfg, pool)
	if err != nil {
		t.Fatal(err)
	}
	m, err := montarModulos(cfg, pool, e)
	if err != nil {
		t.Fatal(err)
	}
	fila, err := montarFila(cfg, pool, e, m)
	if err != nil {
		t.Fatal(err)
	}
	// O montarServidor de verdade: caminho repetido no registro derruba aqui com o panic do mux.
	if montarServidor(t.Context(), cfg, pool, fila, e, m).Handler == nil {
		t.Fatal("servidor sem handler")
	}
	vistas := map[string]bool{"GET /healthz": true, "GET /readyz": true, "GET /version": true}
	d := dependencias{ctx: t.Context(), cfg: cfg, pool: pool, fila: fila, usuarios: usuario.New(pool, cfg.DonosPlataforma...), e: e, m: m}
	for _, r := range rotasDoRegistro(d) {
		vistas[r.Metodo+" "+r.Caminho] = true
	}
	return vistas
}

// Decisão 020: a rota esquecida no registro de produção reprova aqui, não só na lista do teste do servidor.
func TestRegistroDeProducaoBateComContrato(t *testing.T) {
	bruto, err := os.ReadFile("../../../contrato/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(bruto, &doc); err != nil {
		t.Fatal(err)
	}
	metodos := map[string]bool{"get": true, "post": true, "put": true, "patch": true, "delete": true}
	noContrato := map[string]bool{}
	for caminho, itens := range doc.Paths {
		for metodo := range itens {
			if metodos[metodo] {
				noContrato[strings.ToUpper(metodo)+" "+caminho] = true
			}
		}
	}
	noRegistro := rotasDeProducao(t)
	for chave := range noRegistro {
		if !noContrato[chave] {
			t.Errorf("%s está no registro de produção e falta no contrato/openapi.yaml", chave)
		}
	}
	for chave := range noContrato {
		if !noRegistro[chave] {
			t.Errorf("%s está no contrato e falta num rotas_<modulo>.go (decisão 020)", chave)
		}
	}
}
