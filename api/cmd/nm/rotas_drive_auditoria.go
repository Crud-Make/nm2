package main

import (
	"log/slog"

	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Specs 088 e 089: GET /v1/conexoes/drive/situacao, /auditoria e GET|PUT /pastas, só do admin (handlers em internal/drive).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		m, err := moduloDrive(d.cfg, d.pool, d.m.base)
		if err != nil {
			slog.Error("drive auditoria: chave de cifra", "erro", err)
			return nil
		}
		return m.RotasAuditoria(d.usuarios.Validador())
	})
}
