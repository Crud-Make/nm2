import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Custo = components["schemas"]["CustoPlataforma"];
export type CustoEntrada = components["schemas"]["CustoPlataformaEntrada"];
export type Cartao = components["schemas"]["CartaoDaConta"];
export type CartaoEntrada = components["schemas"]["CartaoDaContaEntrada"];

const SERVICOS = ["custos", "servicos"] as const;
const CARTOES = ["custos", "cartoes"] as const;

export function useConsumoDaIA(mes: string) {
  return useQuery({
    queryKey: ["custos", "consumo-ia", mes],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/custos/consumo-ia", {
          params: { query: { mes } },
        }),
        "ler consumo da IA",
      ),
  });
}

export function useServicos() {
  return useQuery({
    queryKey: SERVICOS,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/custos/servicos"), "ler custos"),
  });
}

export function useCartoes() {
  return useQuery({
    queryKey: CARTOES,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/custos/cartoes"), "ler cartões"),
  });
}

// cartão apagado some do custo: as duas listas recarregam
function useRecarregar() {
  const qc = useQueryClient();
  return () => qc.invalidateQueries({ queryKey: ["custos"] });
}

export function useSalvarServico() {
  const recarregar = useRecarregar();
  return useMutation({
    mutationFn: async ({ id, corpo }: { id?: string; corpo: CustoEntrada }) =>
      id
        ? exigir(
            await cliente.PUT("/v1/custos/servicos/{id}", {
              params: { path: { id } },
              body: corpo,
            }),
            "salvar custo",
          )
        : exigir(
            await cliente.POST("/v1/custos/servicos", { body: corpo }),
            "criar custo",
          ),
    onSuccess: recarregar,
  });
}

export function useApagarServico() {
  const recarregar = useRecarregar();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.DELETE("/v1/custos/servicos/{id}", {
          params: { path: { id } },
        }),
        "apagar custo",
      ),
    onSuccess: recarregar,
  });
}

export function useSalvarCartao() {
  const recarregar = useRecarregar();
  return useMutation({
    mutationFn: async ({ id, corpo }: { id?: string; corpo: CartaoEntrada }) =>
      id
        ? exigir(
            await cliente.PUT("/v1/custos/cartoes/{id}", {
              params: { path: { id } },
              body: corpo,
            }),
            "salvar cartão",
          )
        : exigir(
            await cliente.POST("/v1/custos/cartoes", { body: corpo }),
            "criar cartão",
          ),
    onSuccess: recarregar,
  });
}

export function useApagarCartao() {
  const recarregar = useRecarregar();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.DELETE("/v1/custos/cartoes/{id}", {
          params: { path: { id } },
        }),
        "apagar cartão",
      ),
    onSuccess: recarregar,
  });
}
