import type { ReactNode } from "react";

import type { components } from "@/api/esquema";

export type IdDoAvatar = components["schemas"]["AvatarDaPessoa"];

export interface Cores {
  pele: string;
  cabelo: string;
  roupa: string;
}

// um personagem: o rosto é igual para todos; muda o que fica atrás (cabelo comprido) e na frente (franja, óculos, boné)
export interface Desenho extends Cores {
  id: IdDoAvatar;
  descricao: string;
  fundo: string;
  atras?: (cores: Cores) => ReactNode;
  frente: (cores: Cores) => ReactNode;
}

export const TINTA = "#1d2433";
