import type { Espaco, Lista, No, Pasta } from "../api/tipos";

// o que o painel da direita mostra no lugar da lista
export type Acao =
  | { tipo: "novo-espaco" }
  | { tipo: "nova-pasta"; espacoId: string }
  | { tipo: "nova-lista"; espacoId: string; pastaId?: string }
  | { tipo: "editar"; no: No }
  | { tipo: "status"; no: No }
  | { tipo: "funcoes"; no: No }
  | { tipo: "lixeira" }
  | { tipo: "tags"; espaco: Espaco }
  | { tipo: "tipos" }
  | { tipo: "campos" }
  | { tipo: "campos-da-lista"; lista: Lista }
  | { tipo: "formularios"; lista: Lista }
  | { tipo: "ativar-sprints"; espaco: Espaco }
  | { tipo: "sprints"; pasta: Pasta };

export function idDoNo(no: No): string {
  if (no.tipo === "espaco") return no.espaco.id;
  if (no.tipo === "pasta") return no.pasta.id;
  return no.lista.id;
}

export function nomeDoNo(no: No): string {
  if (no.tipo === "espaco") return no.espaco.nome;
  if (no.tipo === "pasta") return no.pasta.nome;
  return no.lista.nome;
}

export function arquivadoDe(no: No): boolean {
  if (no.tipo === "espaco") return Boolean(no.espaco.arquivadoEm);
  if (no.tipo === "pasta") return Boolean(no.pasta.arquivadoEm);
  return Boolean(no.lista.arquivadoEm);
}

// remonta o formulário quando a pessoa troca de nó sem fechar o anterior
export function chaveDaAcao(acao: Acao): string {
  if (acao.tipo === "editar" || acao.tipo === "status" || acao.tipo === "funcoes") {
    return `${acao.tipo}:${idDoNo(acao.no)}`;
  }
  if (acao.tipo === "tags" || acao.tipo === "ativar-sprints")
    return `${acao.tipo}:${acao.espaco.id}`;
  if (acao.tipo === "sprints") return `sprints:${acao.pasta.id}`;
  if (acao.tipo === "campos-da-lista" || acao.tipo === "formularios") {
    return `${acao.tipo}:${acao.lista.id}`;
  }
  if (
    acao.tipo === "novo-espaco" ||
    acao.tipo === "tipos" ||
    acao.tipo === "campos" ||
    acao.tipo === "lixeira"
  ) {
    return acao.tipo;
  }
  return `${acao.tipo}:${acao.espacoId}:${acao.tipo === "nova-lista" ? (acao.pastaId ?? "") : ""}`;
}
