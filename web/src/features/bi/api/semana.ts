import { useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

// respostasConfiaveisDesde é sempre null no NM 2.0 (spec 039, item 4) e a tela não o usa
export type Relatorio = Omit<
  components["schemas"]["RelatorioSemanalBI"],
  "respostasConfiaveisDesde"
>;
export type ContatoBI = components["schemas"]["ContatoBI"];

export function useSemanas() {
  return useQuery({
    queryKey: ["bi", "semanas"],
    queryFn: async () => exigir(await cliente.GET("/v1/bi/semanas"), "listar semanas"),
  });
}

export function useRelatorio(inicio: string) {
  return useQuery({
    queryKey: ["bi", "semana", inicio],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/bi/semana", { params: { query: { inicio } } }),
        "ver relatorio",
      ),
  });
}

export function useLeitura() {
  return useMutation({
    mutationFn: async (inicio: string) =>
      exigir(await cliente.POST("/v1/bi/semana/leitura", { body: { inicio } }), "ler semana"),
  });
}
