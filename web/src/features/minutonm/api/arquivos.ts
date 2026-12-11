import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import { chaves } from "./chaves";
import { exigirComDetalhe } from "./problema";

type ListaDeDocumentos =
  paths["/v1/contatos/{id}/documentos-minuta"]["get"]["responses"]["200"]["content"]["application/json"];
export type DocumentoDoProcesso = ListaDeDocumentos["itens"][number];
type ListaDeModelos =
  paths["/v1/modelos-peca"]["get"]["responses"]["200"]["content"]["application/json"];
export type ModeloDePeca = ListaDeModelos["itens"][number];

function formulario(campos: Record<string, string | Blob>): FormData {
  const dados = new FormData();
  for (const [nome, valor] of Object.entries(campos)) dados.append(nome, valor);
  return dados;
}

export function useModelos() {
  return useQuery({
    queryKey: chaves.modelos,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/modelos-peca"), "listar modelos").itens,
  });
}

export function useSubirModelo() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ nome, arquivo }: { nome: string; arquivo: File }) =>
      exigir(
        await cliente.POST("/v1/modelos-peca", {
          body: { nome, arquivo },
          bodySerializer: (corpo) =>
            formulario({ nome: corpo.nome, arquivo: corpo.arquivo }),
        }),
        "subir modelo",
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaves.modelos }),
  });
}

export function useDesativarModelo() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/modelos-peca/{id}", {
        params: { path: { id } },
      });
      if (!response.ok)
        throw new ErroDaApi(response.status, undefined, "desativar modelo");
    },
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaves.modelos }),
  });
}

// a extração roda em segundo plano: relê enquanto algum documento estiver extraindo
export function useDocumentos(contatoId: string) {
  return useQuery({
    queryKey: chaves.documentos(contatoId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/contatos/{id}/documentos-minuta", {
          params: { path: { id: contatoId } },
        }),
        "listar documentos",
      ).itens,
    refetchInterval: (consulta) =>
      consulta.state.data?.some((d) => d.estado === "extraindo") === true
        ? 4000
        : false,
  });
}

export function useSubirDocumento(contatoId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (arquivo: File) =>
      exigir(
        await cliente.POST("/v1/contatos/{id}/documentos-minuta", {
          params: { path: { id: contatoId } },
          body: { arquivo },
          bodySerializer: (corpo) => formulario({ arquivo: corpo.arquivo }),
        }),
        "subir documento",
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaves.documentos(contatoId) }),
  });
}

// áudio ou vídeo vai como o PDF (multipart) e volta em extraindo: a transcrição roda em segundo plano
export function useEnviarMidia(contatoId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({
      arquivo,
      titulo,
    }: {
      arquivo: File;
      titulo: string;
    }) =>
      exigirComDetalhe(
        await cliente.POST("/v1/contatos/{id}/documentos-minuta/midia", {
          params: { path: { id: contatoId } },
          body: titulo === "" ? { arquivo } : { arquivo, titulo },
          bodySerializer: (corpo) =>
            formulario(
              corpo.titulo === undefined
                ? { arquivo: corpo.arquivo }
                : { arquivo: corpo.arquivo, titulo: corpo.titulo },
            ),
        }),
        "enviar áudio ou vídeo",
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaves.documentos(contatoId) }),
  });
}

interface TextoColado {
  titulo: string;
  texto: string;
  chaveIdempotencia: string;
  // resultado escolhido de uma busca de fonte pública (spec 066-J)
  origem?: "natjus" | "pncp";
  url?: string;
}

// texto colado vira documento pronto na hora; 422 traz o motivo no detail
export function useColarTexto(contatoId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: TextoColado) =>
      exigirComDetalhe(
        await cliente.POST("/v1/contatos/{id}/documentos-minuta/texto", {
          params: { path: { id: contatoId } },
          body,
        }),
        "colar texto",
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaves.documentos(contatoId) }),
  });
}

// o servidor baixa a página ou o PDF na hora (até 15 s); 422 traz o motivo no detail
export function useBaixarLink(contatoId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: { url: string; chaveIdempotencia: string }) =>
      exigirComDetalhe(
        await cliente.POST("/v1/contatos/{id}/documentos-minuta/link", {
          params: { path: { id: contatoId } },
          body,
        }),
        "baixar link",
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaves.documentos(contatoId) }),
  });
}

// GET /v1/timbrado devolve a imagem; 404 = o escritório ainda não subiu
export function useTimbrado() {
  return useQuery({
    queryKey: chaves.timbrado,
    queryFn: async () => {
      const { response } = await cliente.GET("/v1/timbrado", {
        parseAs: "blob",
      });
      if (response.status === 404) return null;
      if (!response.ok)
        throw new ErroDaApi(response.status, undefined, "ler timbrado");
      return URL.createObjectURL(await response.blob());
    },
  });
}

export function useTrocarTimbrado() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (arquivo: File) =>
      exigir(
        await cliente.PUT("/v1/timbrado", {
          body: { arquivo },
          bodySerializer: (corpo) => formulario({ arquivo: corpo.arquivo }),
        }),
        "trocar timbrado",
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaves.timbrado }),
  });
}

// o advogado marca o documento do processo (PDF, texto, link, áudio ou vídeo) como sigiloso (segredo de justiça)
export function useMarcarSigilo(contatoId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, sigiloso }: { id: string; sigiloso: boolean }) =>
      exigir(
        await cliente.PATCH("/v1/documentos-minuta/{id}", {
          params: { path: { id } },
          body: { sigiloso },
        }),
        "marcar sigilo",
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaves.documentos(contatoId) }),
  });
}
