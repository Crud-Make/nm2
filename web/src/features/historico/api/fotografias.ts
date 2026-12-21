import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";

import {
  ErroDoHistorico,
  exigirDoHistorico,
  type Fotografia,
  type RelatorioRejeitado,
} from "./tipos";

export const chavesDoHistorico = {
  tudo: ["historico"] as const,
  fotografias: ["historico", "fotografias"] as const,
  relatorio: (id: string) => ["historico", "fotografias", id] as const,
  permissoes: (id: string) => ["historico", "permissoes", id] as const,
  // debaixo de permissoes: gravar permissões ou uma revisão invalida o histórico junto
  eventos: (id: string) => ["historico", "permissoes", id, "eventos"] as const,
  reconciliacao: (id: string) => ["historico", "reconciliacao", id] as const,
  chave: ["historico", "chave"] as const,
};

export function useFotografias() {
  return useQuery({
    queryKey: chavesDoHistorico.fotografias,
    queryFn: async () => exigirDoHistorico(await cliente.GET("/v1/historico/fotografias")).itens,
  });
}

export function useRelatorio(id: string) {
  return useQuery({
    queryKey: chavesDoHistorico.relatorio(id),
    queryFn: async () =>
      exigirDoHistorico(
        await cliente.GET("/v1/historico/fotografias/{id}", { params: { path: { id } } }),
      ),
  });
}

export interface Carga {
  arquivo: File;
  tamanhoEsperado: number;
  md5Esperado: string;
  sha256Esperado: string;
  driveArquivoId?: string;
}

// 201 nova versão, 200 a que já existia, 422 recusada: nada gravado, sem fotografia nem id (spec 094, Fase 2, item 5)
export type ResultadoDaCarga =
  | { tipo: "carregada"; nova: boolean; fotografia: Fotografia }
  | { tipo: "rejeitada"; relatorio: RelatorioRejeitado };

function ehRejeitado(corpo: unknown): corpo is RelatorioRejeitado {
  return (
    typeof corpo === "object" &&
    corpo !== null &&
    Reflect.get(corpo, "rejeitado") === true &&
    "arquivo" in corpo &&
    "problemas" in corpo
  );
}

function formulario(c: Carga): FormData {
  const dados = new FormData();
  dados.append("arquivo", c.arquivo, c.arquivo.name);
  dados.append("fonte", "clickup");
  dados.append("entidade", "tarefa");
  dados.append("tamanhoEsperado", String(c.tamanhoEsperado));
  dados.append("md5Esperado", c.md5Esperado);
  dados.append("sha256Esperado", c.sha256Esperado);
  if (c.driveArquivoId !== undefined) dados.append("driveArquivoId", c.driveArquivoId);
  return dados;
}

export function useCarregarFotografia() {
  const qc = useQueryClient();
  return useMutation<ResultadoDaCarga, ErroDoHistorico, Carga>({
    mutationFn: async (c) => {
      const r = await cliente.POST("/v1/historico/fotografias", {
        params: { header: { "Idempotency-Key": crypto.randomUUID() } },
        body: { ...c, fonte: "clickup", entidade: "tarefa" },
        bodySerializer: () => formulario(c),
      });
      if (r.response.status === 422 && ehRejeitado(r.error))
        return { tipo: "rejeitada", relatorio: r.error };
      const fotografia = exigirDoHistorico(r, {
        413: "Arquivo acima de 32 MB.",
        409: "Outra carga está em andamento. Espere terminar e tente de novo.",
      });
      return { tipo: "carregada", nova: r.response.status === 201, fotografia };
    },
    onSuccess: () => void qc.invalidateQueries({ queryKey: chavesDoHistorico.fotografias }),
    retry: false,
  });
}

export type Decisao = "validar" | "rejeitar" | "tornar_referencia";

export function useDecidirFotografia(id: string) {
  const qc = useQueryClient();
  return useMutation<Fotografia, ErroDoHistorico, { decisao: Decisao; motivo?: string }>({
    mutationFn: async (corpo) =>
      exigirDoHistorico(
        await cliente.POST("/v1/historico/fotografias/{id}/decisao", {
          params: { path: { id } },
          body: corpo,
        }),
        { 409: "A fotografia mudou de estado. Recarregue e decida de novo." },
      ),
    onSuccess: () => void qc.invalidateQueries({ queryKey: chavesDoHistorico.tudo }),
    retry: false,
  });
}
