import { useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";

// página pública: abrir conta o clique e devolve só o nome do escritório
export function useAbrirTrack(codigo: string) {
  return useQuery({
    queryKey: chaves.track(codigo),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/publico/track/{codigo}", { params: { path: { codigo } } }),
        "abrir link",
      ),
    retry: false,
    staleTime: Infinity,
  });
}

export function useEnviarTrack(codigo: string) {
  return useMutation({
    mutationFn: async (body: { nome: string; whatsapp: string }) =>
      exigir(
        await cliente.POST("/v1/publico/track/{codigo}", { params: { path: { codigo } }, body }),
        "enviar contato",
      ).redirect,
  });
}
