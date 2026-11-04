import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

import { chaves } from "./chaves";

export type LinkUtm = components["schemas"]["LinkUtm"];
export type NovoLinkUtm =
  paths["/v1/links-utm"]["post"]["requestBody"]["content"]["application/json"];

export function useLinksUtm() {
  return useQuery({
    queryKey: chaves.linksUtm,
    queryFn: async () => exigir(await cliente.GET("/v1/links-utm"), "listar links UTM").itens,
  });
}

export function useCriarLinkUtm() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: NovoLinkUtm) =>
      exigir(await cliente.POST("/v1/links-utm", { body }), "gerar link UTM"),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.linksUtm }),
  });
}
