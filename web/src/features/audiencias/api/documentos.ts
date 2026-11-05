import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type DocumentoDaAudiencia = components["schemas"]["DocumentoProducao"];

// o mesmo nome do modelo que o NM ONE procura (DocumentosAudienciaTab.tsx:38)
export const NOME_DO_MODELO_DO_ROL = "Rol de Testemunhas";

const chaves = {
  lista: (audienciaId: string) => ["audiencias", "documentos", audienciaId] as const,
  modeloDoRol: ["audiencias", "modelo-do-rol"] as const,
};

// spec 033, cenário 27: a aba lista só os documentos ligados à audiência
export function useDocumentosDaAudiencia(audienciaId: string) {
  return useQuery({
    queryKey: chaves.lista(audienciaId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/documentos-producao", {
          params: { query: { audienciaId, porPagina: 50 } },
        }),
        "listar documentos da audiência",
      ).itens,
  });
}

// o modelo do escritório com o nome exato; null = ainda não cadastrado na Produção Jurídica (o Query não aceita undefined)
export function useModeloDoRol() {
  return useQuery({
    queryKey: chaves.modeloDoRol,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/modelos-producao", {
          params: { query: { tipo: "documento", busca: NOME_DO_MODELO_DO_ROL } },
        }),
        "buscar modelo do rol",
      ).itens.find((m) => m.nome === NOME_DO_MODELO_DO_ROL) ?? null,
  });
}

interface GerarRol {
  modeloId: string;
  clienteId: string;
  processoId?: string;
  // a mesma chave devolve o mesmo documento: clicar duas vezes não gera dois
  chave: string;
}

// o servidor preenche vara e testemunhas (nome, CPF, endereço) pela audiência
export function useGerarRol(audienciaId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ chave, ...body }: GerarRol) =>
      exigir(
        await cliente.POST("/v1/documentos-producao", {
          params: { header: { "Idempotency-Key": chave } },
          body: { ...body, audienciaId },
        }),
        "gerar rol de testemunhas",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.lista(audienciaId) }),
  });
}
