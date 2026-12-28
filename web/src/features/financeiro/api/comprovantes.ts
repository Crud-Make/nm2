import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

type Lista = paths["/v1/comprovantes"]["get"]["responses"]["200"]["content"]["application/json"];
export type Comprovante = Lista["itens"][number];

type RotaConfirmar = paths["/v1/comprovantes/{id}/confirmar"]["post"];
export type Confirmacao = NonNullable<RotaConfirmar["requestBody"]>["content"]["application/json"];
export type Duvida = RotaConfirmar["responses"]["409"]["content"]["application/problem+json"];

// o 409 que espera a pessoa: valor diferente ou pagamento repetido (spec 038, itens 26 e 26a)
export class ConfirmacaoEmDuvida extends Error {
  readonly duvida: Duvida;

  constructor(duvida: Duvida) {
    super("confirmar o comprovante: em dúvida");
    this.duvida = duvida;
  }
}

const raiz = ["financeiro", "comprovantes"] as const;

// os novos, do mais recente, com a sugestão recalculada pelo servidor (spec 038, item 25)
export function useComprovantesAConfirmar() {
  return useQuery({
    queryKey: [...raiz, "novo"] as const,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/comprovantes", { params: { query: { situacao: "novo" } } }),
        "listar comprovantes",
      ).itens,
  });
}

// a imagem vem pela sessão, sem link público; vira URL local só enquanto a tela está aberta
export function useImagemDoComprovante(id: string, ativa: boolean) {
  return useQuery({
    queryKey: [...raiz, "imagem", id] as const,
    enabled: ativa,
    staleTime: Infinity,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/comprovantes/{id}/imagem", {
          params: { path: { id } },
          parseAs: "blob",
        }),
        "abrir a imagem do comprovante",
      ),
  });
}

// parcelas abertas do mesmo contato, para trocar a sugerida
export function useParcelasDoContato(contatoId: string, ativa: boolean) {
  return useQuery({
    queryKey: ["honorarios", "contato", contatoId] as const,
    enabled: ativa,
    queryFn: async () => {
      const pagina = exigir(
        await cliente.GET("/v1/honorarios", { params: { query: { contato: contatoId } } }),
        "listar parcelas do cliente",
      );
      return pagina.itens.flatMap((h) =>
        h.situacao === "ativo"
          ? h.parcelas
              .filter((p) => p.situacao === "aberta")
              .map((p) => ({ ...p, descricao: h.descricao }))
          : [],
      );
    },
  });
}

function useInvalidar() {
  const queryClient = useQueryClient();
  return async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: raiz }),
      queryClient.invalidateQueries({ queryKey: ["honorarios"] }),
      queryClient.invalidateQueries({ queryKey: ["financeiro", "painel"] }),
    ]);
  };
}

// confirmar baixa a parcela escolhida, ou nenhuma no avulso; a dúvida volta para a pessoa decidir (itens 26 e 26a)
export function useConfirmarComprovante() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async ({ id, ...body }: Confirmacao & { id: string }) => {
      const resposta = await cliente.POST("/v1/comprovantes/{id}/confirmar", {
        params: { path: { id } },
        body,
      });
      if (resposta.error !== undefined && "duvidas" in resposta.error)
        throw new ConfirmacaoEmDuvida(resposta.error);
      return exigir(resposta, "confirmar o comprovante");
    },
    onSuccess: invalidar,
  });
}

export function useDescartarComprovante() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.POST("/v1/comprovantes/{id}/descartar", { params: { path: { id } } }),
        "descartar o comprovante",
      ),
    onSuccess: invalidar,
  });
}
