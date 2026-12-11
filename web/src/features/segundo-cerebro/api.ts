import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type EstadoCerebro = components["schemas"]["EstadoCerebro"];

const chave = ["cerebro"] as const;

export function useCerebro() {
  return useQuery({
    queryKey: chave,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/cerebro"), "ler segundo cérebro"),
  });
}

// mudou a trava: relê o estado e tudo que estava travado (manual, base, ensino)
function useAoMudar() {
  const qc = useQueryClient();
  return () => qc.invalidateQueries();
}

export function useDestravar() {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async (senha: string) =>
      exigir(
        await cliente.POST("/v1/cerebro/destravar", { body: { senha } }),
        "destravar",
      ),
    onSuccess: aoMudar,
  });
}

export function useDefinirSenha() {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async (senha: string) =>
      exigir(
        await cliente.POST("/v1/cerebro/senha", { body: { senha } }),
        "definir senha",
      ),
    onSuccess: aoMudar,
  });
}

export function useTrocarSenha() {
  return useMutation({
    mutationFn: async (corpo: { senhaAtual: string; senhaNova: string }) =>
      exigir(
        await cliente.PUT("/v1/cerebro/senha", { body: corpo }),
        "trocar senha",
      ),
  });
}
