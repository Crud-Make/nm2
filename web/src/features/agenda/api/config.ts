import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

export type ConfigAgendamento = components["schemas"]["ConfigAgendamento"];

export function useConfigAgendamento() {
  return useQuery({
    queryKey: chaves.config,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/agenda/config"), "ver configuração do agendamento"),
  });
}

export function useSalvarConfigAgendamento() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (config: ConfigAgendamento) =>
      exigir(
        await cliente.PUT("/v1/agenda/config", { body: config }),
        "salvar configuração do agendamento",
      ),
    onSuccess: (salva) => queryClient.setQueryData(chaves.config, salva),
  });
}
