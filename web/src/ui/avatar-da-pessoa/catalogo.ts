import { DESENHOS_1 } from "./desenhos-1";
import { DESENHOS_2 } from "./desenhos-2";
import type { Desenho, IdDoAvatar } from "./tipos";

// spec 097, item 5: os 12 avatares ilustrados, na ordem da grade de Configurações gerais
export const AVATARES: readonly Desenho[] = [...DESENHOS_1, ...DESENHOS_2];

export function desenhoDoAvatar(id: IdDoAvatar | undefined): Desenho | undefined {
  return id === undefined ? undefined : AVATARES.find((d) => d.id === id);
}
