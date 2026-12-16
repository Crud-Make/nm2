import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Anexo = components["schemas"]["AnexoCliente"];
// importacao e agente só o servidor grava (spec 077)
export type OrigemAnexo = Exclude<Anexo["origem"], "importacao" | "agente">;

const chave = (pastaId: string) =>
  ["controladoria", "anexos", pastaId] as const;
const idempotencia = () => ({ "Idempotency-Key": crypto.randomUUID() });

// anexar e renomear entram na atividade da pasta, que a conversa mostra (spec 074, cenário 8)
function useRedesenhar(pastaId: string) {
  const queryClient = useQueryClient();
  return () => {
    void queryClient.invalidateQueries({ queryKey: chave(pastaId) });
    void queryClient.invalidateQueries({
      queryKey: ["controladoria", "atividade", pastaId],
    });
  };
}

// apagar solta o item do barema ligado (cenário 32): o barema e a carteira redesenham também
function useRedesenharTudo(pastaId: string) {
  const queryClient = useQueryClient();
  const redesenhar = useRedesenhar(pastaId);
  return () => {
    redesenhar();
    void queryClient.invalidateQueries({
      queryKey: ["controladoria", "barema", pastaId],
    });
    void queryClient.invalidateQueries({
      queryKey: ["controladoria", "carteira"],
    });
  };
}

export function useAnexos(pastaId: string) {
  return useQuery({
    queryKey: chave(pastaId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes/{id}/anexos", {
          params: { path: { id: pastaId } },
        }),
        "listar anexos",
      ).itens,
  });
}

interface NovoAnexo {
  arquivo: File;
  origem: OrigemAnexo;
  // nome digitado ou escolhido da lista; sem ele vale o nome original do arquivo (spec 074, cenário 5)
  nome?: string;
  tipo?: string;
}

export function useEnviarAnexo(pastaId: string) {
  const redesenhar = useRedesenhar(pastaId);
  return useMutation({
    mutationFn: async ({ arquivo, origem, nome, tipo }: NovoAnexo) =>
      exigir(
        await cliente.POST("/v1/clientes/{id}/anexos", {
          params: { path: { id: pastaId }, header: idempotencia() },
          body: { arquivo, origem, nome, tipo },
          bodySerializer: (corpo) => {
            const dados = new FormData();
            dados.append("arquivo", corpo.arquivo);
            dados.append("origem", corpo.origem ?? "upload");
            if (corpo.nome !== undefined) dados.append("nome", corpo.nome);
            if (corpo.tipo !== undefined) dados.append("tipo", corpo.tipo);
            return dados;
          },
        }),
        "enviar anexo",
      ),
    onSuccess: redesenhar,
  });
}

export function useRenomearAnexo(pastaId: string) {
  const redesenhar = useRedesenhar(pastaId);
  return useMutation({
    mutationFn: async ({
      id,
      nome,
      tipo,
    }: {
      id: string;
      nome: string;
      tipo: string | null;
    }) => {
      const { response, error } = await cliente.PATCH(
        "/v1/anexos-cliente/{id}",
        {
          params: { path: { id } },
          body: { nome, tipo },
        },
      );
      if (!response.ok)
        throw new ErroDaApi(response.status, error?.title, "renomear anexo");
    },
    onSuccess: redesenhar,
  });
}

export function useApagarAnexo(pastaId: string) {
  const redesenhar = useRedesenharTudo(pastaId);
  return useMutation({
    mutationFn: async (id: string) => {
      const { response, error } = await cliente.DELETE(
        "/v1/anexos-cliente/{id}",
        {
          params: { path: { id } },
        },
      );
      if (!response.ok)
        throw new ErroDaApi(response.status, error?.title, "apagar anexo");
    },
    onSuccess: redesenhar,
  });
}

// pela sessão, sem link público (cenário 31). A aba nasce no clique, antes do await,
// senão o Safari e o bloqueador de pop-up a descartam; o arquivo entra nela depois.
export function useAbrirAnexo() {
  const mutacao = useMutation({
    mutationFn: async ({ id, aba }: { id: string; aba: Window | null }) => {
      if (aba === null) throw new ErroDaApi(0, undefined, "abrir anexo");
      const { data, response } = await cliente.GET(
        "/v1/anexos-cliente/{id}/arquivo",
        {
          params: { path: { id } },
          parseAs: "blob",
        },
      );
      if (!response.ok || data === undefined) {
        aba.close();
        throw new ErroDaApi(response.status, undefined, "abrir anexo");
      }
      const url = URL.createObjectURL(data);
      aba.location.href = url;
      setTimeout(() => URL.revokeObjectURL(url), 60_000);
    },
  });
  const abrir = (id: string) => {
    const aba = window.open("", "_blank");
    if (aba !== null) aba.opener = null;
    mutacao.mutate({ id, aba });
  };
  return { abrir, isError: mutacao.isError };
}

const PREVIA_ATE = 15 * 1024 * 1024;
export const temPrevia = (a: Anexo) =>
  a.tamanho <= PREVIA_ATE &&
  (a.mime.startsWith("image/") || a.mime === "application/pdf");

// a miniatura do cartão: o arquivo vem pela sessão (cenário 31) e vira um endereço local enquanto o cartão existe
export function useArquivoDoAnexo(anexo: Anexo) {
  const [url, setUrl] = useState<string>();
  const arquivo = useQuery({
    queryKey: ["controladoria", "arquivo", anexo.id, anexo.versao],
    enabled: temPrevia(anexo),
    staleTime: Infinity,
    queryFn: async () => {
      const { data, response } = await cliente.GET(
        "/v1/anexos-cliente/{id}/arquivo",
        { params: { path: { id: anexo.id } }, parseAs: "blob" },
      );
      if (!response.ok || data === undefined)
        throw new ErroDaApi(response.status, undefined, "prévia do anexo");
      return data;
    },
  });
  useEffect(() => {
    if (arquivo.data === undefined) return;
    const novo = URL.createObjectURL(arquivo.data);
    setUrl(novo);
    return () => URL.revokeObjectURL(novo);
  }, [arquivo.data]);
  return { url, isError: arquivo.isError };
}
