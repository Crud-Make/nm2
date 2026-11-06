import type { components } from "@/api/esquema";

type Esquemas = components["schemas"];

export type Espaco = Esquemas["EspacoClickNM"];
export type Pasta = Esquemas["PastaClickNM"];
export type Lista = Esquemas["ListaClickNM"];
export type Posicao = Esquemas["PosicaoClickNM"];
export type ConjuntoStatus = Esquemas["ConjuntoStatus"];
export type Status = Esquemas["StatusLista"];
export type EntradaStatus = Esquemas["EntradaStatus"];
export type Grupo = Esquemas["GrupoStatus"];
export type TarefaNaLista = Esquemas["TarefaNaLista"];
export type ModeloStatus = Esquemas["ModeloStatus"];
export type Membro = Esquemas["UsuarioDaEquipe"];
export type DonoTipo = ConjuntoStatus["donoTipo"];

// o nó da árvore que se configura: espaço, pasta ou lista
export type No =
  | { tipo: "espaco"; espaco: Espaco }
  | { tipo: "pasta"; pasta: Pasta }
  | { tipo: "lista"; lista: Lista };

export const ROTA_DO_DONO = { espaco: "espacos", pasta: "pastas", lista: "listas" } as const;
