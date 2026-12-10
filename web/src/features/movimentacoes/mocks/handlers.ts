import { delay, http, HttpResponse } from "msw";

import type { components } from "@/api/esquema";

type Movimentacao = components["schemas"]["Movimentacao"];

const TAMANHO_DA_PAGINA = 20;

const leituraDeExemplo: Movimentacao["leitura"] = {
  situacao: "lida",
  tipo: "juntada",
  resumoEquipe: "Juntada de petição; aguarda despacho.",
  resumoCliente: "Um documento foi juntado ao processo; agora aguarda o juiz.",
  editadaPelaEquipe: false,
  avisadaEm: "2026-10-23T13:30:00Z",
};

const prazoDeExemplo: Movimentacao["prazo"] = {
  id: "50000000-0000-4000-8000-000000000001",
  dias: 15,
  corrido: false,
  dataLimite: "2026-11-13",
};

function criarMovimentacoes(): Movimentacao[] {
  const nomes = ["Maria Souza", undefined, "João Pereira", undefined];
  return Array.from({ length: 45 }, (_, i) => {
    const nome = nomes[i % nomes.length];
    return {
      id: `00000000-0000-4000-8000-${String(i).padStart(12, "0")}`,
      processoId: `10000000-0000-4000-8000-${String(i % 9).padStart(12, "0")}`,
      numeroCnj: `${1000000 + (i % 9)}2320268150${String(100 + (i % 9)).padStart(4, "0")}`,
      cliente: nome === undefined ? undefined : { id: `c-${nome}`, nome },
      origem: "email",
      assunto: `Andamento ${i + 1}: juntada de petição`,
      remetente: "no-reply@tribunal.jus.br",
      recebidoEm: new Date(
        Date.UTC(2026, 9, 23, 12) - i * 3_600_000,
      ).toISOString(),
      texto: "Foi juntada petição aos autos. Aguarda despacho.",
      leitura: i % 3 === 0 ? leituraDeExemplo : undefined,
      prazo: i === 0 ? prazoDeExemplo : undefined,
    };
  });
}

const contatos = [
  {
    id: "20000000-0000-4000-8000-000000000001",
    nome: "Maria Souza",
    canal: "whatsapp" as const,
  },
  {
    id: "20000000-0000-4000-8000-000000000002",
    nome: "Mariana Alves",
    canal: "instagram" as const,
  },
  {
    id: "20000000-0000-4000-8000-000000000003",
    nome: "João Pereira",
    canal: "whatsapp" as const,
  },
];

export function criarHandlersDeMovimentacoes({
  latencia = 0,
}: { latencia?: number } = {}) {
  const itens = criarMovimentacoes();
  return [
    ...handlersDeLeitura(itens, latencia),
    ...handlersDeLigacao(itens, latencia),
  ];
}

function handlersDeLeitura(itens: Movimentacao[], latencia: number) {
  return [
    http.get("*/v1/movimentacoes", async ({ request }) => {
      await delay(latencia);
      const busca = new URL(request.url).searchParams;
      const filtradas = itens.filter((m) => {
        if (busca.get("semCliente") === "true" && m.cliente) return false;
        if (
          busca.get("leitura") === "naoLidas" &&
          m.leitura?.situacao === "lida"
        )
          return false;
        if (busca.get("prazo") === "com" && m.prazo === undefined) return false;
        return true;
      });
      const inicio = Number(busca.get("cursor") ?? 0);
      const fim = inicio + TAMANHO_DA_PAGINA;
      return HttpResponse.json({
        itens: filtradas
          .slice(inicio, fim)
          .map(({ texto: _texto, ...resumo }) => resumo),
        proximoCursor: fim < filtradas.length ? String(fim) : undefined,
      });
    }),
    http.get("*/v1/movimentacoes/:id", async ({ params }) => {
      await delay(latencia);
      const m = itens.find((x) => x.id === params.id);
      return m
        ? HttpResponse.json(m)
        : HttpResponse.json(
            { status: 404, title: "nao encontrada" },
            { status: 404 },
          );
    }),
    http.get("*/v1/contatos", async ({ request }) => {
      await delay(latencia);
      const busca = (
        new URL(request.url).searchParams.get("busca") ?? ""
      ).toLowerCase();
      return HttpResponse.json({
        itens: contatos.filter((c) => c.nome.toLowerCase().includes(busca)),
      });
    }),
  ];
}

function handlersDeLigacao(itens: Movimentacao[], latencia: number) {
  return [
    http.put("*/v1/processos/:id/contato", async ({ params, request }) => {
      await delay(latencia);
      const { contatoId } = (await request.json()) as { contatoId: string };
      const contato = contatos.find((c) => c.id === contatoId);
      if (!contato)
        return HttpResponse.json(
          { status: 404, title: "contato" },
          { status: 404 },
        );
      for (const m of itens.filter((x) => x.processoId === params.id)) {
        m.cliente = { id: contato.id, nome: contato.nome };
      }
      const exemplo = itens.find((x) => x.processoId === params.id);
      return HttpResponse.json({
        id: params.id,
        numeroCnj: exemplo?.numeroCnj ?? "",
        cliente: { id: contato.id, nome: contato.nome },
      });
    }),
  ];
}
