import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

// spec 089: auditoria de pasta do Drive, pastas que o Caco lê e consultas do Caco
export type AuditoriaDrive = components["schemas"]["AuditoriaDrive"];
export type ConsultaAgenteInterno = components["schemas"]["ConsultaAgenteInterno"];

// erro com o `detail` do Problem Details, para mostrar perto do campo
export class ErroComMotivo extends Error {
  readonly status: number;
  constructor(status: number, mensagem: string) {
    super(mensagem);
    this.status = status;
  }
}

const PADRAO: Record<number, string> = {
  404: "Não achei essa pasta no Drive conectado.",
  409: "Conecte o Google Drive primeiro.",
  503: "O Google não respondeu agora. Tente de novo em alguns minutos.",
};

function campo(erro: unknown, chave: "detail" | "title"): string | undefined {
  if (typeof erro !== "object" || erro === null || !(chave in erro)) return undefined;
  const valor: unknown = Reflect.get(erro, chave);
  return typeof valor === "string" && valor !== "" ? valor : undefined;
}

function motivo(erro: unknown, status: number): string {
  return (
    campo(erro, "detail") ??
    PADRAO[status] ??
    campo(erro, "title") ??
    "Não foi possível concluir. Tente de novo."
  );
}

interface Resultado<T> {
  data?: T;
  error?: unknown;
  response: Response;
}

function exigirComMotivo<T>({ data, error, response }: Resultado<T>): T {
  if (!response.ok || data === undefined)
    throw new ErroComMotivo(response.status, motivo(error, response.status));
  return data;
}

export function useAuditoriaDrive() {
  return useMutation({
    mutationFn: async (pasta: string) =>
      exigirComMotivo(
        await cliente.GET("/v1/conexoes/drive/auditoria", { params: { query: { pasta } } }),
      ),
    retry: false,
  });
}

const CHAVE_PASTAS = ["conexoes", "drive", "pastas"] as const;

export function usePastasPermitidas() {
  return useQuery({
    queryKey: CHAVE_PASTAS,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/conexoes/drive/pastas"), "ler pastas do drive"),
  });
}

export function useDefinirPastas() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (pastas: string[]) =>
      exigirComMotivo(await cliente.PUT("/v1/conexoes/drive/pastas", { body: { pastas } })),
    onSuccess: (dados) => queryClient.setQueryData(CHAVE_PASTAS, dados),
  });
}

export function useConsultasDoCaco(soNegadas = false) {
  return useQuery({
    queryKey: ["agente-interno", "consultas", soNegadas],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/agente-interno/consultas", {
          params: { query: { limite: 100, ...(soNegadas ? { resultado: "negada" as const } : {}) } },
        }),
        "ler consultas do caco",
      ).itens,
  });
}
