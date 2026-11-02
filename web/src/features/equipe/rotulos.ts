import type { Colaborador } from "./api/equipe";

export const ROTULOS = {
  admin: "Administrador",
  gestor: "Gestor",
  atendente: "Colaborador",
} as const;

export function rotuloDoPapel(papel: Colaborador["papel"]) {
  return ROTULOS[papel];
}

export function iniciais(nome: string) {
  return (nome || "?")
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((parte) => parte[0] ?? "")
    .join("")
    .toUpperCase();
}

export function nomeVisivel(nome: string) {
  return nome.trim() === "" ? "Sem nome" : nome;
}

export function filtrarPorNome(pessoas: readonly Colaborador[], busca: string) {
  const termo = busca.toLowerCase();
  return pessoas.filter((pessoa) => pessoa.nome.toLowerCase().includes(termo));
}
