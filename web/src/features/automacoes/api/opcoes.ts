import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";

// o que o editor oferece para escolher; tudo vem das rotas de outras specs (009, 011, 017)

export function useTemplatesAprovados() {
  return useQuery({
    queryKey: chaves.templates,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/templates"), "listar templates").itens.filter(
        (t) => t.situacao === "aprovado",
      ),
  });
}

export function useDestinos() {
  return useQuery({
    queryKey: chaves.destinos,
    queryFn: async () => exigir(await cliente.GET("/v1/destinos-webhook"), "listar destinos").itens,
  });
}

export function useEtiquetas() {
  return useQuery({
    queryKey: chaves.etiquetas,
    queryFn: async () => exigir(await cliente.GET("/v1/etiquetas"), "listar etiquetas").itens,
  });
}

export function useFontes() {
  return useQuery({
    queryKey: chaves.fontes,
    queryFn: async () => exigir(await cliente.GET("/v1/fontes-de-lead"), "listar fontes").itens,
  });
}
