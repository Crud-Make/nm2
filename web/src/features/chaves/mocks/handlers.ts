import { delay, http, HttpResponse } from "msw";

import type { Chave } from "../api/chaves";

interface Opcoes {
  chaves?: Chave[];
  latencia?: number;
}

const problema = (status: number, title: string) =>
  HttpResponse.json({ status, title }, { status });

// exemplo com cara de exemplo: só o modo mock e os testes usam
export const CHAVES_DE_EXEMPLO: Chave[] = [
  {
    provedor: "openai",
    estado: "configurada",
    origem: "tela",
    final: "AB12",
    trocadaPor: "dono@exemplo.local",
    trocadaEm: "2026-10-28T17:05:00Z",
  },
  { provedor: "minutonm", estado: "faltando", origem: "nenhuma" },
];

function chaveDe(corpo: unknown): string {
  return typeof corpo === "object" && corpo !== null && "chave" in corpo ? String(corpo.chave) : "";
}

// a chave que começa com o prefixo simula a resposta de erro
const RECUSAS: [prefixo: string, status: number, title: string][] = [
  ["recusada", 422, "o provedor recusou a chave"],
  ["sem-credito", 422, "a conta do provedor está sem crédito"],
  ["sem-permissao", 422, "a chave não tem permissão para conversar (Responses)"],
  ["fora", 503, "não deu para testar agora"],
];

export function criarHandlersDasChaves({ chaves = CHAVES_DE_EXEMPLO, latencia = 0 }: Opcoes = {}) {
  let lista = chaves.map((c) => ({ ...c }));
  const trocar = (nova: Chave) => {
    lista = lista.map((c) => (c.provedor === nova.provedor ? nova : c));
    return nova;
  };
  return [
    http.get("*/v1/plataforma/chaves", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: lista });
    }),
    http.put("*/v1/plataforma/chaves/:provedor", async ({ params, request }) => {
      await delay(latencia);
      const chave = chaveDe(await request.json());
      const recusa = RECUSAS.find(([prefixo]) => chave.startsWith(prefixo));
      if (recusa) return problema(recusa[1], recusa[2]);
      const provedor = params.provedor === "minutonm" ? "minutonm" : "openai";
      return HttpResponse.json(
        trocar({
          provedor,
          estado: "configurada",
          origem: "tela",
          final: chave.slice(-4),
          trocadaPor: "dono@exemplo.local",
          trocadaEm: new Date().toISOString(),
        }),
      );
    }),
    http.delete("*/v1/plataforma/chaves/:provedor", async ({ params }) => {
      await delay(latencia);
      const provedor = params.provedor === "minutonm" ? "minutonm" : "openai";
      return HttpResponse.json(trocar({ provedor, estado: "faltando", origem: "nenhuma" }));
    }),
  ];
}
