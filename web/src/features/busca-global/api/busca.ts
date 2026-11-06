import { useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type ResultadoDaBusca = components["schemas"]["ResultadoDaBusca"];

export interface Investigacao {
  pergunta: string;
  termos: string[];
  resposta: string;
  naoEncontrei: string | null;
  buscarTambem: string[];
  resultados: ResultadoDaBusca[];
}

// motivo do 503: sem chave da IA ou teto do mês (spec 056, itens 9 e 10)
export class ErroDaIA extends Error {
  readonly motivo: string;
  constructor(motivo: string) {
    super(`pesquisa com IA: ${motivo}`);
    this.motivo = motivo;
  }
}

// busca comum, enquanto digita (useGlobalSearch.ts:113-129)
export function useBuscaPorTexto(q: string) {
  const termo = q.trim();
  return useQuery({
    queryKey: ["busca-global", termo],
    enabled: termo.length >= 2,
    staleTime: 30_000,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/busca", { params: { query: { q: termo } } }), "buscar")
        .resultados,
  });
}

function motivoDe(erro: unknown): string | undefined {
  if (typeof erro === "object" && erro !== null && "motivo" in erro) {
    return typeof erro.motivo === "string" ? erro.motivo : undefined;
  }
  return undefined;
}

// pesquisa com IA: só no Enter, cada pergunta é paga (useGlobalSearch.ts:148-179)
export function useInvestigacao() {
  return useMutation({
    mutationFn: async ({
      pergunta,
      anteriores,
    }: {
      pergunta: string;
      anteriores: Investigacao[];
    }): Promise<Investigacao> => {
      const historico = anteriores
        .slice(-3)
        .map((a) => ({ pergunta: a.pergunta, resposta: a.resposta.slice(0, 4000) }));
      const r = await cliente.POST("/v1/busca/ia", { body: { pergunta, historico } });
      const motivo = r.response.status === 503 ? motivoDe(r.error) : undefined;
      if (motivo !== undefined) throw new ErroDaIA(motivo);
      return { pergunta, ...exigir(r, "investigar com IA") };
    },
  });
}
