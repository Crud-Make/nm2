import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

type Lista = paths["/v1/etapas-funil"]["get"]["responses"]["200"]["content"]["application/json"];
export type Etapa = Lista["itens"][number];

const CHAVE = ["funil", "etapas"] as const;

// 204 não tem corpo: só o status diz se deu certo
function exigirVazio(response: Response, operacao: string) {
  if (!response.ok) throw new ErroDaApi(response.status, undefined, operacao);
}

export function useEtapas() {
  return useQuery({
    queryKey: CHAVE,
    queryFn: async () => exigir(await cliente.GET("/v1/etapas-funil"), "ver as etapas").itens,
  });
}

// prefixo "funil" relê também o quadro do kanban
function useGravar<T>(fn: (v: T) => Promise<unknown>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: fn,
    onSettled: () => queryClient.invalidateQueries({ queryKey: ["funil"] }),
  });
}

export function useCriarEtapa() {
  return useGravar(async (body: { nome: string; cor?: string }) =>
    exigir(await cliente.POST("/v1/etapas-funil", { body }), "criar etapa"),
  );
}

export function useEditarEtapa() {
  return useGravar(async ({ id, ...body }: { id: string; nome?: string; cor?: string }) =>
    exigir(
      await cliente.PATCH("/v1/etapas-funil/{id}", { params: { path: { id } }, body }),
      "editar etapa",
    ),
  );
}

export function useOrdenarEtapas() {
  return useGravar(async (ids: string[]) => {
    const { response } = await cliente.PUT("/v1/etapas-funil/ordem", { body: { ids } });
    exigirVazio(response, "ordenar etapas");
  });
}

export function useApagarEtapa() {
  return useGravar(async ({ id, moverPara }: { id: string; moverPara?: string }) => {
    const query = moverPara === undefined ? {} : { moverPara };
    const { response } = await cliente.DELETE("/v1/etapas-funil/{id}", {
      params: { path: { id }, query },
    });
    exigirVazio(response, "apagar etapa");
  });
}
