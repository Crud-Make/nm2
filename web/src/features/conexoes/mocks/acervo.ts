import { http, HttpResponse } from "msw";

import type { components } from "@/api/esquema";

import { criarHandlersDaValidacao } from "./validacao";

type AuditoriaDrive = components["schemas"]["AuditoriaDrive"];
type ConsultaAgenteInterno = components["schemas"]["ConsultaAgenteInterno"];

// spec 089: exemplo de auditoria de uma pasta com subpastas
export const auditoriaDeExemplo: AuditoriaDrive = {
  pasta: { id: "pasta-exemplo", nome: "Pasta de exemplo" },
  subpastas: 2,
  noDrive: 12,
  indexados: 9,
  pendentes: 1,
  falhas: 1,
  naoImportados: 1,
  parcial: false,
  porSubpasta: [
    { nome: "Subpasta A", noDrive: 8, indexados: 7, pendentes: 1, falhas: 0, naoImportados: 0 },
    { nome: "Subpasta B", noDrive: 4, indexados: 2, pendentes: 0, falhas: 1, naoImportados: 1 },
  ],
  problemas: [
    {
      caminho: "Subpasta A/exemplo-1.md",
      situacao: "pendente",
      link: "https://drive.google.com/file/d/ex1/view",
    },
    {
      caminho: "Subpasta B/exemplo-2.md",
      situacao: "falha",
      motivo: "sem_texto",
      link: "https://drive.google.com/file/d/ex2/view",
    },
    {
      caminho: "Subpasta B/exemplo-3.md",
      situacao: "nao_importado",
      link: "https://drive.google.com/file/d/ex3/view",
    },
  ],
};

export const consultasDeExemplo: ConsultaAgenteInterno[] = [
  {
    criadaEm: "2026-12-18T13:00:00Z",
    usuario: "Pessoa de exemplo",
    ferramenta: "buscar_conhecimento",
    resultado: "ok",
    itens: 5,
    fontes: ["exemplo-1.md", "exemplo-2.md", "exemplo-3.md", "exemplo-4.md"],
  },
];

// rotas do acervo do Drive (spec 089) e da prova no backend (spec 091), usadas no teste e no modo mock
export function criarHandlersDoAcervo() {
  let pastas = [{ id: "pasta-exemplo", nome: "Pasta de exemplo" }];
  return [
    http.get("*/v1/conexoes/drive/auditoria", () => HttpResponse.json(auditoriaDeExemplo)),
    http.get("*/v1/conexoes/drive/pastas", () => HttpResponse.json({ pastas })),
    http.put("*/v1/conexoes/drive/pastas", async ({ request }) => {
      const corpo = (await request.json()) as { pastas: string[] };
      pastas = corpo.pastas.map((id) => ({ id, nome: id }));
      return HttpResponse.json({ pastas });
    }),
    http.get("*/v1/agente-interno/consultas", () =>
      HttpResponse.json({ itens: consultasDeExemplo }),
    ),
    ...criarHandlersDaValidacao(),
  ];
}
