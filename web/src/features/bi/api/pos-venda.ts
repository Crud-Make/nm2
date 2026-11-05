import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

// benefício e marco são sempre null até a parte dos recebimentos (039-D) e a tela não os lê
export type PainelPosVenda = Omit<
  paths["/v1/bi/pos-venda"]["get"]["responses"]["200"]["content"]["application/json"],
  "beneficio" | "marcos"
>;
export type Aniversario = PainelPosVenda["aniversarios"][number];
export type NovoContato =
  paths["/v1/bi/pos-venda/contatos"]["post"]["requestBody"]["content"]["application/json"];
export type Janela = 7 | 30 | 60 | 90;

const RAIZ = ["bi", "pos-venda"] as const;

export function usePosVenda(janela: Janela) {
  return useQuery({
    queryKey: [...RAIZ, janela],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/bi/pos-venda", { params: { query: { janela } } }),
        "ver pos-venda",
      ),
  });
}

// a ocasião registrada sai da lista e entra em "Já falamos" (spec 039, item 19)
export function useRegistrarContato() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (corpo: NovoContato) =>
      exigir(await cliente.POST("/v1/bi/pos-venda/contatos", { body: corpo }), "registrar contato"),
    onSuccess: () => qc.invalidateQueries({ queryKey: RAIZ }),
  });
}

// PATCH da pasta (spec 031) só com o nascimento; a pessoa sai de "Sem data de nascimento"
export function useSalvarNascimento() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (v: { clienteId: string; nascimento: string }) => {
      const { response } = await cliente.PATCH("/v1/clientes/{id}", {
        params: { path: { id: v.clienteId } },
        body: { nascimento: v.nascimento },
      });
      if (!response.ok) throw new ErroDaApi(response.status, undefined, "salvar nascimento");
    },
    onSuccess: () => qc.invalidateQueries({ queryKey: RAIZ }),
  });
}
