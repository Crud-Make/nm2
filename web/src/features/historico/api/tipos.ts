import type { components } from "@/api/esquema";

// spec 094: tipos do contrato, só os usados pela tela
export type Fotografia = components["schemas"]["FotografiaHistorica"];
export type Relatorio = components["schemas"]["RelatorioFotografia"];
export type RelatorioRejeitado = components["schemas"]["RelatorioRejeitado"];
export type RegistroEmRevisao = components["schemas"]["RegistroEmRevisao"];
export type Dimensao = components["schemas"]["DimensaoPermissao"];
export type PermissaoDoRegistro = components["schemas"]["PermissaoRegistroHistorico"];
export type EventoDePermissao = components["schemas"]["EventoPermissaoHistorica"];
export type RetratoDePermissao = components["schemas"]["RetratoPermissaoHistorica"];
export type Reconciliacao = components["schemas"]["Reconciliacao"];
export type ItemDaReconciliacao = Reconciliacao["itens"][number];
export type Categoria = ItemDaReconciliacao["categoria"];
export type Situacao = "restrito" | "liberado" | "a_revisar";
export type NomeDaDimensao = "espaco" | "area" | "cliente" | "direcao";
export type Area = NonNullable<Dimensao["areas"]>[number];

export const DIMENSOES: NomeDaDimensao[] = ["espaco", "area", "cliente", "direcao"];
export const AREAS: Area[] = ["juridico", "comercial", "marketing", "financeiro", "atendimento"];
export const CATEGORIAS: Categoria[] = [
  "em_todos",
  "so_historico",
  "fora_do_historico",
  "metadado_divergente",
];

// erro com o status e a frase que a tela mostra perto da ação
export class ErroDoHistorico extends Error {
  readonly status: number;
  constructor(status: number, mensagem: string) {
    super(mensagem);
    this.status = status;
  }
}

const PADRAO: Record<number, string> = {
  401: "A sessão expirou. Entre de novo.",
  403: "Só administrador vê o histórico do ClickUp.",
  404: "Não encontrado. Recarregue a lista.",
  429: "Muitos pedidos seguidos. Espere um minuto e tente de novo.",
};

function textoDe(erro: unknown, campo: "detail" | "title"): string | undefined {
  if (typeof erro !== "object" || erro === null) return undefined;
  const valor: unknown = Reflect.get(erro, campo);
  return typeof valor === "string" && valor !== "" ? valor : undefined;
}

interface Resposta<T> {
  data?: T;
  error?: unknown;
  response: Response;
}

// o corpo do sucesso, ou ErroDoHistorico com a frase do status (a do servidor quando não há padrão)
export function exigirDoHistorico<T>(r: Resposta<T>, frases: Record<number, string> = {}): T {
  if (r.response.ok && r.data !== undefined) return r.data;
  const status = r.response.status;
  const mensagem =
    frases[status] ??
    PADRAO[status] ??
    textoDe(r.error, "detail") ??
    textoDe(r.error, "title") ??
    "Não foi possível concluir. Tente de novo.";
  throw new ErroDoHistorico(status, mensagem);
}
