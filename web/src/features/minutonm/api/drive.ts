import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";
import { exigirComDetalhe } from "./problema";

const chaveDrive = ["minutonm", "drive"] as const;

// spec 066-I: conexão do Google Drive de cada pessoa
export function useDrive() {
  return useQuery({
    queryKey: chaveDrive,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/minutas/drive"), "ver drive"),
  });
}

export function useDesconectarDrive() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      const { response } = await cliente.DELETE("/v1/minutas/drive");
      if (!response.ok) throw new Error("desconectar drive");
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaveDrive }),
  });
}

export function useArquivosDoDrive(busca: string, ligado: boolean) {
  return useQuery({
    queryKey: [...chaveDrive, "arquivos", busca],
    enabled: ligado,
    queryFn: async () =>
      exigirComDetalhe(
        await cliente.GET("/v1/minutas/drive/arquivos", {
          params: { query: { busca } },
        }),
        "listar drive",
      ),
  });
}

export function useImportarDoDrive(contatoId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (arquivoId: string) =>
      exigirComDetalhe(
        await cliente.POST("/v1/contatos/{id}/documentos-minuta/drive", {
          params: { path: { id: contatoId } },
          body: { arquivoId },
        }),
        "importar do drive",
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaves.documentos(contatoId) }),
  });
}

export function useEnviarAoDrive(minutaId: string) {
  return useMutation({
    mutationFn: async (confirmarSigilo: boolean) =>
      exigirComDetalhe(
        await cliente.POST("/v1/minutas/{id}/drive", {
          params: { path: { id: minutaId } },
          body: { confirmarSigilo },
        }),
        "enviar ao drive",
      ),
  });
}
