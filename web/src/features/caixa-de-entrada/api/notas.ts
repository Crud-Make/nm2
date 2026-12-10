import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves, INTERVALO_DE_ATUALIZACAO } from "./chaves";

const chaveDasNotas = (id: string) =>
  [...chaves.conversa(id), "notas"] as const;

async function listar(id: string) {
  const resultado = await cliente.GET("/v1/conversas/{id}/notas", {
    params: { path: { id } },
  });
  return exigir(resultado, "ler notas").itens;
}

async function criar(id: string, texto: string) {
  const resultado = await cliente.POST("/v1/conversas/{id}/notas", {
    params: { path: { id } },
    body: { texto },
  });
  return exigir(resultado, "salvar nota");
}

export function useNotas(id: string) {
  return useQuery({
    queryKey: chaveDasNotas(id),
    queryFn: () => listar(id),
    refetchInterval: INTERVALO_DE_ATUALIZACAO,
  });
}

export function useCriarNota(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (texto: string) => criar(id, texto),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaveDasNotas(id) }),
  });
}
