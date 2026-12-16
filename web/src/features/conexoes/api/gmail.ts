import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

// Gmail e Google Drive do escritório: mesmo formato de rota e de resposta
export type ServicoGoogle = "gmail" | "drive";

const chave = (s: ServicoGoogle) => ["conexoes", s] as const;

export function useServicoGoogle(s: ServicoGoogle) {
  return useQuery({
    queryKey: chave(s),
    queryFn: async () =>
      exigir(
        s === "gmail"
          ? await cliente.GET("/v1/conexoes/gmail")
          : await cliente.GET("/v1/conexoes/drive"),
        `ler ${s}`,
      ),
  });
}

// o Google devolve para /v1/conexoes/<s>/retorno, que volta a Conexões
export function useConectarGoogle(s: ServicoGoogle) {
  return useMutation({
    mutationFn: async () =>
      exigir(
        s === "gmail"
          ? await cliente.POST("/v1/conexoes/gmail/autorizar")
          : await cliente.POST("/v1/conexoes/drive/autorizar"),
        `conectar ${s}`,
      ).url,
    onSuccess: (url) => window.location.assign(url),
  });
}

export function useDesconectarGoogle(s: ServicoGoogle) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () =>
      exigir(
        s === "gmail"
          ? await cliente.DELETE("/v1/conexoes/gmail")
          : await cliente.DELETE("/v1/conexoes/drive"),
        `desconectar ${s}`,
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chave(s) }),
  });
}

// sincronização do Drive com a base do Caco; relê a cada 10 s enquanto falta indexar
export function useSituacaoDrive(ligado: boolean) {
  return useQuery({
    queryKey: ["conexoes", "drive", "situacao"],
    queryFn: async () =>
      exigir(await cliente.GET("/v1/conexoes/drive/situacao"), "ler situação do drive"),
    enabled: ligado,
    refetchInterval: (q) => {
      const s = q.state.data;
      return s?.conectada === true &&
        s.erro === undefined &&
        (s.ultimoSincronizado === undefined || s.indexadosNaBase < s.arquivos)
        ? 10_000
        : false;
    },
  });
}
