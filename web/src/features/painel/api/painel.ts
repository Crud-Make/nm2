import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

type Resposta =
  paths["/v1/painel/empresarial"]["get"]["responses"]["200"]["content"]["application/json"];

export type PainelEmpresarial = Resposta;
export type Periodo = Resposta["periodo"];

type CorpoDoClique =
  paths["/v1/painel/cartao-clicado"]["post"]["requestBody"]["content"]["application/json"];

// O clique navega na hora. keepalive deixa o pedido de medição seguir; falha some em silêncio.
export function registrarCliqueNoCartao(cartao: CorpoDoClique["cartao"]): void {
  void cliente
    .POST("/v1/painel/cartao-clicado", { body: { cartao }, keepalive: true })
    .catch(() => undefined);
}

export function usePainelEmpresarial(periodo: Periodo) {
  return useQuery({
    queryKey: ["painel", "empresarial", periodo] as const,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/painel/empresarial", { params: { query: { periodo } } }),
        "ver painel empresarial",
      ),
  });
}
