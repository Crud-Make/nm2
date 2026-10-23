import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";

export const ROTA_DE_CONECTAR = "/v1/agenda/google/conectar";

export function useAgenda() {
  return useQuery({
    queryKey: chaves.agenda,
    queryFn: async () => exigir(await cliente.GET("/v1/agenda"), "ver agenda"),
  });
}

// só com a agenda conectada: sem conexão a API responde 409
export function useCalendarios(conectada: boolean) {
  return useQuery({
    queryKey: chaves.calendarios,
    enabled: conectada,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/agenda/calendarios"), "listar calendários").itens,
  });
}

export function useEscolherCalendario() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (calendarioId: string) => {
      const resultado = await cliente.PUT("/v1/agenda/calendario", { body: { calendarioId } });
      if (!resultado.response.ok) exigir(resultado, "escolher calendário");
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.agenda }),
  });
}
