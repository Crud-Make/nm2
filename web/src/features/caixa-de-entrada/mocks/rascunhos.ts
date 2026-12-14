// construtores das mensagens de exemplo do modo mock
import type { Mensagem } from "@/api/tipos";

export type Rascunho = Omit<Mensagem, "id" | "enviadaEm" | "status"> & {
  minutos: number;
  status?: Mensagem["status"];
};

export const cliente = (
  minutos: number,
  texto: string | undefined,
  tipo = "texto",
): Rascunho => ({
  direcao: "recebida",
  autor: "cliente",
  tipo,
  texto,
  minutos,
});
export const ia = (minutos: number, texto: string): Rascunho => ({
  direcao: "enviada",
  autor: "ia",
  tipo: "texto",
  texto,
  minutos,
  status: "lida",
});
export const humano = (
  minutos: number,
  texto: string,
  nome: string,
): Rascunho => ({
  direcao: "enviada",
  autor: "humano",
  autorNome: nome,
  tipo: "texto",
  texto,
  minutos,
  status: "entregue",
});

type Midia = NonNullable<Mensagem["midia"]>;

// os arquivos destes exemplos saem de mocks/midias.ts, pelo mime
export const midia = (
  mime: string,
  tamanho: number,
  extra: Partial<Midia> = {},
): Midia => ({
  disponivel: true,
  mime,
  tamanho,
  ...extra,
});
export const PDF = "application/pdf";
