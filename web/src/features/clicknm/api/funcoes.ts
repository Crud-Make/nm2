import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { chaveNova } from "./comum";
import { ROTA_DO_DONO, type DonoTipo } from "./tipos";

export type Funcao = components["schemas"]["FuncaoLigada"];

export function useFuncoes(donoTipo: DonoTipo, id: string) {
  return useQuery({
    queryKey: chaves.funcoes(donoTipo, id),
    queryFn: async () => {
      const path = { donoTipo: ROTA_DO_DONO[donoTipo], id };
      const r = await cliente.GET("/v1/clicknm/{donoTipo}/{id}/funcoes", { params: { path } });
      return exigir(r, "ver funções").funcoes;
    },
  });
}

// o PUT manda só o que muda e devolve o mapa inteiro, já com a cascata de dependência aplicada
export function useAjustarFuncoes(donoTipo: DonoTipo, id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (mudanca: Record<string, boolean>) =>
      exigir(
        await cliente.PUT("/v1/clicknm/{donoTipo}/{id}/funcoes", {
          params: { path: { donoTipo: ROTA_DO_DONO[donoTipo], id }, header: chaveNova() },
          body: mudanca,
        }),
        "gravar funções",
      ),
    onSuccess: (resposta) => {
      queryClient.setQueryData(chaves.funcoes(donoTipo, id), resposta.funcoes);
      // pastas e listas abaixo herdam: o que estiver em cache fica velho
      return queryClient.invalidateQueries({ queryKey: ["clicknm", "funcoes"], type: "inactive" });
    },
  });
}
