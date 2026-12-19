import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Convite = components["schemas"]["Convite"];
export type NovoConvite = {
  nome: string;
  email: string;
  papel: Convite["papel"];
};
export type Eu = components["schemas"]["Eu"];

// repetir para o mesmo e-mail devolve o convite vivo, sem link (spec 040, cenário 14)
async function convidar(convite: NovoConvite) {
  return exigir(
    await cliente.POST("/v1/convites", { body: convite }),
    "convidar",
  );
}

export function useConvidar() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: convidar,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["equipe"] }),
  });
}

async function aceitar(corpo: { token: string; senha: string }): Promise<Eu> {
  return exigir(
    await cliente.POST("/v1/convites/aceitar", { body: corpo }),
    "aceitar convite",
  );
}

export function useAceitarConvite() {
  return useMutation({ mutationFn: aceitar, meta: { ignorar401: true } });
}
