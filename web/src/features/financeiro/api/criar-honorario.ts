import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

export type NovoHonorario =
  paths["/v1/honorarios"]["post"]["requestBody"]["content"]["application/json"];
export type Campo = "contato" | "descricao" | "valor" | "parcelas" | "vencimento" | "geral";

// a busca de contatos do contrato exige 2 letras e devolve até 10 pelo nome
export function useContatos(busca: string) {
  return useQuery({
    queryKey: ["contatos-do-honorario", busca] as const,
    enabled: busca.length >= 2,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/contatos", { params: { query: { busca } } }), "buscar contatos")
        .itens,
  });
}

// a mesma chave vai em toda tentativa do mesmo envio; o servidor devolve o já criado
export function useCriarHonorario() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ corpo, chave }: { corpo: NovoHonorario; chave: string }) =>
      exigir(
        await cliente.POST("/v1/honorarios", {
          params: { header: { "Idempotency-Key": chave } },
          body: corpo,
        }),
        "criar honorário",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["honorarios"] }),
  });
}

// o 422 diz no título qual campo falhou; o 404 é o contato fora do escritório
export function campoDoErro(erro: unknown): { campo: Campo; mensagem: string } {
  if (!(erro instanceof ErroDaApi))
    return { campo: "geral", mensagem: "Sem conexão. Tente de novo." };
  if (erro.status === 404)
    return {
      campo: "contato",
      mensagem: "Contato não encontrado no escritório.",
    };
  if (erro.status !== 422 || erro.titulo === undefined)
    return {
      campo: "geral",
      mensagem: "Não foi possível salvar. Tente de novo.",
    };
  const t = erro.titulo.toLowerCase();
  const achado = PALAVRAS.find(([palavra]) => t.includes(palavra));
  return { campo: achado?.[1] ?? "geral", mensagem: erro.titulo };
}

const PALAVRAS: readonly (readonly [string, Campo])[] = [
  ["descri", "descricao"],
  ["valor", "valor"],
  ["parcela", "parcelas"],
  ["vencimento", "vencimento"],
];
