import { useQuery } from "@tanstack/react-query";
import { useSyncExternalStore } from "react";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

export type Novidade =
  paths["/v1/controladoria/novidades"]["get"]["responses"]["200"]["content"]["application/json"]["itens"][number];

// shortcut: "visto em" no localStorage (por usuário e navegador); vira rota se precisar sincronizar entre aparelhos
// "visto" zera o contador ao abrir a tela; "limpo" esconde a faixa até chegar novidade nova
type Marca = "visto" | "limpo";
const chave = (usuarioId: string, marca: Marca) => `nm:controladoria:${marca}:${usuarioId}`;
const ouvintes = new Set<() => void>();

export function marcarNovidadesVistas(usuarioId: string, marca: Marca = "visto") {
  localStorage.setItem(chave(usuarioId, marca), new Date().toISOString());
  ouvintes.forEach((o) => o());
}

export function useVistoEm(usuarioId: string, marca: Marca = "visto") {
  return useSyncExternalStore(
    (o) => (ouvintes.add(o), () => ouvintes.delete(o)),
    () => localStorage.getItem(chave(usuarioId, marca)) ?? "",
  );
}

export function useNovidades() {
  return useQuery({
    queryKey: ["controladoria", "novidades"],
    queryFn: async () => {
      const r = exigir(
        await cliente.GET("/v1/controladoria/novidades"),
        "novidades da controladoria",
      );
      return r.itens;
    },
    refetchInterval: 30_000,
  });
}

export function useNovidadesNaoVistas(usuarioId: string) {
  const { data } = useNovidades();
  const visto = useVistoEm(usuarioId);
  return (data ?? []).filter((n) => n.criadaEm > visto).length;
}
