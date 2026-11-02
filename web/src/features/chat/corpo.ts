import type { CorpoNova } from "./api/chat";

const PRIORIDADES = ["normal", "importante", "urgente"] as const;

function campo(dados: FormData, nome: string): string {
  return String(dados.get(nome) ?? "").trim();
}

function extrasDoGrupo(dados: FormData): Pick<CorpoNova, "prioridade" | "encerraEm"> | string {
  const prioridade = PRIORIDADES.find((item) => item === campo(dados, "prioridade")) ?? "normal";
  if (dados.get("temporario") !== "1") return { prioridade };
  const bruto = campo(dados, "encerraEm");
  if (bruto === "") return "Informe quando o grupo encerra";
  const quando = new Date(bruto);
  if (Number.isNaN(quando.getTime()) || quando.getTime() <= Date.now()) {
    return "Encerramento deve ser uma data futura";
  }
  return { prioridade, encerraEm: quando.toISOString() };
}

export function montarCorpo(
  tipo: "grupo" | "canal",
  dados: FormData,
  publico: boolean,
  equipeIds: string[],
): CorpoNova | string {
  const nome = campo(dados, "nome");
  if (nome === "") return tipo === "grupo" ? "Dê um nome ao grupo" : "Dê um nome ao canal";
  const marcados = dados.getAll("participante").map(String);
  if (tipo === "grupo" && marcados.length === 0) return "Selecione ao menos um participante";
  const descricao = campo(dados, "descricao");
  const base = { nome, ...(descricao === "" ? {} : { descricao }) };
  if (tipo === "canal") {
    return { ...base, tipo, publico, participantes: publico ? equipeIds : marcados };
  }
  const extras = extrasDoGrupo(dados);
  if (typeof extras === "string") return extras;
  return { ...base, tipo, participantes: marcados, ...extras };
}
