import type { MouseEvent } from "react";

import { useSlots } from "./slots";

// clique comum vai pelo router (slot "abrir"); Ctrl/Cmd/meio abrem em nova aba pelo href
export function useAbrir(destino: string) {
  const { abrir } = useSlots();
  return (e: MouseEvent<HTMLAnchorElement>) => {
    if (abrir === undefined || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey) return;
    e.preventDefault();
    abrir(destino);
  };
}
