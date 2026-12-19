import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

const CHAVE = ["gastos-da-ia"] as const;

export function useGastosDoMes() {
  return useQuery({
    queryKey: CHAVE,
    queryFn: async () => exigir(await cliente.GET("/v1/custos/consumo-ia"), "ler gastos da IA"),
  });
}

// null volta ao teto padrão da plataforma
export function useDefinirTeto() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (tetoDolares: number | null) =>
      exigir(
        await cliente.PUT("/v1/custos/teto-ia", { body: { tetoDolares } }),
        "gravar teto da IA",
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: CHAVE }),
  });
}

const VOZ = ["gastos-da-ia", "limite-voz"] as const;

export function useLimiteVoz() {
  return useQuery({
    queryKey: VOZ,
    queryFn: async () => exigir(await cliente.GET("/v1/caco/voz/limite"), "ler limite de voz"),
  });
}

export function useDefinirLimiteVoz() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (limiteDolares: number) =>
      exigir(
        await cliente.PUT("/v1/caco/voz/limite", { body: { limiteDolares } }),
        "gravar limite de voz",
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: VOZ }),
  });
}
